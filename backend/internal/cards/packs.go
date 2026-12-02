package cards

import (
	"context"
	"fmt"
)

const (
	packCostDP      = 200
	packCostSC      = 50
	packCardCount   = 5
	disenchantDust  = 25
	craftCostDust   = 100
)

type OpenPackRequest struct {
	Currency  string `json:"currency"`  // "dp" (default) | "sc"
	Archetype string `json:"archetype"` // optional focus
}

type DisenchantRequest struct {
	CardID   int64 `json:"card_id"`
	Quantity int   `json:"quantity"`
}

type CraftRequest struct {
	CardID int64 `json:"card_id"`
}

// OpenBoosterPack deducts DP or SC and grants 5 real synced YGOProDeck cards.
func (s *Service) OpenBoosterPack(ctx context.Context, accountID string, req OpenPackRequest) ([]Card, error) {
	if req.Currency == "" {
		req.Currency = "dp"
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	switch req.Currency {
	case "dp":
		tag, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
			WHERE account_id = $2 AND duel_points >= $1`, packCostDP, accountID)
		if err != nil || tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("insufficient Duel Points (need %d DP)", packCostDP)
		}
	case "sc":
		tag, err := tx.Exec(ctx, `
			UPDATE account_wallets SET soul_crystals = soul_crystals - $1, updated_at = NOW()
			WHERE account_id = $2 AND soul_crystals >= $1`, packCostSC, accountID)
		if err != nil || tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("insufficient Soul Crystals (need %d SC)", packCostSC)
		}
	default:
		return nil, fmt.Errorf("currency must be 'dp' or 'sc'")
	}

	q := `SELECT id, name, card_type, description, atk, def, level, race, attribute, archetype,
	             ban_status, image_url, image_url_small, image_url_art, is_in_pool, season_added, synced_at
	      FROM cards`
	var args []interface{}
	if req.Archetype != "" {
		q += ` WHERE archetype ILIKE $1`
		args = append(args, "%"+req.Archetype+"%")
		q += fmt.Sprintf(` ORDER BY RANDOM() LIMIT %d`, packCardCount)
	} else {
		q += fmt.Sprintf(` ORDER BY RANDOM() LIMIT %d`, packCardCount)
	}

	rows, err := tx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	var pulled []Card
	for rows.Next() {
		var c Card
		if err := rows.Scan(&c.ID, &c.Name, &c.CardType, &c.Description, &c.ATK, &c.DEF,
			&c.Level, &c.Race, &c.Attribute, &c.Archetype, &c.BanStatus,
			&c.ImageURL, &c.ImageSmall, &c.ImageArt, &c.IsInPool, &c.SeasonAdded, &c.SyncedAt); err == nil {
			pulled = append(pulled, c)
		}
	}
	rows.Close()

	if len(pulled) == 0 {
		return nil, fmt.Errorf("no cards available in database yet (sync may still be starting)")
	}

	for _, c := range pulled {
		tag, err := tx.Exec(ctx, `
			UPDATE player_cards SET quantity = quantity + 1
			WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE`, accountID, c.ID)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable)
				VALUES ($1, $2, 1, TRUE)`, accountID, c.ID); err != nil {
				return nil, err
			}
		}
	}

	return pulled, tx.Commit(ctx)
}

// DisenchantCard converts owned copies into Card Dust.
func (s *Service) DisenchantCard(ctx context.Context, accountID string, cardID int64, qty int) (int64, error) {
	if qty <= 0 {
		qty = 1
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var owned int
	if err := tx.QueryRow(ctx, `
		SELECT quantity FROM player_cards WHERE account_id = $1 AND card_id = $2 FOR UPDATE`,
		accountID, cardID,
	).Scan(&owned); err != nil || owned < qty {
		return 0, fmt.Errorf("insufficient copies owned")
	}

	if owned == qty {
		_, err = tx.Exec(ctx, `DELETE FROM player_cards WHERE account_id = $1 AND card_id = $2`, accountID, cardID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity - $1 WHERE account_id = $2 AND card_id = $3`, qty, accountID, cardID)
	}
	if err != nil {
		return 0, err
	}

	dustAwarded := int64(qty * disenchantDust)
	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET card_dust = card_dust + $1, updated_at = NOW()
		WHERE account_id = $2`, dustAwarded, accountID); err != nil {
		return 0, err
	}

	return dustAwarded, tx.Commit(ctx)
}

// CraftCard spends 100 Card Dust to craft any card from the database.
func (s *Service) CraftCard(ctx context.Context, accountID string, cardID int64) (*Card, error) {
	card, err := s.GetCard(ctx, cardID)
	if err != nil {
		return nil, fmt.Errorf("card not found")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets SET card_dust = card_dust - $1, updated_at = NOW()
		WHERE account_id = $2 AND card_dust >= $1`, craftCostDust, accountID)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("insufficient Card Dust (need %d Dust)", craftCostDust)
	}

	utag, err := tx.Exec(ctx, `
		UPDATE player_cards SET quantity = quantity + 1
		WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE`, accountID, cardID)
	if err != nil {
		return nil, err
	}
	if utag.RowsAffected() == 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable)
			VALUES ($1, $2, 1, TRUE)`, accountID, cardID); err != nil {
			return nil, err
		}
	}

	return card, tx.Commit(ctx)
}

// ClaimStarterDeck grants a one-time 40-card starter deck of real synced cards and saves Slot 1 as active.
func (s *Service) ClaimStarterDeck(ctx context.Context, accountID string) (*Deck, error) {
	var existing int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM player_decks WHERE account_id = $1`, accountID).Scan(&existing); err == nil && existing > 0 {
		return nil, fmt.Errorf("starter deck already claimed (you already have a saved deck)")
	}

	// Pull 40 real non-Extra-Deck cards (monsters/spells/traps)
	rows, err := s.db.Query(ctx, `
		SELECT id FROM cards
		WHERE ban_status != 'Forbidden'
		  AND card_type NOT ILIKE '%Fusion%'
		  AND card_type NOT ILIKE '%Synchro%'
		  AND card_type NOT ILIKE '%XYZ%'
		  AND card_type NOT ILIKE '%Link%'
		ORDER BY RANDOM() LIMIT 40`)
	if err != nil {
		return nil, err
	}
	var cardIDs []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			cardIDs = append(cardIDs, id)
		}
	}
	rows.Close()
	if len(cardIDs) < 40 {
		return nil, fmt.Errorf("not enough cards synced yet (%d/40)", len(cardIDs))
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var deckCards []DeckCard
	for i, cid := range cardIDs {
		tag, err := tx.Exec(ctx, `
			UPDATE player_cards SET quantity = quantity + 1
			WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE`, accountID, cid)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable)
				VALUES ($1, $2, 1, TRUE)`, accountID, cid); err != nil {
				return nil, err
			}
		}
		deckCards = append(deckCards, DeckCard{CardID: cid, Zone: "main", Quantity: 1, Position: i + 1})
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return s.SaveDeck(ctx, accountID, "", SaveDeckRequest{
		Name:     "Starter Duelist Deck",
		Slot:     1,
		Strategy: "Balanced",
		IsActive: true,
		Cards:    deckCards,
	})
}
