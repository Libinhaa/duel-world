package cards

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

const maxFoilLevel = 5

type EvolveRequest struct {
	CardID int64 `json:"card_id"`
}

type EvolveResult struct {
	CardID       int64  `json:"card_id"`
	NewFoilLevel int    `json:"new_foil_level"`
	FoilTierName string `json:"foil_tier_name"`
	CopiesBurned int    `json:"copies_burned"`
	RemainingQty int    `json:"remaining_qty"`
	EssenceSpent int64  `json:"essence_spent"`
	DPSpent      int64  `json:"dp_spent"`
}

var foilTierNames = []string{
	"Normal",
	"Rare Foil",
	"Super Foil",
	"Ultra Foil",
	"Secret Foil",
	"Ultimate Prismatic",
}

// EvolveCard permanently burns duplicate copies of the card + Shadow Essence + DP
// to ascend an owned card's foil_level (0 -> 5), acting as a durable supply sink.
func (s *Service) EvolveCard(ctx context.Context, accountID string, cardID int64) (*EvolveResult, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	type pcRow struct {
		id          string
		qty         int
		foilLevel   int
		isTradeable bool
	}
	qRows, err := tx.Query(ctx, `
		SELECT id::text, quantity, foil_level, is_tradeable FROM player_cards
		WHERE account_id = $1 AND card_id = $2 AND quantity > 0
		ORDER BY foil_level DESC, quantity DESC FOR UPDATE`,
		accountID, cardID,
	)
	if err != nil {
		return nil, err
	}
	var rows []pcRow
	totalOwned := 0
	for qRows.Next() {
		var r pcRow
		if err := qRows.Scan(&r.id, &r.qty, &r.foilLevel, &r.isTradeable); err != nil {
			qRows.Close()
			return nil, err
		}
		rows = append(rows, r)
		totalOwned += r.qty
	}
	qRows.Close()
	if len(rows) == 0 || totalOwned <= 0 {
		return nil, fmt.Errorf("card not owned")
	}

	currentFoil := rows[0].foilLevel
	spec := FoilEvolutionSpecFor(currentFoil)
	if spec == nil {
		return nil, fmt.Errorf("card is already at maximum Ultimate Prismatic evolution")
	}
	if totalOwned < spec.MinOwned {
		return nil, fmt.Errorf("need %d copies owned to evolve to %s (permanently burns %d duplicate(s); you have %d)",
			spec.MinOwned, spec.TierName, spec.CopiesToBurn, totalOwned)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets
		SET duel_points = duel_points - $1, updated_at = NOW()
		WHERE account_id = $2 AND duel_points >= $1`,
		spec.DPCost, accountID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("need %d duplicate(s) and %d DP to evolve to %s",
			spec.CopiesToBurn, spec.DPCost, spec.TierName)
	}

	remQty := make([]int, len(rows))
	for i := range rows {
		remQty[i] = rows[i].qty
	}
	// Reserve 1 copy from highest foil bucket to ascend to NextFoilLevel
	remQty[0]--
	toBurn := spec.CopiesToBurn
	for i := len(rows) - 1; i >= 0 && toBurn > 0; i-- {
		take := remQty[i]
		if take > toBurn {
			take = toBurn
		}
		remQty[i] -= take
		toBurn -= take
	}

	if remQty[0] == 0 {
		if _, err := tx.Exec(ctx, `UPDATE player_cards SET foil_level = $1, quantity = 1 WHERE id = $2`,
			spec.NextFoilLevel, rows[0].id); err != nil {
			return nil, err
		}
	} else {
		if _, err := tx.Exec(ctx, `UPDATE player_cards SET quantity = $1 WHERE id = $2`,
			remQty[0], rows[0].id); err != nil {
			return nil, err
		}
	}
	for i := 1; i < len(rows); i++ {
		if remQty[i] == rows[i].qty {
			continue
		}
		if remQty[i] <= 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM player_cards WHERE id = $1`, rows[i].id); err != nil {
				return nil, err
			}
		} else {
			if _, err := tx.Exec(ctx, `UPDATE player_cards SET quantity = $1 WHERE id = $2`, remQty[i], rows[i].id); err != nil {
				return nil, err
			}
		}
	}
	if remQty[0] > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
			VALUES ($1, $2, 1, $3, $4)`,
			accountID, cardID, spec.NextFoilLevel, rows[0].isTradeable); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &EvolveResult{
		CardID:       cardID,
		NewFoilLevel: spec.NextFoilLevel,
		FoilTierName: spec.TierName,
		CopiesBurned: spec.CopiesToBurn,
		RemainingQty: totalOwned - spec.CopiesToBurn,
		EssenceSpent: 0,
		DPSpent:      spec.DPCost,
	}, nil
}

func (h *Handler) EvolveCard(c *fiber.Ctx) error {
	var req EvolveRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	res, err := h.svc.EvolveCard(c.Context(), c.Locals("account_id").(string), req.CardID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"evolution": res})
}
