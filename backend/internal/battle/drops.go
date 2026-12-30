package battle

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// rollRarityWeightedDuelDrop selects a single card strictly from unlocked editions
// matching the player's zone tier, weighted by rarity so Common/Rare drop far more
// often than Ultra/Secret Rare (preserving true TCG scarcity and market value).
func rollRarityWeightedDuelDrop(ctx context.Context, tx pgx.Tx, zoneTier int) (*DroppedCard, error) {
	if zoneTier <= 0 {
		zoneTier = 1
	}
	var dc DroppedCard
	err := tx.QueryRow(ctx, `
		SELECT c.id, c.name, c.card_type, COALESCE(csm.set_rarity, 'Common'), COALESCE(c.image_url_small, '')
		FROM cards c
		JOIN card_set_membership csm ON csm.card_id = c.id
		JOIN editions e ON e.set_name = csm.set_name
		WHERE e.is_unlocked = TRUE AND e.farm_zone_tier <= $1
		ORDER BY (
			CASE
				WHEN csm.set_rarity ILIKE '%Secret%' OR csm.set_rarity ILIKE '%Ultimate%' THEN RANDOM() * 0.12
				WHEN csm.set_rarity ILIKE '%Ultra%' THEN RANDOM() * 0.28
				WHEN csm.set_rarity ILIKE '%Super%' THEN RANDOM() * 0.55
				WHEN csm.set_rarity ILIKE '%Rare%' THEN RANDOM() * 0.85
				ELSE RANDOM()
			END
		) DESC
		LIMIT 1`, zoneTier,
	).Scan(&dc.ID, &dc.Name, &dc.CardType, &dc.Rarity, &dc.Image)
	if err != nil {
		// Safe fallback still strictly locked to unlocked editions
		err = tx.QueryRow(ctx, `
			SELECT c.id, c.name, c.card_type, COALESCE(csm.set_rarity, 'Common'), COALESCE(c.image_url_small, '')
			FROM cards c
			JOIN card_set_membership csm ON csm.card_id = c.id
			JOIN editions e ON e.set_name = csm.set_name
			WHERE e.is_unlocked = TRUE
			ORDER BY RANDOM()
			LIMIT 1`,
		).Scan(&dc.ID, &dc.Name, &dc.CardType, &dc.Rarity, &dc.Image)
		if err != nil {
			return nil, err
		}
	}
	if dc.ID <= 0 {
		return nil, nil
	}
	return &dc, nil
}

// grantDroppedCard credits a tradeable copy of a dropped card inside the caller's transaction.
func grantDroppedCard(ctx context.Context, tx pgx.Tx, accountID string, cardID int64) error {
	tag, err := tx.Exec(ctx, `
		UPDATE player_cards SET quantity = quantity + 1
		WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE`,
		accountID, cardID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		_, err = tx.Exec(ctx, `
			INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
			VALUES ($1, $2, 1, 0, TRUE)`,
			accountID, cardID)
		return err
	}
	return nil
}
