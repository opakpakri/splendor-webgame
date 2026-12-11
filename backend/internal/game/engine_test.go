package game

import "testing"

func setupTestRoom(t *testing.T, playerCount int) (*Room, []string) {
	t.Helper()
	r := NewRoom("TST-123", 15, 4, false, 0, "")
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
	r := NewRoom("TST-50P", 50, 4, false, 0, "")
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

func TestSixPlayersScalingAndTerminateVote(t *testing.T) {
	r := NewRoom("TST-6P", 15, 6, true, 0, "")
	for i := 0; i < 6; i++ {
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
		t.Fatalf("StartGame 6p failed: %v", err)
	}
	// 6 players -> 7 + (6-4)*2 = 11 tokens per gem, 7 gold
	if r.Bank[Diamond] != 11 || r.Bank[Gold] != 7 {
		t.Fatalf("unexpected 6p bank: %+v", r.Bank)
	}
	// 6 players, 15 pts -> ceil(6*15/60) = 2x deck (180 total - 12 board = 168 remaining)
	rem := len(r.DeckTier1) + len(r.DeckTier2) + len(r.DeckTier3)
	if rem != 168 {
		t.Fatalf("expected 168 remaining cards for 6p at 15 pts, got %d", rem)
	}

	// Vote terminate: p1 votes yes, p2 rejects -> cleared
	if err := r.VoteTerminate("s1", true); err != nil {
		t.Fatalf("VoteTerminate failed: %v", err)
	}
	if len(r.TerminateVotes) != 1 {
		t.Fatalf("expected 1 vote, got %d", len(r.TerminateVotes))
	}
	if err := r.VoteTerminate("s2", false); err != nil {
		t.Fatalf("VoteTerminate reject failed: %v", err)
	}
	if len(r.TerminateVotes) != 0 || r.Phase != PhasePlaying {
		t.Fatalf("expected votes cleared and still playing")
	}

	// Lewati cooldown agar test bisa melanjutkan simulasi voting bulat
	r.TerminateVoteCooldowns = make(map[string]int64)

	// All 6 vote yes -> PhaseFinished
	r.Players[2].Score = 9
	for i := 0; i < 6; i++ {
		if err := r.VoteTerminate("s"+string(rune('1'+i)), true); err != nil {
			t.Fatalf("VoteTerminate %d failed: %v", i, err)
		}
	}
	if r.Phase != PhaseFinished || r.WinnerID != r.Players[2].ID {
		t.Fatalf("expected PhaseFinished with winner %s, got phase=%s winner=%s", r.Players[2].ID, r.Phase, r.WinnerID)
	}
}

func TestSkipTimedOutTurn(t *testing.T) {
	r := NewRoom("TIM-001", 15, 2, false, 60, "")
	r.Players = append(r.Players,
		&Player{SessionToken: "s1", ID: "p1", Username: "A", IsHost: true, Connected: true, Tokens: NewGemSet(), Bonuses: NewGemSet()},
		&Player{SessionToken: "s2", ID: "p2", Username: "B", Connected: true, Tokens: NewGemSet(), Bonuses: NewGemSet()},
	)
	if err := r.StartGame("s1"); err != nil {
		t.Fatalf("StartGame failed: %v", err)
	}

	// Belum timeout -> tidak boleh di-skip
	skipped, err := r.SkipTimedOutTurn(r.TurnStartedAt, r.TurnIndex)
	if err != nil || skipped {
		t.Fatalf("expected not skipped before deadline, got skipped=%v err=%v", skipped, err)
	}

	// Simulasi sudah lewat 60 detik
	r.TurnStartedAt -= 61
	firstTurnIdx := r.TurnIndex
	skipped, err = r.SkipTimedOutTurn(r.TurnStartedAt, firstTurnIdx)
	if err != nil || !skipped {
		t.Fatalf("expected turn to be skipped after 61s, got skipped=%v err=%v", skipped, err)
	}
	if r.TurnIndex == firstTurnIdx {
		t.Fatalf("expected TurnIndex to advance after skip")
	}
}

func TestVoteTerminateDurationAndCooldown(t *testing.T) {
	r := NewRoom("VOT-001", 15, 2, false, 0, "")
	r.Players = append(r.Players,
		&Player{SessionToken: "s1", ID: "p1", Username: "A", IsHost: true, Connected: true, Tokens: NewGemSet(), Bonuses: NewGemSet()},
		&Player{SessionToken: "s2", ID: "p2", Username: "B", Connected: true, Tokens: NewGemSet(), Bonuses: NewGemSet()},
	)
	if err := r.StartGame("s1"); err != nil {
		t.Fatalf("StartGame failed: %v", err)
	}

	if err := r.VoteTerminate("s1", true); err != nil {
		t.Fatalf("first VoteTerminate failed: %v", err)
	}
	if r.TerminateVoteExpiresAt == 0 {
		t.Fatalf("expected TerminateVoteExpiresAt to be set")
	}

	// Simulasikan waktu habis 8 detik
	r.TerminateVoteExpiresAt -= 9
	expired, err := r.ExpireTerminateVote(r.TerminateVoteExpiresAt)
	if err != nil || !expired {
		t.Fatalf("expected vote to expire, got expired=%v err=%v", expired, err)
	}
	if len(r.TerminateVotes) != 0 || r.TerminateVoteCooldowns["p1"] == 0 {
		t.Fatalf("expected votes cleared and initiator cooldown set")
	}

	// Spam vote dari user1 saat cooldown harus ditolak
	if err := r.VoteTerminate("s1", true); err == nil {
		t.Fatalf("expected VoteTerminate by initiator to fail during 60s cooldown")
	}

	// User2 TIDAK kena cooldown sehingga tetap bisa memulai vote
	if err := r.VoteTerminate("s2", true); err != nil {
		t.Fatalf("expected VoteTerminate by user2 to succeed while user1 is on cooldown, got %v", err)
	}
	// Batalkan vote user2
	if err := r.VoteTerminate("s1", false); err != nil {
		t.Fatalf("reject by s1 failed: %v", err)
	}

	// Setelah cooldown user1 selesai, user1 bisa mulai vote lagi
	r.TerminateVoteCooldowns["p1"] -= 61
	if err := r.VoteTerminate("s1", true); err != nil {
		t.Fatalf("expected VoteTerminate by user1 to succeed after cooldown, got %v", err)
	}
}
