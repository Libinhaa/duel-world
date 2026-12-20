package social

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/gofiber/contrib/websocket"
)

type chatClient struct {
	accountID string
	guildID   string
	conn      *websocket.Conn
	mu        sync.Mutex
}

func (c *chatClient) send(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn.WriteMessage(websocket.TextMessage, data)
}

// ChatHub tracks connected WebSocket clients and delivers real-time chat messages
// scoped by channel (global, trade, guild, dm).
type ChatHub struct {
	svc     *Service
	mu      sync.RWMutex
	clients map[*chatClient]struct{}
}

func NewChatHub(svc *Service) *ChatHub {
	return &ChatHub{
		svc:     svc,
		clients: make(map[*chatClient]struct{}),
	}
}

func (h *ChatHub) Broadcast(msg *ChatMessage) {
	if msg == nil {
		return
	}
	payload := map[string]interface{}{
		"type":    "chat_message",
		"message": msg,
	}
	h.mu.RLock()
	targets := make([]*chatClient, 0, len(h.clients))
	for cl := range h.clients {
		switch msg.Channel {
		case "global", "trade":
			targets = append(targets, cl)
		case "guild":
			if cl.guildID != "" && cl.guildID == msg.GuildID {
				targets = append(targets, cl)
			}
		case "dm":
			if cl.accountID == msg.SenderID || cl.accountID == msg.RecipientID {
				targets = append(targets, cl)
			}
		}
	}
	h.mu.RUnlock()

	for _, cl := range targets {
		_ = cl.send(payload)
	}
}

func (h *ChatHub) HandleWS(conn *websocket.Conn, accountID string) {
	guildID, _ := h.svc.playerGuildInfo(context.Background(), accountID)
	h.svc.TouchPresence(context.Background(), accountID)
	cl := &chatClient{accountID: accountID, guildID: guildID, conn: conn}

	h.mu.Lock()
	h.clients[cl] = struct{}{}
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clients, cl)
		h.mu.Unlock()
		_ = conn.Close()
	}()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}
