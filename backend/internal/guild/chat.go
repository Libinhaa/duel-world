package guild

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
)

type ChatMessage struct {
	ID        string    `json:"id"`
	GuildID   string    `json:"guild_id"`
	AccountID string    `json:"account_id"`
	Username  string    `json:"username"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

type PostChatRequest struct {
	Message string `json:"message"`
}

func (s *Service) ListChat(ctx context.Context, accountID string) ([]ChatMessage, error) {
	var guildID string
	if err := s.db.QueryRow(ctx, `SELECT guild_id FROM guild_members WHERE account_id = $1`, accountID).Scan(&guildID); err != nil {
		return nil, fmt.Errorf("not in a guild")
	}
	rows, err := s.db.Query(ctx, `
		SELECT id, guild_id, account_id, username, message, created_at
		FROM guild_chat_messages WHERE guild_id = $1
		ORDER BY created_at DESC LIMIT 40`, guildID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []ChatMessage
	for rows.Next() {
		var m ChatMessage
		if rows.Scan(&m.ID, &m.GuildID, &m.AccountID, &m.Username, &m.Message, &m.CreatedAt) == nil {
			msgs = append(msgs, m)
		}
	}
	// Reverse to chronological order
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, nil
}

func (s *Service) PostChat(ctx context.Context, accountID, text string) (*ChatMessage, error) {
	text = strings.TrimSpace(text)
	rc := utf8.RuneCountInString(text)
	if rc == 0 || rc > 500 {
		return nil, fmt.Errorf("message must be 1-500 characters")
	}
	var guildID, username string
	if err := s.db.QueryRow(ctx, `
		SELECT gm.guild_id, a.username
		FROM guild_members gm JOIN accounts a ON a.id = gm.account_id
		WHERE gm.account_id = $1`, accountID,
	).Scan(&guildID, &username); err != nil {
		return nil, fmt.Errorf("must belong to a guild to chat")
	}

	var m ChatMessage
	err := s.db.QueryRow(ctx, `
		INSERT INTO guild_chat_messages (guild_id, account_id, username, message)
		VALUES ($1, $2, $3, $4)
		RETURNING id, guild_id, account_id, username, message, created_at`,
		guildID, accountID, username, text,
	).Scan(&m.ID, &m.GuildID, &m.AccountID, &m.Username, &m.Message, &m.CreatedAt)
	return &m, err
}

func (h *Handler) ListChat(c *fiber.Ctx) error {
	msgs, err := h.svc.ListChat(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"messages": msgs})
}

func (h *Handler) PostChat(c *fiber.Ctx) error {
	var req PostChatRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	m, err := h.svc.PostChat(c.Context(), c.Locals("account_id").(string), req.Message)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": m})
}
