package trade

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	minTradeLevel       = 25
	newAccountLockHours = 72
	retradeCooldownHrs  = 24
	tradeTaxDPPerCard   = 50 // 3% equivalent base tax per traded card
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) ListTrades(ctx context.Context, accountID string) ([]Trade, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, initiator_id, receiver_id, status::text, initiator_confirmed, receiver_confirmed,
		       tax_dp, expires_at, completed_at, created_at
		FROM trades
		WHERE initiator_id = $1 OR receiver_id = $1
		ORDER BY created_at DESC LIMIT 50`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trades []Trade
	for rows.Next() {
		var t Trade
		if err := rows.Scan(
			&t.ID, &t.InitiatorID, &t.ReceiverID, &t.Status,
			&t.InitiatorConfirmed, &t.ReceiverConfirmed,
			&t.TaxDP, &t.ExpiresAt, &t.CompletedAt, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		trades = append(trades, t)
	}
	return trades, nil
}

func (s *Service) InitiateTrade(ctx context.Context, initiatorID string, req InitiateTradeRequest) (*Trade, error) {
	if req.ReceiverID == "" || req.ReceiverID == initiatorID {
		return nil, fmt.Errorf("invalid receiver")
	}
	if len(req.OfferedCards) == 0 && len(req.RequestedCards) == 0 {
		return nil, fmt.Errorf("trade must include at least one card")
	}

	// Verify both accounts meet level (25+) and 72h account age requirements
	if err := s.checkTradeEligibility(ctx, initiatorID); err != nil {
		return nil, fmt.Errorf("initiator: %w", err)
	}
	if err := s.checkTradeEligibility(ctx, req.ReceiverID); err != nil {
		return nil, fmt.Errorf("receiver: %w", err)
	}

	var totalQty int
	for _, c := range req.OfferedCards {
		if c.Quantity <= 0 {
			return nil, fmt.Errorf("invalid quantity")
		}
		totalQty += c.Quantity
	}
	for _, c := range req.RequestedCards {
		if c.Quantity <= 0 {
			return nil, fmt.Errorf("invalid quantity")
		}
		totalQty += c.Quantity
	}
	taxDP := int64(totalQty * tradeTaxDPPerCard)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Verify ownership & trade-lock on offered cards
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

	tradeID := uuid.New().String()
	var t Trade
	err = tx.QueryRow(ctx, `
		INSERT INTO trades (id, initiator_id, receiver_id, tax_dp)
		VALUES ($1, $2, $3, $4)
		RETURNING id, initiator_id, receiver_id, status::text, initiator_confirmed, receiver_confirmed, tax_dp, expires_at, created_at`,
		tradeID, initiatorID, req.ReceiverID, taxDP,
	).Scan(&t.ID, &t.InitiatorID, &t.ReceiverID, &t.Status, &t.InitiatorConfirmed, &t.ReceiverConfirmed, &t.TaxDP, &t.ExpiresAt, &t.CreatedAt)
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
		SELECT id, initiator_id, receiver_id, status::text, initiator_confirmed, receiver_confirmed, tax_dp, expires_at
		FROM trades WHERE id = $1 FOR UPDATE`, tradeID,
	).Scan(&t.ID, &t.InitiatorID, &t.ReceiverID, &t.Status, &t.InitiatorConfirmed, &t.ReceiverConfirmed, &t.TaxDP, &t.ExpiresAt)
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

	// Both confirmed: charge tax to initiator, swap items, apply 24h anti-flip cooldown
	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
		WHERE account_id = $2 AND duel_points >= $1`,
		t.TaxDP, t.InitiatorID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("initiator has insufficient DP for trade tax (%d DP)", t.TaxDP)
	}

	itemRows, err := tx.Query(ctx, `SELECT owner_id, card_id, quantity FROM trade_items WHERE trade_id = $1`, t.ID)
	if err != nil {
		return nil, err
	}
	var items []TradeItem
	for itemRows.Next() {
		var it TradeItem
		if err := itemRows.Scan(&it.OwnerID, &it.CardID, &it.Quantity); err != nil {
			itemRows.Close()
			return nil, err
		}
		items = append(items, it)
	}
	itemRows.Close()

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
	return &t, tx.Commit(ctx)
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
		FROM player_cards WHERE account_id = $1 AND card_id = $2 FOR UPDATE`,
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
		WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE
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
		WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE
		ORDER BY quantity DESC LIMIT 1 FOR UPDATE`,
		accountID, cardID).Scan(&pcID)
	if err == nil && pcID != "" {
		_, err = tx.Exec(ctx, `
			UPDATE player_cards SET quantity = quantity + $1, trade_locked_until = $2
			WHERE id = $3`, qty, lockUntil, pcID)
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable, trade_locked_until)
		VALUES ($1, $2, $3, TRUE, $4)`,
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
