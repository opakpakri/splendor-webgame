package game

import "testing"

func TestAddRemoveBotAndAutonomousTurns(t *testing.T) {
	r := NewRoom("BOT-123", 15, 4, false, 0, "")
	r.Players = append(r.Players, &Player{
		SessionToken: "human-1",
		ID:           "p1",
		Username:     "Host",
		IsHost:       true,
		Connected:    true,
		Tokens:       NewGemSet(),
		Bonuses:      NewGemSet(),
		Reserved:     make([]Card, 0, 3),
		Nobles:       make([]Noble, 0),
	})

	if err := r.AddBot("human-1", "easy"); err != nil {
		t.Fatalf("AddBot easy failed: %v", err)
	}
	if err := r.AddBot("human-1", "normal"); err != nil {
		t.Fatalf("AddBot normal failed: %v", err)
	}
	if err := r.AddBot("human-1", "hard"); err != nil {
		t.Fatalf("AddBot hard failed: %v", err)
	}
	if err := r.AddBot("human-1", "hard"); err == nil {
		t.Fatalf("expected AddBot to fail when room is full")
	}

	// Hapus 1 bot lalu tambah lagi untuk cek ID unik
	botID := r.Players[1].ID
	if err := r.RemoveBot("human-1", botID); err != nil {
		t.Fatalf("RemoveBot failed: %v", err)
	}
	if err := r.AddBot("human-1", "hard"); err != nil {
		t.Fatalf("AddBot after remove failed: %v", err)
	}
	if len(r.Players) != 4 {
		t.Fatalf("expected 4 players, got %d", len(r.Players))
	}

	if err := r.StartGame("human-1"); err != nil {
		t.Fatalf("StartGame with bots failed: %v", err)
	}

	// Simulasikan beberapa putaran: setiap giliran manusia ambil 1 aksi sederhana atau skip via bot-only test
	// Untuk memastikan bot bergerak mandiri, jalankan setiap giliran bot yang aktif selama 16 langkah.
	botMoves := 0
	for step := 0; step < 24 && r.Phase != PhaseFinished; step++ {
		r.Mu.RLock()
		cur := r.Players[r.TurnIndex]
		isBot := cur.IsBot
		r.Mu.RUnlock()

		if isBot {
			acted, err := r.ExecuteBotTurn()
			if err != nil {
				t.Fatalf("ExecuteBotTurn failed at step %d: %v", step, err)
			}
			if !acted {
				t.Fatalf("expected bot to act at step %d", step)
			}
			botMoves++
		} else {
			// Manusia ambil maksimal 3 warna berbeda yang tersedia
			r.Mu.RLock()
			avail := make([]GemColor, 0, 3)
			for _, g := range StandardGems {
				if r.Bank[g] > 0 && len(avail) < 3 {
					avail = append(avail, g)
				}
			}
			r.Mu.RUnlock()
			if len(avail) > 0 {
				if err := r.TakeTokens("human-1", avail); err != nil {
					t.Fatalf("human TakeTokens failed: %v", err)
				}
				// Jika kelebihan token, buang kelebihannya
				r.Mu.RLock()
				excess := r.Players[r.TurnIndex].Tokens.Total() - 10
				phase := r.Phase
				var discard []GemColor
				if phase == PhaseDiscardExcess && excess > 0 {
					for _, g := range StandardGems {
						for i := 0; i < r.Players[r.TurnIndex].Tokens[g] && len(discard) < excess; i++ {
							discard = append(discard, g)
						}
					}
				}
				r.Mu.RUnlock()
				if len(discard) > 0 {
					if err := r.DiscardTokens("human-1", discard); err != nil {
						t.Fatalf("human DiscardTokens failed: %v", err)
					}
				}
			}
		}
	}

	if botMoves == 0 {
		t.Fatalf("expected bots to make at least 1 move")
	}

	// Vote terminate dari 1 manusia harus otomatis disetujui semua bot dan mengakhiri game
	if r.Phase != PhaseFinished {
		if err := r.VoteTerminate("human-1", true); err != nil {
			t.Fatalf("VoteTerminate failed: %v", err)
		}
		if r.Phase != PhaseFinished {
			t.Fatalf("expected PhaseFinished when human votes terminate with bots, got %s", r.Phase)
		}
	}
}
