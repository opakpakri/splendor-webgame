package game

import "testing"

func setupTestRoom(t *testing.T, playerCount int) (*Room, []string) {
	t.Helper()
	r := NewRoom("TST-123", 15)
	tokens := make([]string, playerCount)
	for i := 0; i < playerCount; i++ {
		tok := "sess-" + string(rune('a'+i))
		tokens[i] = tok
		r.Players = append(r.Players, &Player{
			SessionToken: tok,
			ID:           "p" + string(rune('1'+i)),
			Username:     "Player" + string(rune('1'+i)),
			IsHost:       i == 0,
			Connected:    true,
			Tokens:       NewGemSet(),
			Bonuses:      NewGemSet(),
		})
	}
	if err := r.StartGame(tokens[0]); err != nil {
		t.Fatalf("StartGame failed: %v", err)
	}
	return r, tokens
}

func TestDeckCounts(t *testing.T) {
	if len(GetAllTier1Cards()) != 40 {
		t.Fatalf("expected 40 tier 1 cards, got %d", len(GetAllTier1Cards()))
	}
	if len(GetAllTier2Cards()) != 30 {
		t.Fatalf("expected 30 tier 2 cards, got %d", len(GetAllTier2Cards()))
	}
	if len(GetAllTier3Cards()) != 20 {
		t.Fatalf("expected 20 tier 3 cards, got %d", len(GetAllTier3Cards()))
	}
	if len(GetAllNobles()) != 10 {
		t.Fatalf("expected 10 nobles, got %d", len(GetAllNobles()))
	}
}

func TestSetupPlayerCounts(t *testing.T) {
	cases := []struct {
		players    int
		bankGems   int
		nobleCount int
	}{
		{2, 4, 3},
		{3, 5, 4},
		{4, 7, 5},
	}
	for _, tc := range cases {
		r, _ := setupTestRoom(t, tc.players)
		if r.Bank[Diamond] != tc.bankGems || r.Bank[Gold] != 5 {
			t.Fatalf("players=%d: unexpected bank %+v", tc.players, r.Bank)
		}
		if len(r.Nobles) != tc.nobleCount {
			t.Fatalf("players=%d: expected %d nobles, got %d", tc.players, tc.nobleCount, len(r.Nobles))
		}
	}
}

func TestTakeTokensAndDiscardExcess(t *testing.T) {
	r, _ := setupTestRoom(t, 2)
	p := r.Players[0]
	p.Tokens[Diamond] = 4
	p.Tokens[Sapphire] = 4

	// Take 3 tokens -> total 11 -> DISCARD_EXCESS
	if err := r.TakeTokens(p.SessionToken, []GemColor{Emerald, Ruby, Onyx}); err != nil {
		t.Fatalf("TakeTokens failed: %v", err)
	}
	if r.Phase != PhaseDiscardExcess {
		t.Fatalf("expected PhaseDiscardExcess, got %s", r.Phase)
	}
	if err := r.DiscardTokens(p.SessionToken, []GemColor{Diamond}); err != nil {
		t.Fatalf("DiscardTokens failed: %v", err)
	}
	if r.Phase != PhasePlaying {
		t.Fatalf("expected PhasePlaying, got %s", r.Phase)
	}
	if p.Tokens.Total() != 10 {
		t.Fatalf("expected 10 tokens, got %d", p.Tokens.Total())
	}
	if r.TurnIndex != 1 {
		t.Fatalf("expected TurnIndex 1, got %d", r.TurnIndex)
	}
}

func TestReserveAndBuyWithGold(t *testing.T) {
	r, _ := setupTestRoom(t, 2)
	p0 := r.Players[0]

	if err := r.ReserveCard(p0.SessionToken, "BOARD", 1, 0); err != nil {
		t.Fatalf("ReserveCard failed: %v", err)
	}
	if len(p0.Reserved) != 1 || p0.Tokens[Gold] != 1 {
		t.Fatalf("expected 1 reserved and 1 gold, got reserved=%d gold=%d", len(p0.Reserved), p0.Tokens[Gold])
	}

	// Advance p1 turn
	p1 := r.Players[1]
	if err := r.TakeTokens(p1.SessionToken, []GemColor{Diamond, Sapphire, Emerald}); err != nil {
		t.Fatalf("p1 TakeTokens failed: %v", err)
	}

	// Give p0 enough tokens + gold to buy reserved card
	res := p0.Reserved[0]
	for _, c := range StandardGems {
		p0.Tokens[c] = res.Cost[c]
	}
	if err := r.BuyCard(p0.SessionToken, "RESERVED", 0, 0); err != nil {
		t.Fatalf("BuyCard reserved failed: %v", err)
	}
	if p0.CardCount != 1 || p0.Bonuses[res.Discount] != 1 {
		t.Fatalf("expected card count 1 and bonus on %s", res.Discount)
	}
}

func TestScaledDeckForHighTargetPoints(t *testing.T) {
	r := NewRoom("TST-50P", 50)
	for i := 0; i < 4; i++ {
		r.Players = append(r.Players, &Player{
			SessionToken: "s" + string(rune('1'+i)),
			ID:           "p" + string(rune('1'+i)),
			Username:     "P" + string(rune('1'+i)),
			IsHost:       i == 0,
			Connected:    true,
			Tokens:       NewGemSet(),
			Bonuses:      NewGemSet(),
		})
	}
	if err := r.StartGame("s1"); err != nil {
		t.Fatalf("StartGame failed: %v", err)
	}
	// 50 pts -> 4x deck (360 total cards, minus 12 dealt on board = 348 remaining in decks)
	remaining := len(r.DeckTier1) + len(r.DeckTier2) + len(r.DeckTier3)
	if remaining != 348 {
		t.Fatalf("expected 348 cards remaining in decks for 50 pts (4x), got %d", remaining)
	}
	// 4 players + 4x multiplier = 8 nobles
	if len(r.Nobles) != 8 {
		t.Fatalf("expected 8 nobles for 4 players at 50 pts, got %d", len(r.Nobles))
	}
}
