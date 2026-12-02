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
	CardID        int64  `json:"card_id"`
	NewFoilLevel  int    `json:"new_foil_level"`
	FoilTierName  string `json:"foil_tier_name"`
	EssenceSpent  int64  `json:"essence_spent"`
	DPSpent       int64  `json:"dp_spent"`
}

var foilTierNames = []string{
	"Normal",
	"Rare Foil",
	"Super Foil",
	"Ultra Foil",
	"Secret Foil",
	"Ultimate Prismatic",
}

// EvolveCard spends Shadow Essence + DP to upgrade an owned card's foil_level (0 -> 5).
func (s *Service) EvolveCard(ctx context.Context, accountID string, cardID int64) (*EvolveResult, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var currentFoil int
	err = tx.QueryRow(ctx, `
		SELECT foil_level FROM player_cards
		WHERE account_id = $1 AND card_id = $2 FOR UPDATE`,
		accountID, cardID,
	).Scan(&currentFoil)
	if err != nil {
		return nil, fmt.Errorf("card not owned")
	}
	if currentFoil >= maxFoilLevel {
		return nil, fmt.Errorf("card is already at maximum Ultimate Prismatic evolution")
	}

	nextFoil := currentFoil + 1
	essenceCost := int64(nextFoil * 5)
	dpCost := int64(nextFoil * 250)

	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets
		SET shadow_essence = shadow_essence - $1, duel_points = duel_points - $2, updated_at = NOW()
		WHERE account_id = $3 AND shadow_essence >= $1 AND duel_points >= $2`,
		essenceCost, dpCost, accountID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("need %d Shadow Essence and %d DP to evolve to %s", essenceCost, dpCost, foilTierNames[nextFoil])
	}

	if _, err := tx.Exec(ctx, `
		UPDATE player_cards SET foil_level = $1 WHERE account_id = $2 AND card_id = $3`,
		nextFoil, accountID, cardID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &EvolveResult{
		CardID:       cardID,
		NewFoilLevel: nextFoil,
		FoilTierName: foilTierNames[nextFoil],
		EssenceSpent: essenceCost,
		DPSpent:      dpCost,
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
