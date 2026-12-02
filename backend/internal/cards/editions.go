package cards

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v2"
)

type Edition struct {
	Code          string `json:"code"`
	SetName       string `json:"set_name"`
	Era           string `json:"era"`
	Season        int    `json:"season"`
	ReleaseOrder  int    `json:"release_order"`
	FarmZoneTier  int    `json:"farm_zone_tier"`
	PackCostDP    int64  `json:"pack_cost_dp"`
	PackCostSC    int    `json:"pack_cost_sc"`
	IsUnlocked    bool   `json:"is_unlocked"`
	AccentColor   string `json:"accent_color"`
	HeadlineCards string `json:"headline_cards"`
	Description   string `json:"description"`
	CardCount     int    `json:"card_count"`
}

func (s *Service) ListEditions(ctx context.Context) ([]Edition, error) {
	rows, err := s.db.Query(ctx, `
		SELECT e.code, e.set_name, e.era, e.season, e.release_order, e.farm_zone_tier,
		       e.pack_cost_dp, e.pack_cost_sc, e.is_unlocked, e.accent_color,
		       e.headline_cards, e.description,
		       COALESCE((SELECT COUNT(DISTINCT card_id) FROM card_set_membership csm WHERE csm.set_name = e.set_name), 0) AS card_count
		FROM editions e
		ORDER BY e.release_order ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Edition
	for rows.Next() {
		var e Edition
		if err := rows.Scan(
			&e.Code, &e.SetName, &e.Era, &e.Season, &e.ReleaseOrder, &e.FarmZoneTier,
			&e.PackCostDP, &e.PackCostSC, &e.IsUnlocked, &e.AccentColor,
			&e.HeadlineCards, &e.Description, &e.CardCount,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// SyncUnlockedEditions populates card_set_membership for all unlocked editions
// directly from YGOProDeck (?cardset=...) if any unlocked edition has 0 mapped cards.
func (s *Service) SyncUnlockedEditions(ctx context.Context) {
	editions, err := s.ListEditions(ctx)
	if err != nil {
		log.Printf("[editions] list failed: %v", err)
		return
	}
	for _, ed := range editions {
		if !ed.IsUnlocked || ed.CardCount > 0 {
			continue
		}
		endpoint := fmt.Sprintf("%s/cardinfo.php?cardset=%s", s.cfg.YGOAPIBaseURL, url.QueryEscape(ed.SetName))
		var resp ygoAPIResponse
		if err := s.fetchJSON(ctx, endpoint, &resp); err != nil {
			log.Printf("[editions] sync %s (%s) failed: %v", ed.Code, ed.SetName, err)
			continue
		}
		mapped := 0
		for _, c := range resp.Data {
			_, _, _ = s.upsertCard(ctx, c)
			setCode := ed.Code
			setRarity := "Common"
			for _, cs := range c.Sets {
				if cs.SetName == ed.SetName {
					if cs.SetCode != "" {
						setCode = cs.SetCode
					}
					if cs.SetRarity != "" {
						setRarity = cs.SetRarity
					}
					break
				}
			}
			if _, err := s.db.Exec(ctx, `
				INSERT INTO card_set_membership (card_id, set_name, set_code, set_rarity)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (card_id, set_name) DO UPDATE SET set_code = $3, set_rarity = $4`,
				c.ID, ed.SetName, setCode, setRarity,
			); err == nil {
				mapped++
			}
			_, _ = s.db.Exec(ctx, `UPDATE cards SET is_in_pool = TRUE, season_added = COALESCE(season_added, $1) WHERE id = $2`, ed.Season, c.ID)
		}
		log.Printf("[editions] Synced %s (%s): %d cards mapped", ed.Code, ed.SetName, mapped)
		time.Sleep(120 * time.Millisecond)
	}
}

func (h *Handler) ListEditions(c *fiber.Ctx) error {
	editions, err := h.svc.ListEditions(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"editions": editions})
}
