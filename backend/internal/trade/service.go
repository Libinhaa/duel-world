package trade

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	minTradeLevel       = 25
	newAccountLockHours = 72
	retradeCooldownHrs  = 24
	tradeTaxDPPerCard   = 50   // base DP tax per traded card
	currencyTradeTaxPct = 0.05 // 5% deflationary tax fee on every traded currency
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// CalculateTradeTax computes the base DP tax for a trade with totalCards cards.
func CalculateTradeTax(totalCards int) int64 {
	if totalCards <= 0 {
		return 0
	}
	return int64(totalCards * tradeTaxDPPerCard)
}

// CalculateCurrencyTradeTax computes the 5% deflationary tax (min 1 when amount > 0)
// and the net amount delivered to the recipient.
func CalculateCurrencyTradeTax(amount int64) (tax int64, net int64) {
	if amount <= 0 {
		return 0, 0
	}
	tax = int64(math.Ceil(float64(amount) * currencyTradeTaxPct))
	if tax < 1 {
		tax = 1
	}
	if tax >= amount {
		tax = amount - 1
	}
	return tax, amount - tax
}

// ValidateInitiateTradeRequest validates a multi-currency + card trade proposal and returns total card quantity.
func ValidateInitiateTradeRequest(initiatorID string, req InitiateTradeRequest) (int, error) {
	if req.ReceiverID == "" || req.ReceiverID == initiatorID {
		return 0, fmt.Errorf("invalid receiver")
	}
	if req.OfferedDP < 0 || req.OfferedSC < 0 || req.OfferedDust < 0 || req.OfferedEssence < 0 ||
		req.RequestedDP < 0 || req.RequestedSC < 0 || req.RequestedDust < 0 || req.RequestedEssence < 0 {
		return 0, fmt.Errorf("currency amounts cannot be negative")
	}
	hasCurrency := req.OfferedDP > 0 || req.OfferedSC > 0 || req.OfferedDust > 0 || req.OfferedEssence > 0 ||
		req.RequestedDP > 0 || req.RequestedSC > 0 || req.RequestedDust > 0 || req.RequestedEssence > 0
	if len(req.OfferedCards) == 0 && len(req.RequestedCards) == 0 && !hasCurrency {
		return 0, fmt.Errorf("trade must include at least one card or currency")
	}
	var totalQty int
	seenOffered := make(map[int64]bool, len(req.OfferedCards))
	for _, c := range req.OfferedCards {
		if c.CardID <= 0 || c.Quantity <= 0 {
			return 0, fmt.Errorf("invalid card or quantity")
		}
		if seenOffered[c.CardID] {
			return 0, fmt.Errorf("duplicate card %d in offered cards", c.CardID)
		}
		seenOffered[c.CardID] = true
		totalQty += c.Quantity
	}
	seenRequested := make(map[int64]bool, len(req.RequestedCards))
	for _, c := range req.RequestedCards {
		if c.CardID <= 0 || c.Quantity <= 0 {
			return 0, fmt.Errorf("invalid card or quantity")
		}
		if seenRequested[c.CardID] {
			return 0, fmt.Errorf("duplicate card %d in requested cards", c.CardID)
		}
		seenRequested[c.CardID] = true
		totalQty += c.Quantity
	}
	return totalQty, nil
}

func (s *Service) ListTrades(ctx context.Context, accountID string) ([]Trade, error) {
	rows, err := s.db.Query(ctx, `
		SELECT t.id, t.initiator_id, COALESCE(ai.username, ''), t.receiver_id, COALESCE(ar.username, ''),
		       t.status::text, t.initiator_confirmed, t.receiver_confirmed,
		       t.offered_dp, t.offered_sc, t.offered_dust, t.offered_essence,
		       t.requested_dp, t.requested_sc, t.requested_dust, t.requested_essence,
		       t.tax_dp, t.tax_sc, t.tax_dust, t.tax_essence,
		       t.expires_at, t.completed_at, t.created_at
		FROM trades t
		LEFT JOIN accounts ai ON ai.id = t.initiator_id
		LEFT JOIN accounts ar ON ar.id = t.receiver_id
		WHERE t.initiator_id = $1 OR t.receiver_id = $1
		ORDER BY t.created_at DESC LIMIT 50`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trades []Trade
	var tradeIDs []string
	idxByID := make(map[string]int)
	for rows.Next() {
		var t Trade
		if err := rows.Scan(
			&t.ID, &t.InitiatorID, &t.InitiatorName, &t.ReceiverID, &t.ReceiverName,
			&t.Status, &t.InitiatorConfirmed, &t.ReceiverConfirmed,
			&t.OfferedDP, &t.OfferedSC, &t.OfferedDust, &t.OfferedEssence,
			&t.RequestedDP, &t.RequestedSC, &t.RequestedDust, &t.RequestedEssence,
			&t.TaxDP, &t.TaxSC, &t.TaxDust, &t.TaxEssence,
			&t.ExpiresAt, &t.CompletedAt, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		idxByID[t.ID] = len(trades)
		tradeIDs = append(tradeIDs, t.ID)
		trades = append(trades, t)
	}
	rows.Close()

	if len(tradeIDs) > 0 {
		itemRows, err := s.db.Query(ctx, `
			SELECT ti.trade_id::text, ti.id::text, ti.owner_id::text, ti.card_id, COALESCE(c.name, ''), COALESCE(c.image_url_small, ''), ti.quantity
			FROM trade_items ti
			LEFT JOIN cards c ON c.id = ti.card_id
			WHERE ti.trade_id = ANY($1::uuid[])`, tradeIDs)
		if err == nil {
			defer itemRows.Close()
			for itemRows.Next() {
				var tid string
				var it TradeItem
				if err := itemRows.Scan(&tid, &it.ID, &it.OwnerID, &it.CardID, &it.CardName, &it.CardImage, &it.Quantity); err == nil {
					if idx, ok := idxByID[tid]; ok {
						trades[idx].Items = append(trades[idx].Items, it)
					}
				}
			}
		}
	}
	return trades, nil
}

func (s *Service) InitiateTrade(ctx context.Context, initiatorID string, req InitiateTradeRequest) (*Trade, error) {
	totalQty, err := ValidateInitiateTradeRequest(initiatorID, req)
	if err != nil {
		return nil, err
	}

	// Verify both accounts meet level (25+) and 72h account age requirements
	if err := s.checkTradeEligibility(ctx, initiatorID); err != nil {
		return nil, fmt.Errorf("initiator: %w", err)
	}
	if err := s.checkTradeEligibility(ctx, req.ReceiverID); err != nil {
		return nil, fmt.Errorf("receiver: %w", err)
	}

	cardTaxDP := CalculateTradeTax(totalQty)
	offDPTax, _ := CalculateCurrencyTradeTax(req.OfferedDP)
	reqDPTax, _ := CalculateCurrencyTradeTax(req.RequestedDP)
	offSCTax, _ := CalculateCurrencyTradeTax(req.OfferedSC)
	reqSCTax, _ := CalculateCurrencyTradeTax(req.RequestedSC)
	offDustTax, _ := CalculateCurrencyTradeTax(req.OfferedDust)
	reqDustTax, _ := CalculateCurrencyTradeTax(req.RequestedDust)
	offEssTax, _ := CalculateCurrencyTradeTax(req.OfferedEssence)
	reqEssTax, _ := CalculateCurrencyTradeTax(req.RequestedEssence)

	totalTaxDP := cardTaxDP + offDPTax + reqDPTax
	totalTaxSC := offSCTax + reqSCTax
	totalTaxDust := offDustTax + reqDustTax
	totalTaxEss := offEssTax + reqEssTax

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Verify ownership & trade-lock on offered/requested cards
	for _, c := range req.OfferedCards {
		if err := verifyOwnedAndTradeable(ctx, tx, initiatorID, c.CardID, c.Quantity); err != nil {
			return nil, err
		}
	}
	for _, c := range req.RequestedCards {
		if err := verifyOwnedAndTradeable(ctx, tx, req.ReceiverID, c.CardID, c.Quantity); err != nil {
			return nil, err
		}
	}

	// Verify initiator currently holds offered currencies + base card DP tax
	if err := verifyWalletBalances(ctx, tx, initiatorID, req.OfferedDP+cardTaxDP, req.OfferedSC, req.OfferedDust, req.OfferedEssence); err != nil {
		return nil, fmt.Errorf("initiator: %w", err)
	}

	tradeID := uuid.New().String()
	var t Trade
	err = tx.QueryRow(ctx, `
		INSERT INTO trades (
			id, initiator_id, receiver_id,
			offered_dp, offered_sc, offered_dust, offered_essence,
			requested_dp, requested_sc, requested_dust, requested_essence,
			tax_dp, tax_sc, tax_dust, tax_essence
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, initiator_id, receiver_id, status::text, initiator_confirmed, receiver_confirmed,
		          offered_dp, offered_sc, offered_dust, offered_essence,
		          requested_dp, requested_sc, requested_dust, requested_essence,
		          tax_dp, tax_sc, tax_dust, tax_essence, expires_at, created_at`,
		tradeID, initiatorID, req.ReceiverID,
		req.OfferedDP, req.OfferedSC, req.OfferedDust, req.OfferedEssence,
		req.RequestedDP, req.RequestedSC, req.RequestedDust, req.RequestedEssence,
		totalTaxDP, totalTaxSC, totalTaxDust, totalTaxEss,
	).Scan(
		&t.ID, &t.InitiatorID, &t.ReceiverID, &t.Status, &t.InitiatorConfirmed, &t.ReceiverConfirmed,
		&t.OfferedDP, &t.OfferedSC, &t.OfferedDust, &t.OfferedEssence,
		&t.RequestedDP, &t.RequestedSC, &t.RequestedDust, &t.RequestedEssence,
		&t.TaxDP, &t.TaxSC, &t.TaxDust, &t.TaxEssence, &t.ExpiresAt, &t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	for _, c := range req.OfferedCards {
		if _, err := tx.Exec(ctx, `INSERT INTO trade_items (trade_id, owner_id, card_id, quantity) VALUES ($1, $2, $3, $4)`,
			tradeID, initiatorID, c.CardID, c.Quantity); err != nil {
			return nil, err
		}
		t.Items = append(t.Items, TradeItem{OwnerID: initiatorID, CardID: c.CardID, Quantity: c.Quantity})
	}
	for _, c := range req.RequestedCards {
		if _, err := tx.Exec(ctx, `INSERT INTO trade_items (trade_id, owner_id, card_id, quantity) VALUES ($1, $2, $3, $4)`,
			tradeID, req.ReceiverID, c.CardID, c.Quantity); err != nil {
			return nil, err
		}
		t.Items = append(t.Items, TradeItem{OwnerID: req.ReceiverID, CardID: c.CardID, Quantity: c.Quantity})
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Service) ConfirmTrade(ctx context.Context, accountID, tradeID string) (*Trade, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var t Trade
	err = tx.QueryRow(ctx, `
		SELECT id, initiator_id, receiver_id, status::text, initiator_confirmed, receiver_confirmed,
		       offered_dp, offered_sc, offered_dust, offered_essence,
		       requested_dp, requested_sc, requested_dust, requested_essence,
		       tax_dp, tax_sc, tax_dust, tax_essence, expires_at
		FROM trades WHERE id = $1 FOR UPDATE`, tradeID,
	).Scan(
		&t.ID, &t.InitiatorID, &t.ReceiverID, &t.Status, &t.InitiatorConfirmed, &t.ReceiverConfirmed,
		&t.OfferedDP, &t.OfferedSC, &t.OfferedDust, &t.OfferedEssence,
		&t.RequestedDP, &t.RequestedSC, &t.RequestedDust, &t.RequestedEssence,
		&t.TaxDP, &t.TaxSC, &t.TaxDust, &t.TaxEssence, &t.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("trade not found")
	}
	if t.Status != "pending" && t.Status != "confirmed_a" && t.Status != "confirmed_b" {
		return nil, fmt.Errorf("trade cannot be confirmed in status %s", t.Status)
	}
	if time.Now().After(t.ExpiresAt) {
		return nil, fmt.Errorf("trade expired")
	}

	switch accountID {
	case t.InitiatorID:
		t.InitiatorConfirmed = true
	case t.ReceiverID:
		t.ReceiverConfirmed = true
	default:
		return nil, fmt.Errorf("unauthorized")
	}

	// If only one side confirmed so far, persist partial confirmation
	if !(t.InitiatorConfirmed && t.ReceiverConfirmed) {
		newStatus := "confirmed_a"
		if t.ReceiverConfirmed {
			newStatus = "confirmed_b"
		}
		if _, err := tx.Exec(ctx, `
			UPDATE trades SET initiator_confirmed = $1, receiver_confirmed = $2, status = $3::trade_status
			WHERE id = $4`,
			t.InitiatorConfirmed, t.ReceiverConfirmed, newStatus, t.ID,
		); err != nil {
			return nil, err
		}
		t.Status = newStatus
		return &t, tx.Commit(ctx)
	}

	// Both confirmed: swap items & currencies atomically, burning 5% currency tax + 50 DP/card tax!
	itemRows, err := tx.Query(ctx, `SELECT owner_id, card_id, quantity FROM trade_items WHERE trade_id = $1`, t.ID)
	if err != nil {
		return nil, err
	}
	var items []TradeItem
	totalCards := 0
	for itemRows.Next() {
		var it TradeItem
		if err := itemRows.Scan(&it.OwnerID, &it.CardID, &it.Quantity); err != nil {
			itemRows.Close()
			return nil, err
		}
		totalCards += it.Quantity
		items = append(items, it)
	}
	itemRows.Close()

	cardTaxDP := CalculateTradeTax(totalCards)
	_, offDPNet := CalculateCurrencyTradeTax(t.OfferedDP)
	_, offSCNet := CalculateCurrencyTradeTax(t.OfferedSC)
	_, offDustNet := CalculateCurrencyTradeTax(t.OfferedDust)
	_, offEssNet := CalculateCurrencyTradeTax(t.OfferedEssence)

	_, reqDPNet := CalculateCurrencyTradeTax(t.RequestedDP)
	_, reqSCNet := CalculateCurrencyTradeTax(t.RequestedSC)
	_, reqDustNet := CalculateCurrencyTradeTax(t.RequestedDust)
	_, reqEssNet := CalculateCurrencyTradeTax(t.RequestedEssence)

	// Debit initiator (offered currencies + base card DP tax)
	if err := debitWallet(ctx, tx, t.InitiatorID, t.OfferedDP+cardTaxDP, t.OfferedSC, t.OfferedDust, t.OfferedEssence); err != nil {
		return nil, fmt.Errorf("initiator %w", err)
	}
	// Debit receiver (requested currencies)
	if err := debitWallet(ctx, tx, t.ReceiverID, t.RequestedDP, t.RequestedSC, t.RequestedDust, t.RequestedEssence); err != nil {
		return nil, fmt.Errorf("receiver %w", err)
	}
	// Credit net currencies after 5% trade tax burn
	if err := creditWallet(ctx, tx, t.ReceiverID, offDPNet, offSCNet, offDustNet, offEssNet); err != nil {
		return nil, err
	}
	if err := creditWallet(ctx, tx, t.InitiatorID, reqDPNet, reqSCNet, reqDustNet, reqEssNet); err != nil {
		return nil, err
	}

	lockUntil := time.Now().Add(retradeCooldownHrs * time.Hour)
	var given, received []TradeItem
	for _, it := range items {
		recipient := t.ReceiverID
		if it.OwnerID == t.ReceiverID {
			recipient = t.InitiatorID
			received = append(received, it)
		} else {
			given = append(given, it)
		}

		if err := debitPlayerCard(ctx, tx, it.OwnerID, it.CardID, it.Quantity); err != nil {
			return nil, err
		}
		if err := creditLockedPlayerCard(ctx, tx, recipient, it.CardID, it.Quantity, lockUntil); err != nil {
			return nil, err
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE trades SET initiator_confirmed = TRUE, receiver_confirmed = TRUE, status = 'completed', completed_at = NOW()
		WHERE id = $1`, t.ID); err != nil {
		return nil, err
	}

	givenJSON, _ := json.Marshal(given)
	recvJSON, _ := json.Marshal(received)
	if _, err := tx.Exec(ctx, `
		INSERT INTO trade_log (trade_id, initiator_id, receiver_id, items_given, items_received, tax_paid)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		t.ID, t.InitiatorID, t.ReceiverID, givenJSON, recvJSON, t.TaxDP,
	); err != nil {
		return nil, err
	}

	t.Status = "completed"
	now := time.Now()
	t.CompletedAt = &now
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	_, _ = s.db.Exec(ctx, `
		INSERT INTO social_activity_feed (account_id, username, guild_id, event_type, summary)
		SELECT a.id, a.username, (SELECT guild_id FROM guild_members WHERE account_id = a.id LIMIT 1),
		       'trade_completed', 'completed a direct escrow trade!'
		FROM accounts a WHERE a.id = $1::uuid`, t.InitiatorID)
	return &t, nil
}

func (s *Service) CancelTrade(ctx context.Context, accountID, tradeID string) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE trades SET status = 'cancelled', cancelled_at = NOW(), cancel_reason = 'cancelled by participant'
		WHERE id = $1 AND (initiator_id = $2 OR receiver_id = $2) AND status IN ('pending', 'confirmed_a', 'confirmed_b')`,
		tradeID, accountID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("trade not found or cannot be cancelled")
	}
	return nil
}

func verifyWalletBalances(ctx context.Context, tx pgx.Tx, accountID string, needDP, needSC, needDust, needEss int64) error {
	if needDP == 0 && needSC == 0 && needDust == 0 && needEss == 0 {
		return nil
	}
	var dp, sc, dust, ess int64
	if err := tx.QueryRow(ctx, `
		SELECT duel_points, soul_crystals, card_dust, shadow_essence
		FROM account_wallets WHERE account_id = $1 FOR UPDATE`, accountID,
	).Scan(&dp, &sc, &dust, &ess); err != nil {
		return fmt.Errorf("wallet not found")
	}
	if dp < needDP || sc < needSC || dust < needDust || ess < needEss {
		return fmt.Errorf("insufficient currency balance for trade (need %d DP, %d SC, %d CP, %d ESS)", needDP, needSC, needDust, needEss)
	}
	return nil
}

func debitWallet(ctx context.Context, tx pgx.Tx, accountID string, dp, sc, dust, ess int64) error {
	if dp == 0 && sc == 0 && dust == 0 && ess == 0 {
		return nil
	}
	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets
		SET duel_points = duel_points - $1,
		    soul_crystals = soul_crystals - $2,
		    card_dust = card_dust - $3,
		    shadow_essence = shadow_essence - $4,
		    updated_at = NOW()
		WHERE account_id = $5
		  AND duel_points >= $1 AND soul_crystals >= $2 AND card_dust >= $3 AND shadow_essence >= $4`,
		dp, sc, dust, ess, accountID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return fmt.Errorf("has insufficient currency balance for trade")
	}
	return nil
}

func creditWallet(ctx context.Context, tx pgx.Tx, accountID string, dp, sc, dust, ess int64) error {
	if dp == 0 && sc == 0 && dust == 0 && ess == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
		UPDATE account_wallets
		SET duel_points = duel_points + $1,
		    soul_crystals = soul_crystals + $2,
		    card_dust = card_dust + $3,
		    shadow_essence = shadow_essence + $4,
		    updated_at = NOW()
		WHERE account_id = $5`,
		dp, sc, dust, ess, accountID,
	)
	return err
}

func (s *Service) checkTradeEligibility(ctx context.Context, accountID string) error {
	var createdAt time.Time
	var isBanned bool
	var level int
	err := s.db.QueryRow(ctx, `
		SELECT a.created_at, a.is_banned, ap.duelist_level
		FROM accounts a
		JOIN account_progression ap ON ap.account_id = a.id
		WHERE a.id = $1`, accountID,
	).Scan(&createdAt, &isBanned, &level)
	if err != nil {
		return fmt.Errorf("account not found")
	}
	if isBanned {
		return fmt.Errorf("account is banned")
	}
	if time.Since(createdAt) < newAccountLockHours*time.Hour {
		return fmt.Errorf("new accounts are trade-locked for %d hours", newAccountLockHours)
	}
	if level < minTradeLevel {
		return fmt.Errorf("duelist level %d required to trade (current: %d)", minTradeLevel, level)
	}
	return nil
}

func verifyOwnedAndTradeable(ctx context.Context, tx pgx.Tx, accountID string, cardID int64, qty int) error {
	var owned int
	var tradeable bool
	var lockedUntil *time.Time
	err := tx.QueryRow(ctx, `
		SELECT quantity, is_tradeable, trade_locked_until
		FROM player_cards
		WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE
		ORDER BY quantity DESC LIMIT 1 FOR UPDATE`,
		accountID, cardID,
	).Scan(&owned, &tradeable, &lockedUntil)
	if err != nil || owned < qty {
		return fmt.Errorf("insufficient copies of card %d", cardID)
	}
	if !tradeable {
		return fmt.Errorf("card %d is not tradeable", cardID)
	}
	if lockedUntil != nil && time.Now().Before(*lockedUntil) {
		return fmt.Errorf("card %d is on trade cooldown until %s", cardID, lockedUntil.Format(time.RFC3339))
	}
	return nil
}

func debitPlayerCard(ctx context.Context, tx pgx.Tx, accountID string, cardID int64, qty int) error {
	var pcID string
	var owned int
	var tradeable bool
	var lockedUntil *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT id::text, quantity, is_tradeable, trade_locked_until
		FROM player_cards
		WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE
		ORDER BY quantity DESC LIMIT 1 FOR UPDATE`,
		accountID, cardID).Scan(&pcID, &owned, &tradeable, &lockedUntil); err != nil || owned < qty {
		return fmt.Errorf("insufficient tradeable copies of card %d", cardID)
	}
	if !tradeable {
		return fmt.Errorf("card %d is not tradeable", cardID)
	}
	if lockedUntil != nil && time.Now().Before(*lockedUntil) {
		return fmt.Errorf("card %d is on trade cooldown until %s", cardID, lockedUntil.Format(time.RFC3339))
	}
	if owned == qty {
		_, err := tx.Exec(ctx, `DELETE FROM player_cards WHERE id = $1`, pcID)
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity - $1 WHERE id = $2`, qty, pcID)
	return err
}

func creditLockedPlayerCard(ctx context.Context, tx pgx.Tx, accountID string, cardID int64, qty int, lockUntil time.Time) error {
	var pcID string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM player_cards
		WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE
		ORDER BY quantity DESC LIMIT 1 FOR UPDATE`,
		accountID, cardID).Scan(&pcID)
	if err == nil && pcID != "" {
		_, err = tx.Exec(ctx, `
			UPDATE player_cards SET quantity = quantity + $1, trade_locked_until = $2
			WHERE id = $3`, qty, lockUntil, pcID)
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable, trade_locked_until)
		VALUES ($1, $2, $3, 0, TRUE, $4)`,
		accountID, cardID, qty, lockUntil,
	)
	return err
}

// ExpireStaleTrades cancels expired pending/partially confirmed trades.
func (s *Service) ExpireStaleTrades(ctx context.Context) (int64, error) {
	tag, err := s.db.Exec(ctx, `
		UPDATE trades SET status = 'cancelled', cancelled_at = NOW(), cancel_reason = 'expired'
		WHERE status IN ('pending', 'confirmed_a', 'confirmed_b') AND expires_at <= NOW()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
