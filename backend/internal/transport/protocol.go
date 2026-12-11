package transport

import (
	"encoding/json"
	"splendor/internal/game"
)

type InboundMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type JoinRoomPayload struct {
	RoomCode     string `json:"room_code"`
	Username     string `json:"username"`
	SessionToken string `json:"session_token"`
	Password     string `json:"password"`
}

type TakeTokensPayload struct {
	Tokens []game.GemColor `json:"tokens"`
}

type ReserveCardPayload struct {
	Source    string `json:"source"` // "BOARD" atau "DECK"
	Tier      int    `json:"tier"`
	SlotIndex int    `json:"slot_index"`
}

type BuyCardPayload struct {
	Source    string `json:"source"` // "BOARD" atau "RESERVED"
	Tier      int    `json:"tier"`
	SlotIndex int    `json:"slot_index"`
}

type DiscardTokensPayload struct {
	Tokens []game.GemColor `json:"tokens"`
}

type VoteTerminatePayload struct {
	Agree bool `json:"agree"`
}

type SendChatPayload struct {
	Text string `json:"text"`
}

type AddBotPayload struct {
	Difficulty string `json:"difficulty"`
}

type RemoveBotPayload struct {
	BotID string `json:"bot_id"`
}

type OutboundState struct {
	Type       string      `json:"type"` // "STATE_SYNC"
	Room       *game.Room  `json:"room"`
	DeckCounts [3]int      `json:"deck_counts"` // [sisaTier1, sisaTier2, sisaTier3]
	MyReserved []game.Card `json:"my_reserved"` // Hanya milik penerima pesan
	MyPlayerID string      `json:"my_player_id"`
}

type OutboundError struct {
	Type    string `json:"type"` // "ERROR"
	Message string `json:"message"`
}
