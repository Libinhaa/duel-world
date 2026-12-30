package cards

import (
	"context"
	"fmt"
	"strings"
)

const (
	packCostDP    = 200
	packCostSC    = 50
	packCardCount = 5
)

type OpenPackRequest struct {
	Currency    string `json:"currency"`     // "dp" (default) | "sc"
	EditionCode string `json:"edition_code"` // e.g. "LOB", "MRD", "SRL", "PSV", "LON", "IOC"
	Archetype   string `json:"archetype"`    // optional focus
	Count       int    `json:"count"`        // number of packs to open (1-10, default 1)
}

type DisenchantRequest struct {
	CardID   int64 `json:"card_id"`
	Quantity int   `json:"quantity"`
}

type CraftRequest struct {
	CardID int64 `json:"card_id"`
}

// OpenBoosterPack deducts DP or SC and grants 5 real synced YGOProDeck cards per pack (up to 10 packs) from the selected Edition.
func (s *Service) OpenBoosterPack(ctx context.Context, accountID string, req OpenPackRequest) ([]Card, error) {
	req.Currency = strings.ToLower(strings.TrimSpace(req.Currency))
	if req.Currency == "" {
		req.Currency = "dp"
	}
	if req.EditionCode == "" {
		req.EditionCode = "LOB"
	}
	count := req.Count
	if count <= 0 {
		count = 1
	}
	if count > 10 {
		return nil, fmt.Errorf("you can open at most 10 booster packs at once")
	}

	var setName string
	var costDP int64 = packCostDP
	var costSC int = packCostSC
	var unlocked bool
	err := s.db.QueryRow(ctx, `
		SELECT set_name, pack_cost_dp, pack_cost_sc, is_unlocked
		FROM editions WHERE UPPER(code) = UPPER($1)`, req.EditionCode,
	).Scan(&setName, &costDP, &costSC, &unlocked)
	if err != nil {
		return nil, fmt.Errorf("unknown edition %q", req.EditionCode)
	}
	if !unlocked {
		return nil, fmt.Errorf("edition %s (%s) is locked until a future season", req.EditionCode, setName)
	}

	totalCostDP := costDP * int64(count)
	totalCostSC := costSC * count

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	switch req.Currency {
	case "dp":
		tag, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
			WHERE account_id = $2 AND duel_points >= $1`, totalCostDP, accountID)
		if err != nil || tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("insufficient Duel Points (need %d DP for %dx %s)", totalCostDP, count, req.EditionCode)
		}
	case "sc":
		tag, err := tx.Exec(ctx, `
			UPDATE account_wallets SET soul_crystals = soul_crystals - $1, updated_at = NOW()
			WHERE account_id = $2 AND soul_crystals >= $1`, totalCostSC, accountID)
		if err != nil || tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("insufficient Soul Crystals (need %d SC for %dx %s)", totalCostSC, count, req.EditionCode)
		}
	default:
		return nil, fmt.Errorf("currency must be 'dp' or 'sc'")
	}

	q := `SELECT c.id, c.name, COALESCE(c.name_pt,''), COALESCE(c.name_es,''), c.card_type, c.description,
	             COALESCE(c.description_pt,''), COALESCE(c.description_es,''),
	             c.atk, c.def, c.level, c.race, c.attribute, c.archetype,
	             c.ban_status, c.image_url, c.image_url_small, c.image_url_art, c.is_in_pool, c.season_added, c.synced_at,
	             COALESCE(csm.set_rarity, '')
	      FROM cards c
	      JOIN card_set_membership csm ON csm.card_id = c.id
	      WHERE csm.set_name = $1`
	args := []interface{}{setName}
	if req.Archetype != "" {
		q += ` AND c.archetype ILIKE $2`
		args = append(args, "%"+req.Archetype+"%")
	}

	rows, err := tx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	buckets := map[RarityTier][]Card{}
	totalPool := 0
	for rows.Next() {
		var c Card
		var rawRarity string
		if err := rows.Scan(&c.ID, &c.Name, &c.NamePT, &c.NameES, &c.CardType, &c.Description,
			&c.DescPT, &c.DescES, &c.ATK, &c.DEF,
			&c.Level, &c.Race, &c.Attribute, &c.Archetype, &c.BanStatus,
			&c.ImageURL, &c.ImageSmall, &c.ImageArt, &c.IsInPool, &c.SeasonAdded, &c.SyncedAt, &rawRarity); err == nil {
			tier := NormalizeRarityTier(rawRarity)
			applyEconomyToCard(&c, tier)
			buckets[tier] = append(buckets[tier], c)
			totalPool++
		}
	}
	rows.Close()

	if totalPool == 0 {
		return nil, fmt.Errorf("no cards available in database yet (sync may still be starting)")
	}

	// Roll 5 authentic TCG rarity-weighted pack slots per pack (3 Common/Rare, 1 Rare+, 1 Chase Foil)
	pulled := make([]Card, 0, packCardCount*count)
	for p := 0; p < count; p++ {
		slotRarities := RollPackSlotRarities(req.Currency, nil)
		for _, desired := range slotRarities {
			if card, ok := pickFromRarityBuckets(buckets, desired, nil); ok {
				pulled = append(pulled, card)
			}
		}
	}
	if len(pulled) == 0 {
		return nil, fmt.Errorf("no cards available in database yet (sync may still be starting)")
	}

	qtyByCard := make(map[int64]int, len(pulled))
	for _, c := range pulled {
		qtyByCard[c.ID]++
	}
	for cardID, addQty := range qtyByCard {
		tag, err := tx.Exec(ctx, `
			UPDATE player_cards SET quantity = quantity + $3
			WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE`, accountID, cardID, addQty)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
				VALUES ($1, $2, $3, 0, TRUE)`, accountID, cardID, addQty); err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	for _, c := range pulled {
		if c.Rarity == RarityUltraRare || c.Rarity == RaritySecretRare {
			_, _ = s.db.Exec(ctx, `
				INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary, card_id)
				SELECT a.id, a.username, (SELECT guild_id FROM guild_members WHERE account_id = a.id LIMIT 1),
				       $2, $3, $4
				FROM accounts a WHERE a.id = $1::uuid`,
				accountID,
				"rarity_pull",
				fmt.Sprintf("pulled a %s: %s!", c.Rarity, c.Name),
				c.ID)
		}
	}
	return pulled, nil
}

// DisenchantCard permanently destroys owned copies in exchange for rarity-scaled Card Dust.
func (s *Service) DisenchantCard(ctx context.Context, accountID string, cardID int64, qty int) (int64, RarityTier, error) {
	if qty <= 0 {
		qty = 1
	}
	rarity := s.resolveCardRarities(ctx, []int64{cardID})[cardID]
	if rarity == "" {
		rarity = RarityCommon
	}
	perCopyDust := DisenchantDustForRarity(rarity)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, rarity, err
	}
	defer tx.Rollback(ctx)

	var pcID string
	var owned int
	if err := tx.QueryRow(ctx, `
		SELECT id::text, quantity FROM player_cards WHERE account_id = $1 AND card_id = $2
		ORDER BY foil_level ASC, quantity DESC LIMIT 1 FOR UPDATE`,
		accountID, cardID,
	).Scan(&pcID, &owned); err != nil || owned < qty {
		return 0, rarity, fmt.Errorf("insufficient copies owned")
	}

	if owned == qty {
		_, err = tx.Exec(ctx, `DELETE FROM player_cards WHERE id = $1`, pcID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity - $1 WHERE id = $2`, qty, pcID)
	}
	if err != nil {
		return 0, rarity, err
	}

	dustAwarded := int64(qty) * perCopyDust
	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET card_dust = card_dust + $1, updated_at = NOW()
		WHERE account_id = $2`, dustAwarded, accountID); err != nil {
		return 0, rarity, err
	}

	return dustAwarded, rarity, tx.Commit(ctx)
}

// CraftCard spends rarity-scaled Card Dust + Shadow Essence + DP to forge 1 tradeable copy
// of any unlocked, non-Forbidden card, establishing a healthy player-market price floor.
func (s *Service) CraftCard(ctx context.Context, accountID string, cardID int64) (*Card, CraftCost, error) {
	card, err := s.GetCard(ctx, cardID)
	if err != nil {
		return nil, CraftCost{}, fmt.Errorf("card not found")
	}
	var inPool bool
	var banStatus string
	if err := s.db.QueryRow(ctx, `SELECT is_in_pool, ban_status FROM cards WHERE id = $1`, cardID).Scan(&inPool, &banStatus); err != nil || !inPool {
		return nil, CraftCost{}, fmt.Errorf("card is locked to a future expansion and cannot be crafted yet")
	}
	if banStatus == "Forbidden" {
		return nil, CraftCost{}, fmt.Errorf("Forbidden cards cannot be crafted")
	}

	rarity := card.Rarity
	if rarity == "" {
		rarity = RarityCommon
	}
	cost := CraftCostForRarity(rarity)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, cost, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets
		SET card_dust = card_dust - $1,
		    shadow_essence = shadow_essence - $2,
		    duel_points = duel_points - $3,
		    updated_at = NOW()
		WHERE account_id = $4
		  AND card_dust >= $1
		  AND shadow_essence >= $2
		  AND duel_points >= $3`,
		cost.Dust, cost.Essence, cost.DP, accountID)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, cost, fmt.Errorf("insufficient resources to craft %s (%s): need %d Dust, %d Shadow Essence, and %d DP",
			card.Name, cost.Rarity, cost.Dust, cost.Essence, cost.DP)
	}

	utag, err := tx.Exec(ctx, `
		UPDATE player_cards SET quantity = quantity + 1
		WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE`, accountID, cardID)
	if err != nil {
		return nil, cost, err
	}
	if utag.RowsAffected() == 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
			VALUES ($1, $2, 1, 0, TRUE)`, accountID, cardID); err != nil {
			return nil, cost, err
		}
	}

	return card, cost, tx.Commit(ctx)
}

// ClaimStarterDeck grants a balanced one-time 40-card Season 1 Duel Monsters starter deck
// (24 Monsters + 10 Spells + 6 Traps from LOB/MRD/SRL) and saves Slot 1 as active.
func (s *Service) ClaimStarterDeck(ctx context.Context, accountID string) (*Deck, error) {
	var existing int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM player_decks WHERE account_id = $1`, accountID).Scan(&existing); err == nil && existing > 0 {
		return nil, fmt.Errorf("starter deck already claimed (you already have a saved deck)")
	}

	pickByType := func(likePattern string, limit int) []int64 {
		rows, err := s.db.Query(ctx, `
			SELECT DISTINCT c.id
			FROM cards c
			JOIN card_set_membership csm ON csm.card_id = c.id
			JOIN editions e ON e.set_name = csm.set_name
			WHERE e.is_unlocked = TRUE
			  AND c.ban_status != 'Forbidden'
			  AND c.card_type ILIKE $1
			  AND c.card_type NOT ILIKE '%Fusion%'
			  AND c.card_type NOT ILIKE '%Synchro%'
			  AND c.card_type NOT ILIKE '%XYZ%'
			  AND c.card_type NOT ILIKE '%Link%'
			ORDER BY RANDOM() LIMIT $2`, likePattern, limit)
		if err != nil {
			return nil
		}
		defer rows.Close()
		var ids []int64
		for rows.Next() {
			var id int64
			if rows.Scan(&id) == nil {
				ids = append(ids, id)
			}
		}
		return ids
	}

	var cardIDs []int64
	cardIDs = append(cardIDs, pickByType("%Monster%", 24)...)
	cardIDs = append(cardIDs, pickByType("%Spell%", 10)...)
	cardIDs = append(cardIDs, pickByType("%Trap%", 6)...)

	// Fallback fill if any category was short
	if len(cardIDs) < 40 {
		need := 40 - len(cardIDs)
		rows, err := s.db.Query(ctx, `
			SELECT id FROM cards
			WHERE ban_status != 'Forbidden'
			  AND card_type NOT ILIKE '%Fusion%' AND card_type NOT ILIKE '%Synchro%'
			  AND card_type NOT ILIKE '%XYZ%' AND card_type NOT ILIKE '%Link%'
			ORDER BY RANDOM() LIMIT $1`, need)
		if err == nil {
			for rows.Next() {
				var id int64
				if rows.Scan(&id) == nil {
					cardIDs = append(cardIDs, id)
				}
			}
			rows.Close()
		}
	}
	// Deduplicate cardIDs so deck_cards PK (deck_id, card_id, zone) never fails
	seen := make(map[int64]bool, 40)
	uniqueIDs := make([]int64, 0, 40)
	for _, id := range cardIDs {
		if !seen[id] {
			seen[id] = true
			uniqueIDs = append(uniqueIDs, id)
		}
	}
	if len(uniqueIDs) < 40 {
		return nil, fmt.Errorf("not enough unique cards synced yet (%d/40)", len(uniqueIDs))
	}
	cardIDs = uniqueIDs[:40]

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Lock wallet row and re-check deck count inside transaction to prevent concurrent double-claims
	var lockDummy int64
	_ = tx.QueryRow(ctx, `SELECT duel_points FROM account_wallets WHERE account_id = $1 FOR UPDATE`, accountID).Scan(&lockDummy)
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM player_decks WHERE account_id = $1`, accountID).Scan(&existing); err == nil && existing > 0 {
		return nil, fmt.Errorf("starter deck already claimed (you already have a saved deck)")
	}

	var deckCards []DeckCard
	for i, cid := range cardIDs {
		tag, err := tx.Exec(ctx, `
			UPDATE player_cards SET quantity = quantity + 1
			WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE`, accountID, cid)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
				VALUES ($1, $2, 1, 0, TRUE)`, accountID, cid); err != nil {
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
