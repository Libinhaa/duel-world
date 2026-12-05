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

	var pcID string
	var ownedQty, currentFoil int
	err = tx.QueryRow(ctx, `
		SELECT id::text, quantity, foil_level FROM player_cards
		WHERE account_id = $1 AND card_id = $2
		ORDER BY foil_level DESC, quantity DESC LIMIT 1 FOR UPDATE`,
		accountID, cardID,
	).Scan(&pcID, &ownedQty, &currentFoil)
	if err != nil {
		return nil, fmt.Errorf("card not owned")
	}

	spec := FoilEvolutionSpecFor(currentFoil)
	if spec == nil {
		return nil, fmt.Errorf("card is already at maximum Ultimate Prismatic evolution")
	}
	if ownedQty < spec.MinOwned {
		return nil, fmt.Errorf("need %d copies owned to evolve to %s (permanently burns %d duplicate(s); you have %d)",
			spec.MinOwned, spec.TierName, spec.CopiesToBurn, ownedQty)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets
		SET shadow_essence = shadow_essence - $1, duel_points = duel_points - $2, updated_at = NOW()
		WHERE account_id = $3 AND shadow_essence >= $1 AND duel_points >= $2`,
		spec.EssenceCost, spec.DPCost, accountID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("need %d duplicate(s), %d Shadow Essence, and %d DP to evolve to %s",
			spec.CopiesToBurn, spec.EssenceCost, spec.DPCost, spec.TierName)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE player_cards SET foil_level = $1, quantity = quantity - $2 WHERE id = $3`,
		spec.NextFoilLevel, spec.CopiesToBurn, pcID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &EvolveResult{
		CardID:       cardID,
		NewFoilLevel: spec.NextFoilLevel,
		FoilTierName: spec.TierName,
		CopiesBurned: spec.CopiesToBurn,
		RemainingQty: ownedQty - spec.CopiesToBurn,
		EssenceSpent: spec.EssenceCost,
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
