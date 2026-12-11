package game

import "sync"

type GemColor string

const (
	Diamond  GemColor = "diamond"
	Sapphire GemColor = "sapphire"
	Emerald  GemColor = "emerald"
	Ruby     GemColor = "ruby"
	Onyx     GemColor = "onyx"
	Gold     GemColor = "gold"
)

var StandardGems = []GemColor{Diamond, Sapphire, Emerald, Ruby, Onyx}
var AllGems = []GemColor{Diamond, Sapphire, Emerald, Ruby, Onyx, Gold}

// GemSet merepresentasikan stok bank, harga kartu, atau token pemain
type GemSet map[GemColor]int

func NewGemSet() GemSet {
	return GemSet{
		Diamond:  0,
		Sapphire: 0,
		Emerald:  0,
		Ruby:     0,
		Onyx:     0,
		Gold:     0,
	}
}

func (g GemSet) Total() int {
	total := 0
	for _, c := range AllGems {
		total += g[c]
	}
	return total
}

func IsStandardGem(c GemColor) bool {
	for _, g := range StandardGems {
		if g == c {
			return true
		}
	}
	return false
}

type Card struct {
	ID       string   `json:"id"`
	Tier     int      `json:"tier"`     // 1, 2, atau 3
	Points   int      `json:"points"`   // 0 - 5
	Discount GemColor `json:"discount"` // Bonus warna permanen
	Cost     GemSet   `json:"cost"`
}

type Noble struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Points       int    `json:"points"` // Selalu 3 poin
	Requirements GemSet `json:"requirements"`
}

type ChatMessage struct {
	PlayerID string `json:"player_id"`
	Username string `json:"username"`
	Text     string `json:"text"`
	SentAt   int64  `json:"sent_at"`
}

type BotDifficulty string

const (
	BotEasy   BotDifficulty = "easy"
	BotNormal BotDifficulty = "normal"
	BotHard   BotDifficulty = "hard"
)

type Player struct {
	SessionToken  string        `json:"-"`              // Tidak pernah di-broadcast ke pemain lain
	ID            string        `json:"id"`
	Username      string        `json:"username"`
	IsHost        bool          `json:"is_host"`
	IsBot         bool          `json:"is_bot"`
	BotDifficulty BotDifficulty `json:"bot_difficulty,omitempty"`
	Connected     bool          `json:"connected"`
	Score        int     `json:"score"`
	Tokens       GemSet  `json:"tokens"`
	Bonuses      GemSet  `json:"bonuses"`        // Akumulasi diskon permanen dari kartu
	Reserved     []Card  `json:"-"`              // Disembunyikan dari lawan (kirim via state privat)
	ReservedCnt  int     `json:"reserved_count"` // Lawan hanya melihat jumlahnya (0-3)
	Nobles       []Noble `json:"nobles"`
	CardCount    int     `json:"card_count"`     // Untuk tie-breaker
	PlayTimeSec  int64   `json:"play_time_sec"`  // Total durasi giliran pemain (detik)
}

type RoomPhase string

const (
	PhaseLobby         RoomPhase = "LOBBY"
	PhasePlaying       RoomPhase = "PLAYING"
	PhaseDiscardExcess RoomPhase = "DISCARD_EXCESS" // Jika token > 10 di akhir giliran
	PhaseFinalRound    RoomPhase = "FINAL_ROUND"    // Seseorang mencapai >= 15 poin
	PhaseFinished      RoomPhase = "FINISHED"
)

type Room struct {
	Mu             sync.RWMutex `json:"-"`
	Code           string       `json:"code"`
	Phase          RoomPhase    `json:"phase"`
	TargetPoints      int          `json:"target_points"`
	MaxPlayers        int          `json:"max_players"`
	HideOpponentChips bool         `json:"hide_opponent_chips"`
	TurnTimeLimitSec  int          `json:"turn_time_limit_sec"`
	Password          string       `json:"-"`
	HasPassword                bool             `json:"has_password"`
	TerminateVotes             []string         `json:"terminate_votes"`
	TerminateVoteExpiresAt     int64            `json:"terminate_vote_expires_at,omitempty"`
	TerminateVoteCooldowns     map[string]int64 `json:"terminate_vote_cooldowns,omitempty"`
	TerminateVoteInitiatorID   string           `json:"-"`
	Players        []*Player    `json:"players"`
	TurnIndex     int          `json:"turn_index"`
	Round         int          `json:"round"`
	Bank          GemSet       `json:"bank"`
	Nobles        []Noble      `json:"nobles"`
	BoardTier1    []*Card      `json:"board_tier1"` // Selalu panjang 4 (nil jika dek habis)
	BoardTier2    []*Card      `json:"board_tier2"`
	BoardTier3    []*Card      `json:"board_tier3"`
	DeckTier1     []Card       `json:"-"` // Tertutup (hanya kirim sisa panjangnya)
	DeckTier2     []Card       `json:"-"`
	DeckTier3     []Card       `json:"-"`
	WinnerID      string        `json:"winner_id,omitempty"`
	Logs          []string      `json:"logs"`
	Chats         []ChatMessage `json:"chats"`
	StartedAt     int64         `json:"started_at,omitempty"`
	FinishedAt    int64        `json:"finished_at,omitempty"`
	TurnStartedAt int64        `json:"turn_started_at,omitempty"`
	LastUpdatedAt int64        `json:"-"`
	WasFinalRound bool         `json:"-"` // Melacak apakah PhaseDiscardExcess berasal dari PhaseFinalRound
}
