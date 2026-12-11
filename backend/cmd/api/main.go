package main

import (
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"

	"splendor/internal/game"
	"splendor/internal/transport"
	"splendor/internal/webui"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	hub := transport.NewHub()
	mux := http.NewServeMux()

	// List / Create room endpoint
	mux.HandleFunc("/api/rooms", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"rooms": hub.ListRooms(),
			})
		case http.MethodPost:
			var req struct {
				TargetPoints      int    `json:"target_points"`
				MaxPlayers        int    `json:"max_players"`
				HideOpponentChips bool   `json:"hide_opponent_chips"`
				TurnTimeLimitSec  int    `json:"turn_time_limit_sec"`
				Password          string `json:"password"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			cleanPw, err := game.ValidateNumericPassword(req.Password)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": err.Error(),
				})
				return
			}
			code := hub.CreateRoom(req.TargetPoints, req.MaxPlayers, req.HideOpponentChips, req.TurnTimeLimitSec, cleanPw)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{
				"room_code": code,
			})
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Check room exists endpoint
	mux.HandleFunc("/api/rooms/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		code := strings.TrimPrefix(r.URL.Path, "/api/rooms/")
		rs, ok := hub.GetRoomSession(code)
		if !ok {
			http.Error(w, "Room not found", http.StatusNotFound)
			return
		}
		rs.Room.Mu.RLock()
		phase := rs.Room.Phase
		count := len(rs.Room.Players)
		maxPlayers := rs.Room.MaxPlayers
		hasPassword := rs.Room.HasPassword
		rs.Room.Mu.RUnlock()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"room_code":    rs.Room.Code,
			"phase":        phase,
			"player_count": count,
			"max_players":  maxPlayers,
			"has_password": hasPassword,
		})
	})

	// WebSocket endpoint
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := transport.Upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade error: %v", err)
			return
		}
		client := transport.NewClient(hub, conn)
		go client.WritePump()
		go client.ReadPump()
	})

	// Serve embedded SPA
	distFS, err := fs.Sub(webui.DistFS, "dist")
	if err != nil {
		log.Fatalf("failed to sub dist fs: %v", err)
	}
	fileServer := http.FileServer(http.FS(distFS))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}
		if _, err := fs.Stat(distFS, cleanPath); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}
		// Fallback ke index.html untuk SPA client-side routing (/room/[code])
		indexBytes, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexBytes)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Splendor server berjalan di http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, corsMiddleware(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
