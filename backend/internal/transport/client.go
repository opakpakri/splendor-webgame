package transport

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 30 * time.Second
	maxMessageSize = 4096
)

var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	hub          *Hub
	conn         *websocket.Conn
	send         chan []byte
	roomSession  *RoomSession
	sessionToken string
	playerID     string
}

func NewClient(hub *Hub, conn *websocket.Conn) *Client {
	return &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 32),
	}
}

func (c *Client) SendBytes(data []byte) {
	select {
	case c.send <- data:
	default:
		// Buffer penuh, abaikan agar tidak memblokir pemain lain
	}
}

func (c *Client) SendError(msg string) {
	data, err := json.Marshal(OutboundError{
		Type:    "ERROR",
		Message: msg,
	})
	if err == nil {
		c.SendBytes(data)
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.RemoveClient(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("ws read error: %v", err)
			}
			break
		}

		var env InboundMessage
		if err := json.Unmarshal(message, &env); err != nil {
			c.SendError("Format pesan tidak valid")
			continue
		}

		c.handleMessage(env)
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handleMessage(env InboundMessage) {
	if env.Type == "JOIN_ROOM" {
		var p JoinRoomPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload JOIN_ROOM tidak valid")
			return
		}
		rs, ok := c.hub.GetRoomSession(p.RoomCode)
		if !ok {
			c.SendError("Room tidak ditemukan")
			return
		}
		if err := c.hub.JoinOrReconnect(rs, c, p.Username, p.SessionToken, p.Password); err != nil {
			c.SendError(err.Error())
		}
		return
	}

	if c.roomSession == nil {
		c.SendError("Anda belum bergabung ke room")
		return
	}

	rs := c.roomSession
	var actionErr error

	switch env.Type {
	case "START_GAME":
		actionErr = rs.Room.StartGame(c.sessionToken)
	case "LEAVE_ROOM":
		c.hub.LeaveRoom(c)
		return
	case "ADD_BOT":
		var p AddBotPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload ADD_BOT tidak valid")
			return
		}
		actionErr = rs.Room.AddBot(c.sessionToken, p.Difficulty)
	case "REMOVE_BOT":
		var p RemoveBotPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload REMOVE_BOT tidak valid")
			return
		}
		actionErr = rs.Room.RemoveBot(c.sessionToken, p.BotID)
	case "TAKE_TOKENS":
		var p TakeTokensPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload TAKE_TOKENS tidak valid")
			return
		}
		actionErr = rs.Room.TakeTokens(c.sessionToken, p.Tokens)
	case "RESERVE_CARD":
		var p ReserveCardPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload RESERVE_CARD tidak valid")
			return
		}
		actionErr = rs.Room.ReserveCard(c.sessionToken, p.Source, p.Tier, p.SlotIndex)
	case "BUY_CARD":
		var p BuyCardPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload BUY_CARD tidak valid")
			return
		}
		actionErr = rs.Room.BuyCard(c.sessionToken, p.Source, p.Tier, p.SlotIndex)
	case "DISCARD_TOKENS":
		var p DiscardTokensPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload DISCARD_TOKENS tidak valid")
			return
		}
		actionErr = rs.Room.DiscardTokens(c.sessionToken, p.Tokens)
	case "VOTE_TERMINATE":
		var p VoteTerminatePayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload VOTE_TERMINATE tidak valid")
			return
		}
		actionErr = rs.Room.VoteTerminate(c.sessionToken, p.Agree)
	case "SEND_CHAT":
		var p SendChatPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			c.SendError("Payload SEND_CHAT tidak valid")
			return
		}
		actionErr = rs.Room.SendChat(c.sessionToken, p.Text)
	default:
		c.SendError("Tipe aksi tidak dikenal: " + env.Type)
		return
	}

	if actionErr != nil {
		c.SendError(actionErr.Error())
		return
	}

	c.hub.BroadcastState(rs)
}
