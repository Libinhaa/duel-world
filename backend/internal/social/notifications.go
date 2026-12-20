package social

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

type NotificationItem struct {
	ID       string `json:"id"`
	Type     string `json:"type"`     // friend_request | friendly_challenge | friendly_room | trade_offer | guild_raid_chest
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Tab      string `json:"tab"`      // friends | market
	ActionID string `json:"action_id,omitempty"`
}

func (s *Service) GetNotifications(ctx context.Context, callerID string) ([]NotificationItem, error) {
	items := make([]NotificationItem, 0)

	// 1. Incoming pending friend requests
	fRows, err := s.db.Query(ctx, `
		SELECT f.id::text, a.username
		FROM friendships f
		JOIN accounts a ON a.id = f.requester_id
		WHERE f.addressee_id = $1::uuid AND f.status = 'pending'
		ORDER BY f.created_at DESC LIMIT 8`, callerID)
	if err == nil {
		for fRows.Next() {
			var fid, uname string
			if fRows.Scan(&fid, &uname) == nil {
				items = append(items, NotificationItem{
					ID:       "fr-" + fid,
					Type:     "friend_request",
					Title:    "📨 Friend Request",
					Subtitle: fmt.Sprintf("%s wants to add you as a friend", uname),
					Tab:      "friends",
					ActionID: fid,
				})
			}
		}
		fRows.Close()
	}

	// 2. Active friendly challenges (incoming pending OR accepted ready-to-join)
	cRows, err := s.db.Query(ctx, `
		SELECT fc.id::text, fc.status, a.username
		FROM friendly_challenges fc
		JOIN accounts a ON a.id = CASE WHEN fc.challenger_id = $1::uuid THEN fc.opponent_id ELSE fc.challenger_id END
		WHERE (fc.opponent_id = $1::uuid AND fc.status IN ('pending', 'accepted') AND fc.expires_at > NOW())
		   OR (fc.challenger_id = $1::uuid AND fc.status = 'accepted' AND fc.expires_at > NOW())
		ORDER BY fc.created_at DESC LIMIT 8`, callerID)
	if err == nil {
		for cRows.Next() {
			var cid, st, uname string
			if cRows.Scan(&cid, &st, &uname) == nil {
				if st == "accepted" {
					items = append(items, NotificationItem{
						ID:       "fc-room-" + cid,
						Type:     "friendly_room",
						Title:    "⚔️ Private 1v1 Room Ready",
						Subtitle: fmt.Sprintf("Click to join friendly duel vs %s", uname),
						Tab:      "friends",
						ActionID: cid,
					})
				} else {
					items = append(items, NotificationItem{
						ID:       "fc-" + cid,
						Type:     "friendly_challenge",
						Title:    "⚔️ Friendly Duel Challenge",
						Subtitle: fmt.Sprintf("%s challenged you to a 1v1 duel", uname),
						Tab:      "friends",
						ActionID: cid,
					})
				}
			}
		}
		cRows.Close()
	}

	// 3. Pending direct escrow trades waiting for caller's confirmation
	tRows, err := s.db.Query(ctx, `
		SELECT t.id::text, a.username
		FROM trades t
		JOIN accounts a ON a.id = CASE WHEN t.initiator_id = $1::uuid THEN t.receiver_id ELSE t.initiator_id END
		WHERE t.status IN ('pending', 'confirmed_a', 'confirmed_b')
		  AND ((t.initiator_id = $1::uuid AND t.initiator_confirmed = FALSE)
		    OR (t.receiver_id = $1::uuid AND t.receiver_confirmed = FALSE))
		ORDER BY t.created_at DESC LIMIT 8`, callerID)
	if err == nil {
		for tRows.Next() {
			var tid, uname string
			if tRows.Scan(&tid, &uname) == nil {
				items = append(items, NotificationItem{
					ID:       "tr-" + tid,
					Type:     "trade_offer",
					Title:    "🤝 Trade Confirmation Needed",
					Subtitle: fmt.Sprintf("Escrow trade waiting with %s", uname),
					Tab:      "market",
					ActionID: tid,
				})
			}
		}
		tRows.Close()
	}

	// 4. Unclaimed Co-op Guild Raid chests
	if gr, err := s.GetGuildRaidCoop(ctx, callerID); err == nil && gr.InGuild {
		for _, t := range gr.Tiers {
			if t.Unlocked && !t.Claimed {
				items = append(items, NotificationItem{
					ID:       fmt.Sprintf("gr-%d", t.DamageTarget),
					Type:     "guild_raid_chest",
					Title:    "🎁 Guild Raid Chest Ready",
					Subtitle: fmt.Sprintf("%s unlocked — claim your share!", t.Label),
					Tab:      "friends",
				})
			}
		}
	}

	return items, nil
}

func (h *Handler) GetNotifications(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	items, err := h.svc.GetNotifications(c.Context(), callerID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"count": len(items), "items": items})
}
