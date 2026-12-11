package game

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

// NewRoom membuat room baru dalam fase LOBBY dengan target poin menang (15-50), maks pemain (2-8), sembunyikan chip lawan, batas waktu giliran (detik, 0 = tanpa batas), dan password opsional.
func NewRoom(code string, targetPoints, maxPlayers int, hideOpponentChips bool, turnTimeLimitSec int, password string) *Room {
	if targetPoints < 15 || targetPoints > 50 {
		targetPoints = 15
	}
	if maxPlayers < 2 || maxPlayers > 8 {
		maxPlayers = 4
	}
	if turnTimeLimitSec < 0 {
		turnTimeLimitSec = 0
	}
	cleanPassword := sanitizeNumericPassword(password)
	return &Room{
		Code:              code,
		Phase:             PhaseLobby,
		TargetPoints:      targetPoints,
		MaxPlayers:        maxPlayers,
		HideOpponentChips: hideOpponentChips,
		TurnTimeLimitSec:  turnTimeLimitSec,
		Password:          cleanPassword,
		HasPassword:            cleanPassword != "",
		TerminateVotes:         make([]string, 0),
		TerminateVoteCooldowns: make(map[string]int64),
		Players:           make([]*Player, 0, maxPlayers),
		Bank:          NewGemSet(),
		Nobles:        make([]Noble, 0),
		BoardTier1:    make([]*Card, 4),
		BoardTier2:    make([]*Card, 4),
		BoardTier3:    make([]*Card, 4),
		Logs:          make([]string, 0),
		Chats:         make([]ChatMessage, 0),
		LastUpdatedAt: time.Now().Unix(),
	}
}

// ValidateNumericPassword memastikan password hanya berisi angka 0-9 maksimal 6 digit (atau kosong).
func ValidateNumericPassword(raw string) (string, error) {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return "", nil
	}
	if len(clean) > 6 {
		return "", fmt.Errorf("password maksimal 6 digit angka")
	}
	for _, ch := range clean {
		if ch < '0' || ch > '9' {
			return "", fmt.Errorf("password hanya boleh berisi angka (0-9)")
		}
	}
	return clean, nil
}

func sanitizeNumericPassword(raw string) string {
	var b strings.Builder
	for _, ch := range strings.TrimSpace(raw) {
		if ch >= '0' && ch <= '9' {
			b.WriteRune(ch)
			if b.Len() >= 6 {
				break
			}
		}
	}
	return b.String()
}

// AddLog menambahkan pesan log terbaru (maksimal 50 entri terakhir).
func (r *Room) AddLog(msg string) {
	r.Logs = append(r.Logs, msg)
	if len(r.Logs) > 50 {
		r.Logs = r.Logs[len(r.Logs)-50:]
	}
}

func shuffleCards(cards []Card) []Card {
	rand.Shuffle(len(cards), func(i, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
	return cards
}

func shuffleNobles(nobles []Noble) []Noble {
	rand.Shuffle(len(nobles), func(i, j int) {
		nobles[i], nobles[j] = nobles[j], nobles[i]
	})
	return nobles
}

func dealFour(deck *[]Card) []*Card {
	board := make([]*Card, 4)
	for i := 0; i < 4; i++ {
		if len(*deck) > 0 {
			c := (*deck)[0]
			*deck = (*deck)[1:]
			board[i] = &c
		}
	}
	return board
}

// DeckMultiplier menentukan kelipatan dek berdasarkan jumlah pemain dan target poin.
func DeckMultiplier(playerCount, targetPoints int) int {
	if playerCount < 4 {
		playerCount = 4
	}
	if targetPoints < 15 {
		targetPoints = 15
	}
	// ceil((playerCount / 4) * (targetPoints / 15))
	num := playerCount * targetPoints
	den := 60
	mult := (num + den - 1) / den
	if mult < 1 {
		return 1
	}
	return mult
}

func buildScaledNobles(base []Noble, needed int) []Noble {
	if needed <= len(base) {
		out := make([]Noble, len(base))
		copy(out, base)
		return shuffleNobles(out)[:needed]
	}
	out := make([]Noble, 0, needed)
	copyIdx := 1
	for len(out) < needed {
		batch := make([]Noble, len(base))
		copy(batch, base)
		shuffleNobles(batch)
		for _, n := range batch {
			if copyIdx > 1 {
				n.ID = fmt.Sprintf("%s_x%d", n.ID, copyIdx)
			}
			out = append(out, n)
			if len(out) == needed {
				break
			}
		}
		copyIdx++
	}
	return out
}

func buildScaledDeck(base []Card, multiplier int) []Card {
	if multiplier <= 1 {
		out := make([]Card, len(base))
		copy(out, base)
		return shuffleCards(out)
	}
	out := make([]Card, 0, len(base)*multiplier)
	for m := 1; m <= multiplier; m++ {
		for _, c := range base {
			cloned := c
			if m > 1 {
				cloned.ID = fmt.Sprintf("%s_x%d", c.ID, m)
			}
			out = append(out, cloned)
		}
	}
	return shuffleCards(out)
}

// StartGame menginisialisasi papan permainan sesuai jumlah pemain (2-4) dan target poin.
func (r *Room) StartGame(senderSessionToken string) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	if r.Phase != PhaseLobby {
		return fmt.Errorf("permainan sudah dimulai")
	}

	var sender *Player
	for _, p := range r.Players {
		if p.SessionToken == senderSessionToken {
			sender = p
			break
		}
	}
	if sender == nil || !sender.IsHost {
		return fmt.Errorf("hanya host yang dapat memulai permainan")
	}
	if len(r.Players) < 2 {
		return fmt.Errorf("minimal 2 pemain untuk memulai")
	}

	// Setup bank tokens berdasarkan jumlah pemain (skala otomatis untuk 5-8 pemain)
	nPlayers := len(r.Players)
	tokenCount := 7
	goldCount := 5
	switch {
	case nPlayers <= 2:
		tokenCount = 4
	case nPlayers == 3:
		tokenCount = 5
	case nPlayers == 4:
		tokenCount = 7
	default:
		tokenCount = 7 + (nPlayers-4)*2
		goldCount = nPlayers + 1
	}
	r.Bank = GemSet{
		Diamond:  tokenCount,
		Sapphire: tokenCount,
		Emerald:  tokenCount,
		Ruby:     tokenCount,
		Onyx:     tokenCount,
		Gold:     goldCount,
	}

	multiplier := DeckMultiplier(nPlayers, r.TargetPoints)

	// Setup Nobles (jumlah pemain + kelipatan dek)
	nobleCount := nPlayers + multiplier
	r.Nobles = buildScaledNobles(GetAllNobles(), nobleCount)

	// Setup Decks & Board (skala otomatis sesuai target poin)
	r.DeckTier1 = buildScaledDeck(GetAllTier1Cards(), multiplier)
	r.DeckTier2 = buildScaledDeck(GetAllTier2Cards(), multiplier)
	r.DeckTier3 = buildScaledDeck(GetAllTier3Cards(), multiplier)

	r.BoardTier1 = dealFour(&r.DeckTier1)
	r.BoardTier2 = dealFour(&r.DeckTier2)
	r.BoardTier3 = dealFour(&r.DeckTier3)

	// Acak urutan pemain agar adil, atau biarkan urutan masuk
	rand.Shuffle(len(r.Players), func(i, j int) {
		r.Players[i], r.Players[j] = r.Players[j], r.Players[i]
	})

	for _, p := range r.Players {
		p.Score = 0
		p.Tokens = NewGemSet()
		p.Bonuses = NewGemSet()
		p.Reserved = make([]Card, 0, 3)
		p.ReservedCnt = 0
		p.Nobles = make([]Noble, 0)
		p.CardCount = 0
		p.PlayTimeSec = 0
	}

	now := time.Now().Unix()
	r.TurnIndex = 0
	r.Round = 1
	r.Phase = PhasePlaying
	r.WinnerID = ""
	r.WasFinalRound = false
	r.TerminateVotes = make([]string, 0)
	r.TerminateVoteExpiresAt = 0
	r.TerminateVoteInitiatorID = ""
	r.TerminateVoteCooldowns = make(map[string]int64)
	r.StartedAt = now
	r.FinishedAt = 0
	r.TurnStartedAt = now
	r.LastUpdatedAt = now
	if multiplier > 1 {
		r.AddLog(fmt.Sprintf("Dek diperbesar %dx (%d kartu, %d bangsawan) untuk target %d poin.", multiplier, 90*multiplier, nobleCount, r.TargetPoints))
	}
	r.AddLog(fmt.Sprintf("Permainan dimulai! Giliran pertama: %s", r.Players[0].Username))

	return nil
}

func normalizeBotDifficulty(raw string) BotDifficulty {
	switch BotDifficulty(raw) {
	case BotEasy, BotNormal, BotHard:
		return BotDifficulty(raw)
	default:
		return BotNormal
	}
}

// AddBot menambahkan pemain AI ke room selama masih di lobby (khusus host).
func (r *Room) AddBot(senderSessionToken, difficulty string) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	if r.Phase != PhaseLobby {
		return fmt.Errorf("bot hanya dapat ditambahkan di lobby")
	}

	var sender *Player
	for _, p := range r.Players {
		if p.SessionToken == senderSessionToken {
			sender = p
			break
		}
	}
	if sender == nil || !sender.IsHost {
		return fmt.Errorf("hanya host yang dapat menambahkan bot")
	}
	if len(r.Players) >= r.MaxPlayers {
		return fmt.Errorf("room sudah penuh (maksimal %d pemain)", r.MaxPlayers)
	}

	diff := normalizeBotDifficulty(difficulty)
	used := make(map[string]bool, len(r.Players))
	for _, p := range r.Players {
		used[p.ID] = true
	}

	botNum := 1
	var botID string
	for {
		candidate := fmt.Sprintf("bot%d", botNum)
		if !used[candidate] {
			botID = candidate
			break
		}
		botNum++
	}

	bot := &Player{
		SessionToken:  "bot-session-" + botID,
		ID:            botID,
		Username:      fmt.Sprintf("Bot #%d", botNum),
		IsHost:        false,
		IsBot:         true,
		BotDifficulty: diff,
		Connected:     true,
		Tokens:        NewGemSet(),
		Bonuses:       NewGemSet(),
		Reserved:      make([]Card, 0, 3),
		Nobles:        make([]Noble, 0),
	}
	r.Players = append(r.Players, bot)
	r.LastUpdatedAt = time.Now().Unix()
	r.AddLog(fmt.Sprintf("%s (%s) bergabung ke lobby", bot.Username, diff))
	return nil
}

// RemoveBot menghapus bot tertentu dari room selama masih di lobby (khusus host).
func (r *Room) RemoveBot(senderSessionToken, botID string) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	if r.Phase != PhaseLobby {
		return fmt.Errorf("bot hanya dapat dihapus di lobby")
	}

	var sender *Player
	for _, p := range r.Players {
		if p.SessionToken == senderSessionToken {
			sender = p
			break
		}
	}
	if sender == nil || !sender.IsHost {
		return fmt.Errorf("hanya host yang dapat menghapus bot")
	}

	for i, p := range r.Players {
		if p.ID == botID && p.IsBot {
			name := p.Username
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			r.LastUpdatedAt = time.Now().Unix()
			r.AddLog(fmt.Sprintf("%s dikeluarkan dari lobby", name))
			return nil
		}
	}

	return fmt.Errorf("bot tidak ditemukan")
}
