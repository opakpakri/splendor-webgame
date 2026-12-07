package game

import (
	"fmt"
	"math/rand/v2"
	"time"
)

// NewRoom membuat room baru dalam fase LOBBY dengan target poin menang (default 15).
func NewRoom(code string, targetPoints int) *Room {
	if targetPoints < 15 || targetPoints > 50 {
		targetPoints = 15
	}
	return &Room{
		Code:          code,
		Phase:         PhaseLobby,
		TargetPoints:  targetPoints,
		Players:       make([]*Player, 0, 4),
		Bank:          NewGemSet(),
		Nobles:        make([]Noble, 0),
		BoardTier1:    make([]*Card, 4),
		BoardTier2:    make([]*Card, 4),
		BoardTier3:    make([]*Card, 4),
		Logs:          make([]string, 0),
		LastUpdatedAt: time.Now().Unix(),
	}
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

// StartGame menginisialisasi papan permainan sesuai jumlah pemain (2-4).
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

	// Setup bank tokens berdasarkan jumlah pemain
	tokenCount := 7
	switch len(r.Players) {
	case 2:
		tokenCount = 4
	case 3:
		tokenCount = 5
	case 4:
		tokenCount = 7
	}
	r.Bank = GemSet{
		Diamond:  tokenCount,
		Sapphire: tokenCount,
		Emerald:  tokenCount,
		Ruby:     tokenCount,
		Onyx:     tokenCount,
		Gold:     5,
	}

	// Setup Nobles (jumlah pemain + 1)
	allNobles := shuffleNobles(GetAllNobles())
	r.Nobles = allNobles[:len(r.Players)+1]

	// Setup Decks & Board
	r.DeckTier1 = shuffleCards(GetAllTier1Cards())
	r.DeckTier2 = shuffleCards(GetAllTier2Cards())
	r.DeckTier3 = shuffleCards(GetAllTier3Cards())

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
	}

	r.TurnIndex = 0
	r.Phase = PhasePlaying
	r.WinnerID = ""
	r.WasFinalRound = false
	r.LastUpdatedAt = time.Now().Unix()
	r.AddLog(fmt.Sprintf("Permainan dimulai! Giliran pertama: %s", r.Players[0].Username))

	return nil
}
