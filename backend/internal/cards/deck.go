package cards

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type SaveDeckRequest struct {
	Name     string     `json:"name"`
	Slot     int        `json:"slot"`
	Strategy string     `json:"strategy"`
	IsActive bool       `json:"is_active"`
	Cards    []DeckCard `json:"cards"`
}

var validStrategies = map[string]bool{
	"Balanced":   true,
	"Aggressive": true,
	"Control":    true,
	"Exodia":     true,
}

func (s *Service) ListDecks(ctx context.Context, accountID string) ([]Deck, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, account_id, name, slot, strategy, is_active, updated_at
		FROM player_decks WHERE account_id = $1 ORDER BY slot`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var decks []Deck
	for rows.Next() {
		var d Deck
		if err := rows.Scan(&d.ID, &d.AccountID, &d.Name, &d.Slot, &d.Strategy, &d.IsActive, &d.UpdatedAt); err != nil {
			return nil, err
		}
		decks = append(decks, d)
	}

	activeSeason := s.GetActiveSeason(ctx)
	for i := range decks {
		dcRows, err := s.db.Query(ctx, `
			SELECT dc.card_id, dc.zone, dc.quantity, dc.position,
			       c.name, COALESCE(c.name_pt,''), COALESCE(c.name_es,''), c.card_type,
			       COALESCE(c.description,''), COALESCE(c.description_pt,''), COALESCE(c.description_es,''),
			       c.atk, c.def, c.level, COALESCE(c.race,''), c.attribute, c.archetype,
			       COALESCE(c.ban_status,'unlimited'), c.image_url, c.image_url_small
			FROM deck_cards dc
			JOIN cards c ON c.id = dc.card_id
			WHERE dc.deck_id = $1
			ORDER BY dc.zone, dc.position`, decks[i].ID)
		if err != nil {
			return nil, err
		}
		for dcRows.Next() {
			var dc DeckCard
			dc.Card = &Card{}
			if err := dcRows.Scan(
				&dc.CardID, &dc.Zone, &dc.Quantity, &dc.Position,
				&dc.Card.Name, &dc.Card.NamePT, &dc.Card.NameES, &dc.Card.CardType,
				&dc.Card.Description, &dc.Card.DescPT, &dc.Card.DescES,
				&dc.Card.ATK, &dc.Card.DEF, &dc.Card.Level, &dc.Card.Race,
				&dc.Card.Attribute, &dc.Card.Archetype, &dc.Card.BanStatus, &dc.Card.ImageURL, &dc.Card.ImageSmall,
			); err != nil {
				dcRows.Close()
				return nil, err
			}
			dc.Card.ID = dc.CardID
			dc.Card.BanStatus = EffectiveBanStatus(activeSeason, dc.Card.Name, dc.Card.BanStatus)
			decks[i].Cards = append(decks[i].Cards, dc)
		}
		dcRows.Close()
	}

	return decks, nil
}

func (s *Service) SaveDeck(ctx context.Context, accountID string, deckID string, req SaveDeckRequest) (*Deck, error) {
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 64 {
		return nil, fmt.Errorf("deck name must be 1-64 characters")
	}
	if req.Slot < 1 || req.Slot > 6 {
		return nil, fmt.Errorf("deck slot must be between 1 and 6")
	}
	if req.Strategy == "" {
		req.Strategy = "Balanced"
	}
	if !validStrategies[req.Strategy] {
		return nil, fmt.Errorf("invalid strategy %q", req.Strategy)
	}

	// Validate deck sizes, merge duplicate (card_id, zone) entries & enforce per-card copy limits
	var mainCount, extraCount, sideCount int
	totalByCard := make(map[int64]int)
	type czKey struct {
		cardID int64
		zone   string
	}
	mergedMap := make(map[czKey]int)
	var mergedOrder []czKey
	for _, dc := range req.Cards {
		if dc.Quantity <= 0 || dc.Quantity > 3 {
			return nil, fmt.Errorf("card %d quantity must be 1-3", dc.CardID)
		}
		totalByCard[dc.CardID] += dc.Quantity
		if totalByCard[dc.CardID] > 3 {
			return nil, fmt.Errorf("max 3 copies allowed for card %d across deck", dc.CardID)
		}
		switch dc.Zone {
		case "main":
			mainCount += dc.Quantity
		case "extra":
			extraCount += dc.Quantity
		case "side":
			sideCount += dc.Quantity
		default:
			return nil, fmt.Errorf("invalid deck zone %q", dc.Zone)
		}
		k := czKey{cardID: dc.CardID, zone: dc.Zone}
		if _, ok := mergedMap[k]; !ok {
			mergedOrder = append(mergedOrder, k)
		}
		mergedMap[k] += dc.Quantity
	}
	if mainCount < 40 || mainCount > 60 {
		return nil, fmt.Errorf("main deck must contain 40-60 cards (got %d)", mainCount)
	}
	if extraCount > 15 {
		return nil, fmt.Errorf("extra deck max is 15 cards (got %d)", extraCount)
	}
	if sideCount > 15 {
		return nil, fmt.Errorf("side deck max is 15 cards (got %d)", sideCount)
	}

	// Verify ownership, Extra Deck segregation, and Season-based ban list status for every card
	activeSeason := s.GetActiveSeason(ctx)
	cardTypes := make(map[int64]string, len(totalByCard))
	for cardID, needed := range totalByCard {
		var owned int
		var cardName, banStatus, cardType string
		err := s.db.QueryRow(ctx, `
			SELECT COALESCE(SUM(pc.quantity), 0), c.name, c.ban_status, c.card_type
			FROM cards c
			LEFT JOIN player_cards pc ON pc.card_id = c.id AND pc.account_id = $1
			WHERE c.id = $2
			GROUP BY c.name, c.ban_status, c.card_type`, accountID, cardID,
		).Scan(&owned, &cardName, &banStatus, &cardType)
		if err != nil {
			return nil, fmt.Errorf("card %d not found", cardID)
		}
		cardTypes[cardID] = cardType
		if owned < needed {
			return nil, fmt.Errorf("insufficient copies of %s (own %d, need %d)", cardName, owned, needed)
		}
		effStatus := EffectiveBanStatus(activeSeason, cardName, banStatus)
		switch effStatus {
		case "Forbidden":
			return nil, fmt.Errorf("%s is Forbidden in Season %d", cardName, activeSeason)
		case "Limited":
			if needed > 1 {
				return nil, fmt.Errorf("%s is Limited to 1 copy in Season %d", cardName, activeSeason)
			}
		case "Semi-Limited":
			if needed > 2 {
				return nil, fmt.Errorf("%s is Semi-Limited to 2 copies in Season %d", cardName, activeSeason)
			}
		}
	}
	for _, k := range mergedOrder {
		ct := cardTypes[k.cardID]
		isExtraType := strings.Contains(ct, "Fusion") || strings.Contains(ct, "Synchro") || strings.Contains(ct, "XYZ") || strings.Contains(ct, "Link")
		if isExtraType && k.zone == "main" {
			return nil, fmt.Errorf("Extra Deck monster (%s) cannot be placed in Main Deck", ct)
		}
		if !isExtraType && k.zone == "extra" {
			return nil, fmt.Errorf("Main Deck card (%s) cannot be placed in Extra Deck", ct)
		}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if req.IsActive {
		if _, err := tx.Exec(ctx, `UPDATE player_decks SET is_active = FALSE WHERE account_id = $1`, accountID); err != nil {
			return nil, err
		}
	}

	if deckID == "" {
		deckID = uuid.New().String()
		_, err = tx.Exec(ctx, `
			INSERT INTO player_decks (id, account_id, name, slot, strategy, is_active)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (account_id, slot) DO UPDATE SET
				name = $3, strategy = $5, is_active = $6, updated_at = NOW()`,
			deckID, accountID, req.Name, req.Slot, req.Strategy, req.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("save deck: %w", err)
		}
		if err := tx.QueryRow(ctx, `SELECT id FROM player_decks WHERE account_id = $1 AND slot = $2`, accountID, req.Slot).Scan(&deckID); err != nil {
			return nil, err
		}
	} else {
		tag, uErr := tx.Exec(ctx, `
			UPDATE player_decks SET name = $1, slot = $2, strategy = $3, is_active = $4, updated_at = NOW()
			WHERE id = $5 AND account_id = $6`,
			req.Name, req.Slot, req.Strategy, req.IsActive, deckID, accountID,
		)
		if uErr != nil {
			return nil, fmt.Errorf("update deck: %w", uErr)
		}
		if tag.RowsAffected() != 1 {
			return nil, fmt.Errorf("deck not found or unauthorized")
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM deck_cards WHERE deck_id = $1`, deckID); err != nil {
		return nil, err
	}

	for i, k := range mergedOrder {
		if _, err := tx.Exec(ctx, `
			INSERT INTO deck_cards (deck_id, card_id, zone, quantity, position)
			VALUES ($1, $2, $3, $4, $5)`,
			deckID, k.cardID, k.zone, mergedMap[k], i+1,
		); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &Deck{
		ID:        deckID,
		AccountID: accountID,
		Name:      req.Name,
		Slot:      req.Slot,
		Strategy:  req.Strategy,
		IsActive:  req.IsActive,
		Cards:     req.Cards,
	}, nil
}

// DeleteDeck removes a saved deck (and its cards) owned by the account.
func (s *Service) DeleteDeck(ctx context.Context, accountID, deckID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var owner string
	var wasActive bool
	if err := tx.QueryRow(ctx, `SELECT account_id::text, is_active FROM player_decks WHERE id = $1 FOR UPDATE`, deckID).Scan(&owner, &wasActive); err != nil || owner != accountID {
		return fmt.Errorf("deck not found or unauthorized")
	}
	if _, err := tx.Exec(ctx, `DELETE FROM deck_cards WHERE deck_id = $1`, deckID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM player_decks WHERE id = $1 AND account_id = $2`, deckID, accountID); err != nil {
		return err
	}
	if wasActive {
		// Auto-promote another remaining deck so the account is not left without an active deck
		var nextDeckID string
		if err := tx.QueryRow(ctx, `
			SELECT id::text FROM player_decks
			WHERE account_id = $1
			ORDER BY slot_index ASC, updated_at DESC LIMIT 1`, accountID).Scan(&nextDeckID); err == nil && nextDeckID != "" {
			if _, err := tx.Exec(ctx, `UPDATE player_decks SET is_active = TRUE, updated_at = NOW() WHERE id = $1`, nextDeckID); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

// ActivateDeck marks one saved deck as the active duel deck.
func (s *Service) ActivateDeck(ctx context.Context, accountID, deckID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var owner string
	if err := tx.QueryRow(ctx, `SELECT account_id::text FROM player_decks WHERE id = $1 FOR UPDATE`, deckID).Scan(&owner); err != nil || owner != accountID {
		return fmt.Errorf("deck not found or unauthorized")
	}
	var mainCount int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(SUM(quantity), 0) FROM deck_cards WHERE deck_id = $1 AND zone = 'main'`, deckID).Scan(&mainCount); err != nil {
		return err
	}
	if mainCount < 40 || mainCount > 60 {
		return fmt.Errorf("cannot activate deck: Main Deck must have 40-60 cards (has %d)", mainCount)
	}
	if _, err := tx.Exec(ctx, `UPDATE player_decks SET is_active = FALSE WHERE account_id = $1`, accountID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE player_decks SET is_active = TRUE, updated_at = NOW() WHERE id = $1`, deckID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
