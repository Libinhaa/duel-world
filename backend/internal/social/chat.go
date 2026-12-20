package social

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type ChatMessage struct {
	ID              string    `json:"id"`
	Channel         string    `json:"channel"`
	Lang            string    `json:"lang"`
	GuildID         string    `json:"guild_id,omitempty"`
	RecipientID     string    `json:"recipient_id,omitempty"`
	SenderID        string    `json:"sender_id"`
	SenderName      string    `json:"sender_name"`
	SenderDuelistID int64     `json:"sender_duelist_id"`
	SenderGuildTag  string    `json:"sender_guild_tag,omitempty"`
	Message         string    `json:"message"`
	CardID          int64     `json:"card_id,omitempty"`
	CardName        string    `json:"card_name,omitempty"`
	CardImage       string    `json:"card_image,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type SendChatPayload struct {
	Channel     string `json:"channel"`
	Lang        string `json:"lang"`
	RecipientID string `json:"recipient_id"`
	Message     string `json:"message"`
	CardID      int64  `json:"card_id"`
}

func normalizeChatChannel(raw string) (string, error) {
	ch := strings.ToLower(strings.TrimSpace(raw))
	switch ch {
	case "global", "trade", "guild", "dm":
		return ch, nil
	default:
		return "", fmt.Errorf("invalid channel %q (use global, trade, guild, or dm)", raw)
	}
}

func normalizeChatLang(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "en":
		return "en"
	case "pt-br", "pt":
		return "pt-BR"
	case "es":
		return "es"
	default:
		return "all"
	}
}

func (s *Service) playerGuildInfo(ctx context.Context, accountID string) (guildID, guildTag string) {
	_ = s.db.QueryRow(ctx, `
		SELECT gm.guild_id::text, COALESCE(g.tag, '')
		FROM guild_members gm
		JOIN guilds g ON g.id = gm.guild_id
		WHERE gm.account_id = $1::uuid`, accountID,
	).Scan(&guildID, &guildTag)
	return
}

func (s *Service) ListChatHistory(ctx context.Context, callerID, rawChannel, rawLang, peerID string) ([]ChatMessage, error) {
	ch, err := normalizeChatChannel(rawChannel)
	if err != nil {
		return nil, err
	}
	lang := normalizeChatLang(rawLang)
	guildID, _ := s.playerGuildInfo(ctx, callerID)

	var query string
	var args []interface{}

	switch ch {
	case "global", "trade":
		if lang == "all" {
			query = `
				SELECT id::text, channel, lang, COALESCE(guild_id::text,''), COALESCE(recipient_id::text,''),
				       sender_id::text, sender_name, sender_duelist_id, sender_guild_tag,
				       message, COALESCE(card_id,0), card_name, card_image, created_at
				FROM chat_messages
				WHERE channel = $1
				ORDER BY created_at DESC LIMIT 50`
			args = []interface{}{ch}
		} else {
			query = `
				SELECT id::text, channel, lang, COALESCE(guild_id::text,''), COALESCE(recipient_id::text,''),
				       sender_id::text, sender_name, sender_duelist_id, sender_guild_tag,
				       message, COALESCE(card_id,0), card_name, card_image, created_at
				FROM chat_messages
				WHERE channel = $1 AND (lang = $2 OR lang = 'all')
				ORDER BY created_at DESC LIMIT 50`
			args = []interface{}{ch, lang}
		}
	case "guild":
		if guildID == "" {
			return []ChatMessage{}, nil
		}
		query = `
			SELECT id::text, channel, lang, COALESCE(guild_id::text,''), COALESCE(recipient_id::text,''),
			       sender_id::text, sender_name, sender_duelist_id, sender_guild_tag,
			       message, COALESCE(card_id,0), card_name, card_image, created_at
			FROM chat_messages
			WHERE channel = 'guild' AND guild_id = $1::uuid
			ORDER BY created_at DESC LIMIT 50`
		args = []interface{}{guildID}
	case "dm":
		peerID = strings.TrimSpace(peerID)
		if peerID == "" {
			return []ChatMessage{}, nil
		}
		query = `
			SELECT id::text, channel, lang, COALESCE(guild_id::text,''), COALESCE(recipient_id::text,''),
			       sender_id::text, sender_name, sender_duelist_id, sender_guild_tag,
			       message, COALESCE(card_id,0), card_name, card_image, created_at
			FROM chat_messages
			WHERE channel = 'dm'
			  AND LEAST(sender_id, recipient_id) = LEAST($1::uuid, $2::uuid)
			  AND GREATEST(sender_id, recipient_id) = GREATEST($1::uuid, $2::uuid)
			ORDER BY created_at DESC LIMIT 50`
		args = []interface{}{callerID, peerID}
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := make([]ChatMessage, 0)
	for rows.Next() {
		var m ChatMessage
		if err := rows.Scan(&m.ID, &m.Channel, &m.Lang, &m.GuildID, &m.RecipientID,
			&m.SenderID, &m.SenderName, &m.SenderDuelistID, &m.SenderGuildTag,
			&m.Message, &m.CardID, &m.CardName, &m.CardImage, &m.CreatedAt); err == nil {
			msgs = append(msgs, m)
		}
	}
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, nil
}

func (s *Service) SendChatMessage(ctx context.Context, callerID string, req SendChatPayload) (*ChatMessage, error) {
	ch, err := normalizeChatChannel(req.Channel)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(req.Message)
	if text == "" && req.CardID <= 0 {
		return nil, fmt.Errorf("message cannot be empty")
	}
	if len(text) > 400 {
		return nil, fmt.Errorf("message must be at most 400 characters")
	}
	lang := normalizeChatLang(req.Lang)

	var username string
	var duelistID int64
	if err := s.db.QueryRow(ctx, `SELECT username, duelist_id FROM accounts WHERE id = $1::uuid AND is_banned = FALSE`, callerID).Scan(&username, &duelistID); err != nil {
		return nil, fmt.Errorf("account not found")
	}
	guildID, guildTag := s.playerGuildInfo(ctx, callerID)

	var guildArg interface{}
	var recipArg interface{}
	if ch == "guild" {
		if guildID == "" {
			return nil, fmt.Errorf("join a guild first to chat in Guild channel")
		}
		guildArg = guildID
	}
	if ch == "dm" {
		recip := strings.TrimSpace(req.RecipientID)
		if recip == "" || recip == callerID {
			return nil, fmt.Errorf("select a valid recipient for DM")
		}
		recipArg = recip
	}

	var cardArg interface{}
	var cardName, cardImg string
	if req.CardID > 0 {
		if err := s.db.QueryRow(ctx, `SELECT name, COALESCE(image_url_small,'') FROM cards WHERE id = $1`, req.CardID).Scan(&cardName, &cardImg); err == nil {
			cardArg = req.CardID
			if text == "" {
				text = fmt.Sprintf("[%s]", cardName)
			}
		}
	}

	var m ChatMessage
	err = s.db.QueryRow(ctx, `
		INSERT INTO chat_messages (
			channel, lang, guild_id, recipient_id,
			sender_id, sender_name, sender_duelist_id, sender_guild_tag,
			message, card_id, card_name, card_image
		) VALUES ($1, $2, $3, $4, $5::uuid, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id::text, channel, lang, COALESCE(guild_id::text,''), COALESCE(recipient_id::text,''),
		          sender_id::text, sender_name, sender_duelist_id, sender_guild_tag,
		          message, COALESCE(card_id,0), card_name, card_image, created_at`,
		ch, lang, guildArg, recipArg,
		callerID, username, duelistID, guildTag,
		text, cardArg, cardName, cardImg,
	).Scan(&m.ID, &m.Channel, &m.Lang, &m.GuildID, &m.RecipientID,
		&m.SenderID, &m.SenderName, &m.SenderDuelistID, &m.SenderGuildTag,
		&m.Message, &m.CardID, &m.CardName, &m.CardImage, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (h *Handler) GetChatHistory(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	h.svc.TouchPresence(c.Context(), callerID)
	msgs, err := h.svc.ListChatHistory(c.Context(), callerID, c.Query("channel", "global"), c.Query("lang", "all"), c.Query("peer_id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"messages": msgs})
}

func (h *Handler) PostChatMessage(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	h.svc.TouchPresence(c.Context(), callerID)
	var req SendChatPayload
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	msg, err := h.svc.SendChatMessage(c.Context(), callerID, req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if h.hub != nil {
		h.hub.Broadcast(msg)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": msg})
}
