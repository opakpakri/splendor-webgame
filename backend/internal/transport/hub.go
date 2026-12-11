package transport

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"splendor/internal/game"
)

// Karakter alfanumerik tanpa 0/O dan 1/I agar tidak ambigu.
const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

type RoomSession struct {
	Room         *game.Room
	Clients      map[*Client]bool
	Mu           sync.RWMutex
	botScheduled bool
	turnTimer    *time.Timer
	turnTimerGen uint64
	voteTimer    *time.Timer
	voteTimerGen uint64
}

type Hub struct {
	mu    sync.RWMutex
	rooms map[string]*RoomSession
}

func NewHub() *Hub {
	h := &Hub{
		rooms: make(map[string]*RoomSession),
	}
	go h.runCleanupTicker()
	return h
}

func generateRoomCode() string {
	b := make([]byte, 6)
	max := big.NewInt(int64(len(codeAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			b[i] = codeAlphabet[i%len(codeAlphabet)]
		} else {
			b[i] = codeAlphabet[n.Int64()]
		}
	}
	return string(b[:3]) + "-" + string(b[3:])
}

// CreateRoom membuat room baru dengan kode unik 6 karakter (format XXX-XXX).
func (h *Hub) CreateRoom(targetPoints, maxPlayers int, hideOpponentChips bool, turnTimeLimitSec int, password string) string {
	h.mu.Lock()
	defer h.mu.Unlock()

	var code string
	for {
		code = generateRoomCode()
		if _, exists := h.rooms[code]; !exists {
			break
		}
	}

	h.rooms[code] = &RoomSession{
		Room:    game.NewRoom(code, targetPoints, maxPlayers, hideOpponentChips, turnTimeLimitSec, password),
		Clients: make(map[*Client]bool),
	}
	return code
}

type RoomSummary struct {
	RoomCode          string `json:"room_code"`
	HostName          string `json:"host_name"`
	PlayerCount       int    `json:"player_count"`
	MaxPlayers        int    `json:"max_players"`
	TargetPoints      int    `json:"target_points"`
	HideOpponentChips bool   `json:"hide_opponent_chips"`
	TurnTimeLimitSec  int    `json:"turn_time_limit_sec"`
	HasPassword       bool   `json:"has_password"`
	LastUpdatedAt     int64  `json:"last_updated_at"`
}

// ListRooms mengembalikan daftar room yang masih berada di fase LOBBY.
func (h *Hub) ListRooms() []RoomSummary {
	h.mu.RLock()
	sessions := make([]*RoomSession, 0, len(h.rooms))
	for _, rs := range h.rooms {
		sessions = append(sessions, rs)
	}
	h.mu.RUnlock()

	list := make([]RoomSummary, 0, len(sessions))
	for _, rs := range sessions {
		rs.Room.Mu.RLock()
		if rs.Room.Phase == game.PhaseLobby {
			hostName := "-"
			for _, p := range rs.Room.Players {
				if p.IsHost {
					hostName = p.Username
					break
				}
			}
			list = append(list, RoomSummary{
				RoomCode:          rs.Room.Code,
				HostName:          hostName,
				PlayerCount:       len(rs.Room.Players),
				MaxPlayers:        rs.Room.MaxPlayers,
				TargetPoints:      rs.Room.TargetPoints,
				HideOpponentChips: rs.Room.HideOpponentChips,
				TurnTimeLimitSec:  rs.Room.TurnTimeLimitSec,
				HasPassword:       rs.Room.HasPassword,
				LastUpdatedAt:     rs.Room.LastUpdatedAt,
			})
		}
		rs.Room.Mu.RUnlock()
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].LastUpdatedAt > list[j].LastUpdatedAt
	})
	return list
}

func (h *Hub) GetRoomSession(code string) (*RoomSession, bool) {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	h.mu.RLock()
	defer h.mu.RUnlock()
	rs, ok := h.rooms[normalized]
	return rs, ok
}

func (h *Hub) JoinOrReconnect(rs *RoomSession, client *Client, username, sessionToken, password string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return fmt.Errorf("username tidak boleh kosong")
	}
	if len(username) > 20 {
		username = username[:20]
	}
	if sessionToken == "" {
		return fmt.Errorf("session_token tidak valid")
	}

	rs.Room.Mu.Lock()
	// Cek apakah pemain sudah ada (reconnect)
	var player *game.Player
	for _, p := range rs.Room.Players {
		if p.SessionToken == sessionToken {
			player = p
			p.Connected = true
			if username != "" {
				p.Username = username
			}
			break
		}
	}

	if player == nil {
		if rs.Room.Phase != game.PhaseLobby {
			rs.Room.Mu.Unlock()
			return fmt.Errorf("permainan sudah dimulai, tidak dapat bergabung")
		}
		if rs.Room.Password != "" {
			cleanPw, err := game.ValidateNumericPassword(password)
			if err != nil {
				rs.Room.Mu.Unlock()
				return err
			}
			if cleanPw == "" {
				rs.Room.Mu.Unlock()
				return fmt.Errorf("room ini memerlukan password")
			}
			if cleanPw != rs.Room.Password {
				rs.Room.Mu.Unlock()
				return fmt.Errorf("password room salah")
			}
		}
		if len(rs.Room.Players) >= rs.Room.MaxPlayers {
			rs.Room.Mu.Unlock()
			return fmt.Errorf("room sudah penuh (maksimal %d pemain)", rs.Room.MaxPlayers)
		}
		usedIDs := make(map[string]bool, len(rs.Room.Players))
		for _, p := range rs.Room.Players {
			usedIDs[p.ID] = true
		}
		pNum := 1
		var playerID string
		for {
			candidate := fmt.Sprintf("p%d", pNum)
			if !usedIDs[candidate] {
				playerID = candidate
				break
			}
			pNum++
		}
		player = &game.Player{
			SessionToken: sessionToken,
			ID:           playerID,
			Username:     username,
			IsHost:       len(rs.Room.Players) == 0,
			Connected:    true,
			Tokens:       game.NewGemSet(),
			Bonuses:      game.NewGemSet(),
			Reserved:     make([]game.Card, 0, 3),
			Nobles:       make([]game.Noble, 0),
		}
		rs.Room.Players = append(rs.Room.Players, player)
		rs.Room.AddLog(fmt.Sprintf("%s bergabung ke lobby", player.Username))
	}
	rs.Room.LastUpdatedAt = time.Now().Unix()

	var staleClients []*Client
	rs.Mu.Lock()
	for existing := range rs.Clients {
		if existing != client && existing.sessionToken == sessionToken {
			staleClients = append(staleClients, existing)
			delete(rs.Clients, existing)
		}
	}
	rs.Clients[client] = true
	rs.Mu.Unlock()
	rs.Room.Mu.Unlock()

	for _, stale := range staleClients {
		if stale.conn != nil {
			_ = stale.conn.Close()
		}
	}

	client.roomSession = rs
	client.sessionToken = sessionToken
	client.playerID = player.ID

	h.BroadcastState(rs)
	return nil
}

func (h *Hub) RemoveClient(client *Client) {
	rs := client.roomSession
	if rs == nil {
		return
	}

	rs.Room.Mu.Lock()
	rs.Mu.Lock()
	delete(rs.Clients, client)
	stillConnected := false
	for other := range rs.Clients {
		if other.sessionToken == client.sessionToken {
			stillConnected = true
			break
		}
	}
	for _, p := range rs.Room.Players {
		if p.SessionToken == client.sessionToken {
			p.Connected = stillConnected
			break
		}
	}
	rs.Mu.Unlock()
	rs.Room.LastUpdatedAt = time.Now().Unix()
	rs.Room.Mu.Unlock()

	h.BroadcastState(rs)
}

// LeaveRoom memproses pemain yang menekan tombol keluar secara eksplisit (menghapus dari room).
func (h *Hub) LeaveRoom(client *Client) {
	rs := client.roomSession
	if rs == nil {
		return
	}

	emptyHumans := rs.Room.LeavePlayer(client.sessionToken)

	rs.Mu.Lock()
	delete(rs.Clients, client)
	client.roomSession = nil
	if emptyHumans {
		if rs.turnTimer != nil {
			rs.turnTimer.Stop()
			rs.turnTimer = nil
		}
		rs.turnTimerGen++
		if rs.voteTimer != nil {
			rs.voteTimer.Stop()
			rs.voteTimer = nil
		}
		rs.voteTimerGen++
		for c := range rs.Clients {
			close(c.send)
			delete(rs.Clients, c)
		}
	}
	rs.Mu.Unlock()

	if emptyHumans {
		h.mu.Lock()
		delete(h.rooms, rs.Room.Code)
		h.mu.Unlock()
		return
	}

	h.BroadcastState(rs)
}

// BroadcastState mengirimkan state yang dipersonalisasi ke setiap koneksi di dalam room.
func (h *Hub) BroadcastState(rs *RoomSession) {
	rs.Room.Mu.RLock()
	deckCounts := [3]int{
		len(rs.Room.DeckTier1),
		len(rs.Room.DeckTier2),
		len(rs.Room.DeckTier3),
	}

	// Snapshot room JSON sekali untuk bagian publik, tapi karena MyReserved berbeda per pemain,
	// kita marshal OutboundState per client (hanya max 4 pemain, sangat cepat).
	rs.Mu.RLock()
	for client := range rs.Clients {
		var myReserved []game.Card
		for _, p := range rs.Room.Players {
			if p.SessionToken == client.sessionToken {
				myReserved = p.Reserved
				break
			}
		}
		if myReserved == nil {
			myReserved = []game.Card{}
		}

		msg := OutboundState{
			Type:       "STATE_SYNC",
			Room:       rs.Room,
			DeckCounts: deckCounts,
			MyReserved: myReserved,
			MyPlayerID: client.playerID,
		}
		data, err := json.Marshal(msg)
		if err == nil {
			client.SendBytes(data)
		}
	}
	rs.Mu.RUnlock()
	rs.Room.Mu.RUnlock()

	h.maybeScheduleBotTurn(rs)
	h.maybeScheduleTurnTimeout(rs)
	h.maybeScheduleVoteTimeout(rs)
}

func (h *Hub) maybeScheduleVoteTimeout(rs *RoomSession) {
	rs.Room.Mu.RLock()
	activeVote := len(rs.Room.TerminateVotes) > 0 && rs.Room.TerminateVoteExpiresAt > 0
	expiresAt := rs.Room.TerminateVoteExpiresAt
	rs.Room.Mu.RUnlock()

	rs.Mu.Lock()
	if rs.voteTimer != nil {
		rs.voteTimer.Stop()
		rs.voteTimer = nil
	}
	rs.voteTimerGen++
	gen := rs.voteTimerGen
	if activeVote {
		wait := time.Until(time.Unix(expiresAt, 0))
		if wait < 50*time.Millisecond {
			wait = 50 * time.Millisecond
		}
		rs.voteTimer = time.AfterFunc(wait, func() {
			h.handleVoteTimeout(rs, gen, expiresAt)
		})
	}
	rs.Mu.Unlock()
}

func (h *Hub) handleVoteTimeout(rs *RoomSession, gen uint64, expectedExpiresAt int64) {
	rs.Mu.RLock()
	stillValid := rs.voteTimerGen == gen
	rs.Mu.RUnlock()
	if !stillValid {
		return
	}

	expired, err := rs.Room.ExpireTerminateVote(expectedExpiresAt)
	if err == nil && expired {
		h.BroadcastState(rs)
	}
}

func (h *Hub) maybeScheduleTurnTimeout(rs *RoomSession) {
	rs.Room.Mu.RLock()
	limit := rs.Room.TurnTimeLimitSec
	activePhase := limit > 0 &&
		(rs.Room.Phase == game.PhasePlaying ||
			rs.Room.Phase == game.PhaseFinalRound ||
			rs.Room.Phase == game.PhaseDiscardExcess)
	turnStartedAt := rs.Room.TurnStartedAt
	turnIndex := rs.Room.TurnIndex
	rs.Room.Mu.RUnlock()

	rs.Mu.Lock()
	if rs.turnTimer != nil {
		rs.turnTimer.Stop()
		rs.turnTimer = nil
	}
	rs.turnTimerGen++
	gen := rs.turnTimerGen
	if activePhase && turnStartedAt > 0 {
		deadline := time.Unix(turnStartedAt+int64(limit), 0)
		wait := time.Until(deadline)
		if wait < 50*time.Millisecond {
			wait = 50 * time.Millisecond
		}
		rs.turnTimer = time.AfterFunc(wait, func() {
			h.handleTurnTimeout(rs, gen, turnStartedAt, turnIndex)
		})
	}
	rs.Mu.Unlock()
}

func (h *Hub) handleTurnTimeout(rs *RoomSession, gen uint64, expectedTurnStartedAt int64, expectedTurnIndex int) {
	rs.Mu.RLock()
	stillValid := rs.turnTimerGen == gen
	rs.Mu.RUnlock()
	if !stillValid {
		return
	}

	skipped, err := rs.Room.SkipTimedOutTurn(expectedTurnStartedAt, expectedTurnIndex)
	if err == nil && skipped {
		h.BroadcastState(rs)
	}
}

func (h *Hub) maybeScheduleBotTurn(rs *RoomSession) {
	rs.Room.Mu.RLock()
	activePhase := rs.Room.Phase == game.PhasePlaying ||
		rs.Room.Phase == game.PhaseFinalRound ||
		rs.Room.Phase == game.PhaseDiscardExcess
	isBotTurn := activePhase &&
		len(rs.Room.Players) > 0 &&
		rs.Room.TurnIndex >= 0 &&
		rs.Room.TurnIndex < len(rs.Room.Players) &&
		rs.Room.Players[rs.Room.TurnIndex].IsBot
	phase := rs.Room.Phase
	rs.Room.Mu.RUnlock()

	if !isBotTurn {
		return
	}

	rs.Mu.Lock()
	if rs.botScheduled {
		rs.Mu.Unlock()
		return
	}
	rs.botScheduled = true
	rs.Mu.Unlock()

	delay := 900 * time.Millisecond
	if phase == game.PhaseDiscardExcess {
		delay = 500 * time.Millisecond
	}
	go h.runBotTurn(rs, delay)
}

func (h *Hub) runBotTurn(rs *RoomSession, delay time.Duration) {
	time.Sleep(delay)

	acted, err := rs.Room.ExecuteBotTurn()

	rs.Mu.Lock()
	rs.botScheduled = false
	rs.Mu.Unlock()

	if err == nil && acted {
		h.BroadcastState(rs)
	}
}

func (h *Hub) runCleanupTicker() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now().Unix()
		h.mu.Lock()
		for code, rs := range h.rooms {
			rs.Room.Mu.RLock()
			inactive := now - rs.Room.LastUpdatedAt
			finished := rs.Room.Phase == game.PhaseFinished
			rs.Room.Mu.RUnlock()

			if inactive > 30*60 || (finished && inactive > 10*60) {
				rs.Mu.Lock()
				if rs.turnTimer != nil {
					rs.turnTimer.Stop()
					rs.turnTimer = nil
				}
				if rs.voteTimer != nil {
					rs.voteTimer.Stop()
					rs.voteTimer = nil
				}
				for c := range rs.Clients {
					close(c.send)
					delete(rs.Clients, c)
				}
				rs.Mu.Unlock()
				delete(h.rooms, code)
			}
		}
		h.mu.Unlock()
	}
}
