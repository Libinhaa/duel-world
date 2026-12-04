package market

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	minSellerLevel   = 25
	minBuyerLevel    = 5
	listingFeeRate   = 0.02 // 2% DP sink on listing
	saleTaxRate      = 0.05 // 5% DP sink on sale
	maxSameCardCap   = 10   // anti-manipulation cap
	minListingPrice  = 100  // price floor in DP
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// CalculateListingFee returns the 2% DP listing sink (rounded up).
func CalculateListingFee(priceDP int64) int64 {
	return int64(math.Ceil(float64(priceDP) * listingFeeRate))
}

// CalculateSaleTax returns (platformTaxDP, sellerProceedsDP) for a completed sale.
func CalculateSaleTax(priceDP int64) (int64, int64) {
	tax := int64(math.Floor(float64(priceDP) * saleTaxRate))
	return tax, priceDP - tax
}

// ValidateCreateListingRequest normalizes defaults and validates listing parameters.
func ValidateCreateListingRequest(req CreateListingRequest) (CreateListingRequest, error) {
	if req.CardID <= 0 {
		return req, fmt.Errorf("valid card_id is required")
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	if req.Quantity > maxSameCardCap {
		return req, fmt.Errorf("quantity cannot exceed %d", maxSameCardCap)
	}
	if req.Mode == "" {
		req.Mode = "buyout"
	}
	if req.Mode != "buyout" && req.Mode != "auction" {
		return req, fmt.Errorf("mode must be 'buyout' or 'auction'")
	}
	if req.PriceDP < minListingPrice {
		return req, fmt.Errorf("minimum listing price is %d DP", minListingPrice)
	}
	return req, nil
}

func (s *Service) ListListings(ctx context.Context, cardID int64, archetype, search, mode string, limit, offset int) ([]Listing, error) {
	q := `SELECT ml.id, ml.seller_id, a.username, ml.card_id, c.name, c.card_type, COALESCE(c.image_url_small,''),
	             ml.quantity, ml.mode::text, ml.price_dp, ml.is_rmt, ml.status::text, ml.expires_at, ml.created_at
	      FROM market_listings ml
	      JOIN accounts a ON a.id = ml.seller_id
	      JOIN cards c ON c.id = ml.card_id
	      WHERE ml.status = 'active' AND ml.is_rmt = FALSE AND ml.expires_at > NOW()`
	var args []interface{}
	i := 1

	if cardID > 0 {
		q += fmt.Sprintf(" AND ml.card_id = $%d", i)
		args = append(args, cardID)
		i++
	}
	if archetype != "" {
		q += fmt.Sprintf(" AND c.archetype ILIKE $%d", i)
		args = append(args, "%"+archetype+"%")
		i++
	}
	if search != "" {
		q += fmt.Sprintf(" AND c.name ILIKE $%d", i)
		args = append(args, "%"+search+"%")
		i++
	}
	if mode != "" {
		q += fmt.Sprintf(" AND ml.mode = $%d::listing_mode", i)
		args = append(args, mode)
		i++
	}

	q += fmt.Sprintf(" ORDER BY ml.created_at DESC LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, limit, offset)

	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Listing
	for rows.Next() {
		var l Listing
		if err := rows.Scan(
			&l.ID, &l.SellerID, &l.SellerName, &l.CardID, &l.CardName, &l.CardType, &l.CardImage,
			&l.Quantity, &l.Mode, &l.PriceDP, &l.IsRMT, &l.Status, &l.ExpiresAt, &l.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func (s *Service) GetListing(ctx context.Context, listingID string) (*Listing, error) {
	var l Listing
	err := s.db.QueryRow(ctx, `
		SELECT ml.id, ml.seller_id, a.username, ml.card_id, c.name, c.card_type, COALESCE(c.image_url_small,''),
		       ml.quantity, ml.mode::text, ml.price_dp, ml.is_rmt, ml.status::text, ml.expires_at, ml.created_at
		FROM market_listings ml
		JOIN accounts a ON a.id = ml.seller_id
		JOIN cards c ON c.id = ml.card_id
		WHERE ml.id = $1`, listingID,
	).Scan(
		&l.ID, &l.SellerID, &l.SellerName, &l.CardID, &l.CardName, &l.CardType, &l.CardImage,
		&l.Quantity, &l.Mode, &l.PriceDP, &l.IsRMT, &l.Status, &l.ExpiresAt, &l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *Service) CreateListing(ctx context.Context, sellerID string, req CreateListingRequest) (*Listing, error) {
	req, err := ValidateCreateListingRequest(req)
	if err != nil {
		return nil, err
	}

	// Check seller Duelist Level
	var lvl int
	if err := s.db.QueryRow(ctx, `SELECT duelist_level FROM account_progression WHERE account_id = $1`, sellerID).Scan(&lvl); err != nil {
		return nil, fmt.Errorf("account progression not found")
	}
	if lvl < minSellerLevel {
		return nil, fmt.Errorf("duelist level %d required to sell on market (current: %d)", minSellerLevel, lvl)
	}
	if req.Mode == "auction" && lvl < 40 {
		return nil, fmt.Errorf("duelist level 40 required for auction listings")
	}

	// Anti-manipulation: max 10 active listings of the same card per seller
	var activeCount int
	if err := s.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(quantity), 0) FROM market_listings
		WHERE seller_id = $1 AND card_id = $2 AND status = 'active'`,
		sellerID, req.CardID,
	).Scan(&activeCount); err != nil {
		return nil, err
	}
	if activeCount+req.Quantity > maxSameCardCap {
		return nil, fmt.Errorf("max %d of the same card can be listed simultaneously", maxSameCardCap)
	}

	listingFee := CalculateListingFee(req.PriceDP)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Deduct listing fee DP
	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
		WHERE account_id = $2 AND duel_points >= $1`,
		listingFee, sellerID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("insufficient Duel Points for 2%% listing fee (%d DP)", listingFee)
	}

	// Escrow cards from player_cards (checking tradeable & anti-flip lock, targeting exact locked row)
	var pcID string
	var owned int
	var tradeable bool
	var lockedUntil *time.Time
	err = tx.QueryRow(ctx, `
		SELECT id::text, quantity, is_tradeable, trade_locked_until FROM player_cards
		WHERE account_id = $1 AND card_id = $2 AND is_tradeable = TRUE
		ORDER BY quantity DESC LIMIT 1 FOR UPDATE`,
		sellerID, req.CardID,
	).Scan(&pcID, &owned, &tradeable, &lockedUntil)
	if err != nil || owned < req.Quantity {
		return nil, fmt.Errorf("insufficient tradeable card copies owned")
	}
	if !tradeable {
		return nil, fmt.Errorf("card is not tradeable")
	}
	if lockedUntil != nil && time.Now().Before(*lockedUntil) {
		return nil, fmt.Errorf("card is trade-locked until %s", lockedUntil.Format(time.RFC3339))
	}

	if owned == req.Quantity {
		_, err = tx.Exec(ctx, `DELETE FROM player_cards WHERE id = $1`, pcID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity - $1 WHERE id = $2`, req.Quantity, pcID)
	}
	if err != nil {
		return nil, err
	}

	listingID := uuid.New().String()
	var l Listing
	err = tx.QueryRow(ctx, `
		INSERT INTO market_listings (id, seller_id, card_id, quantity, mode, price_dp)
		VALUES ($1, $2, $3, $4, $5::listing_mode, $6)
		RETURNING id, seller_id, card_id, quantity, mode::text, price_dp, is_rmt, status::text, expires_at, created_at`,
		listingID, sellerID, req.CardID, req.Quantity, req.Mode, req.PriceDP,
	).Scan(&l.ID, &l.SellerID, &l.CardID, &l.Quantity, &l.Mode, &l.PriceDP, &l.IsRMT, &l.Status, &l.ExpiresAt, &l.CreatedAt)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *Service) CancelListing(ctx context.Context, sellerID, listingID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var cardID int64
	var qty int
	var mode string
	err = tx.QueryRow(ctx, `
		UPDATE market_listings SET status = 'cancelled'
		WHERE id = $1 AND seller_id = $2 AND status = 'active' AND is_rmt = FALSE
		RETURNING card_id, quantity, mode::text`,
		listingID, sellerID,
	).Scan(&cardID, &qty, &mode)
	if err != nil {
		return fmt.Errorf("active listing not found or unauthorized")
	}

	// If auction has an active highest bidder, refund their escrowed DP
	if mode == "auction" {
		var topBidder string
		var topBid int64
		if err := tx.QueryRow(ctx, `
			SELECT bidder_id::text, bid_dp FROM market_auction_bids
			WHERE listing_id = $1 ORDER BY bid_dp DESC LIMIT 1`, listingID,
		).Scan(&topBidder, &topBid); err == nil && topBidder != "" && topBid > 0 {
			if _, err := tx.Exec(ctx, `
				UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW()
				WHERE account_id = $2`, topBid, topBidder); err != nil {
				return err
			}
		}
	}

	if err := creditPlayerCard(ctx, tx, sellerID, cardID, qty); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Service) sameAccountOwner(ctx context.Context, tx pgx.Tx, aID, bID string) bool {
	if aID == bID {
		return true
	}
	var ownerA, ownerB string
	_ = tx.QueryRow(ctx, `SELECT COALESCE(main_account_id, id)::text FROM accounts WHERE id = $1`, aID).Scan(&ownerA)
	_ = tx.QueryRow(ctx, `SELECT COALESCE(main_account_id, id)::text FROM accounts WHERE id = $1`, bID).Scan(&ownerB)
	return ownerA != "" && ownerA == ownerB
}

func (s *Service) BuyListing(ctx context.Context, buyerID, listingID string) error {
	var lvl int
	if err := s.db.QueryRow(ctx, `SELECT duelist_level FROM account_progression WHERE account_id = $1`, buyerID).Scan(&lvl); err != nil || lvl < minBuyerLevel {
		return fmt.Errorf("duelist level %d required to buy on market", minBuyerLevel)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var sellerID, mode string
	var cardID int64
	var qty int
	var priceDP int64
	err = tx.QueryRow(ctx, `
		SELECT seller_id, card_id, quantity, mode::text, price_dp
		FROM market_listings
		WHERE id = $1 AND status = 'active' AND is_rmt = FALSE AND expires_at > NOW() FOR UPDATE`,
		listingID,
	).Scan(&sellerID, &cardID, &qty, &mode, &priceDP)
	if err != nil {
		return fmt.Errorf("listing unavailable")
	}
	if s.sameAccountOwner(ctx, tx, sellerID, buyerID) {
		return fmt.Errorf("cannot buy your own or linked alt listing")
	}
	if mode != "buyout" {
		return fmt.Errorf("auction listings cannot be instant-bought")
	}

	// Deduct DP from buyer
	tag, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points - $1, updated_at = NOW()
		WHERE account_id = $2 AND duel_points >= $1`,
		priceDP, buyerID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		return fmt.Errorf("insufficient Duel Points")
	}

	// Credit seller (minus 5% platform tax)
	_, sellerProceeds := CalculateSaleTax(priceDP)
	if _, err := tx.Exec(ctx, `
		UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW()
		WHERE account_id = $2`,
		sellerProceeds, sellerID,
	); err != nil {
		return err
	}

	// Transfer card to buyer
	if err := creditPlayerCard(ctx, tx, buyerID, cardID, qty); err != nil {
		return err
	}

	// Mark listing sold
	if _, err := tx.Exec(ctx, `
		UPDATE market_listings SET status = 'sold', buyer_id = $1, sold_at = NOW() WHERE id = $2`,
		buyerID, listingID,
	); err != nil {
		return err
	}

	// Record price history
	if _, err := tx.Exec(ctx, `
		INSERT INTO market_price_history (card_id, sold_price_dp) VALUES ($1, $2)`,
		cardID, priceDP/int64(qty),
	); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Service) GetPriceHistory(ctx context.Context, cardID int64) ([]PricePoint, error) {
	rows, err := s.db.Query(ctx, `
		SELECT sold_price_dp, sold_at FROM market_price_history
		WHERE card_id = $1 AND sold_at >= NOW() - INTERVAL '7 days'
		ORDER BY sold_at ASC`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []PricePoint
	for rows.Next() {
		var p PricePoint
		if err := rows.Scan(&p.SoldPriceDP, &p.SoldAt); err != nil {
			return nil, err
		}
		history = append(history, p)
	}
	return history, nil
}

func creditPlayerCard(ctx context.Context, tx pgx.Tx, accountID string, cardID int64, qty int) error {
	tag, err := tx.Exec(ctx, `
		UPDATE player_cards SET quantity = quantity + $1
		WHERE account_id = $2 AND card_id = $3 AND is_tradeable = TRUE`,
		qty, accountID, cardID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		_, err = tx.Exec(ctx, `
			INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable)
			VALUES ($1, $2, $3, TRUE)`,
			accountID, cardID, qty,
		)
		return err
	}
	return nil
}

// SettleExpiredListings finalizes expired auctions (awarding cards to winners & paying sellers)
// and returns escrowed cards for expired unsold buyout/RMT listings.
func (s *Service) SettleExpiredListings(ctx context.Context) (int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT id::text, seller_id::text, card_id, quantity, mode::text, is_rmt
		FROM market_listings
		WHERE status = 'active' AND expires_at <= NOW()
		ORDER BY expires_at ASC
		LIMIT 50
		FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	type expItem struct {
		id, sellerID, mode string
		cardID             int64
		qty                int
		isRMT              bool
	}
	var items []expItem
	for rows.Next() {
		var it expItem
		if err := rows.Scan(&it.id, &it.sellerID, &it.cardID, &it.qty, &it.mode, &it.isRMT); err != nil {
			rows.Close()
			return 0, err
		}
		items = append(items, it)
	}
	rows.Close()

	for _, it := range items {
		if it.mode == "auction" && !it.isRMT {
			var winnerID string
			var winBid int64
			err := tx.QueryRow(ctx, `
				SELECT bidder_id::text, bid_dp FROM market_auction_bids
				WHERE listing_id = $1 ORDER BY bid_dp DESC LIMIT 1`, it.id,
			).Scan(&winnerID, &winBid)
			if err == nil && winnerID != "" && winBid > 0 {
				_, proceeds := CalculateSaleTax(winBid)
				if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + $1, updated_at = NOW() WHERE account_id = $2`, proceeds, it.sellerID); err != nil {
					return 0, err
				}
				if err := creditPlayerCard(ctx, tx, winnerID, it.cardID, it.qty); err != nil {
					return 0, err
				}
				if _, err := tx.Exec(ctx, `UPDATE market_listings SET status = 'sold', buyer_id = $1, sold_at = NOW() WHERE id = $2`, winnerID, it.id); err != nil {
					return 0, err
				}
				_, _ = tx.Exec(ctx, `INSERT INTO market_price_history (card_id, sold_price_dp) VALUES ($1, $2)`, it.cardID, winBid)
				continue
			}
		}
		// Expired without sale: return escrowed card to seller
		if _, err := tx.Exec(ctx, `UPDATE market_listings SET status = 'expired' WHERE id = $1`, it.id); err != nil {
			return 0, err
		}
		if err := creditPlayerCard(ctx, tx, it.sellerID, it.cardID, it.qty); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(items), nil
}
