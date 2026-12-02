package market

import (
	"context"
	"fmt"
	"math"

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

func (s *Service) ListListings(ctx context.Context, cardID int64, archetype, mode string, limit, offset int) ([]Listing, error) {
	q := `SELECT ml.id, ml.seller_id, a.username, ml.card_id, c.name, c.card_type, COALESCE(c.image_url_small,''),
	             ml.quantity, ml.mode::text, ml.price_dp, ml.is_rmt, ml.status::text, ml.expires_at, ml.created_at
	      FROM market_listings ml
	      JOIN accounts a ON a.id = ml.seller_id
	      JOIN cards c ON c.id = ml.card_id
	      WHERE ml.status = 'active' AND ml.expires_at > NOW()`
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
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	if req.Mode == "" {
		req.Mode = "buyout"
	}
	if req.Mode != "buyout" && req.Mode != "auction" {
		return nil, fmt.Errorf("mode must be 'buyout' or 'auction'")
	}
	if req.PriceDP < minListingPrice {
		return nil, fmt.Errorf("minimum listing price is %d DP", minListingPrice)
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

	listingFee := int64(math.Ceil(float64(req.PriceDP) * listingFeeRate))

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

	// Escrow cards from player_cards
	var owned int
	var tradeable bool
	err = tx.QueryRow(ctx, `
		SELECT quantity, is_tradeable FROM player_cards
		WHERE account_id = $1 AND card_id = $2 FOR UPDATE`,
		sellerID, req.CardID,
	).Scan(&owned, &tradeable)
	if err != nil || owned < req.Quantity {
		return nil, fmt.Errorf("insufficient card copies owned")
	}
	if !tradeable {
		return nil, fmt.Errorf("card is not tradeable")
	}

	if owned == req.Quantity {
		_, err = tx.Exec(ctx, `DELETE FROM player_cards WHERE account_id = $1 AND card_id = $2`, sellerID, req.CardID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity - $1 WHERE account_id = $2 AND card_id = $3`, req.Quantity, sellerID, req.CardID)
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
	err = tx.QueryRow(ctx, `
		UPDATE market_listings SET status = 'cancelled'
		WHERE id = $1 AND seller_id = $2 AND status = 'active'
		RETURNING card_id, quantity`,
		listingID, sellerID,
	).Scan(&cardID, &qty)
	if err != nil {
		return fmt.Errorf("active listing not found or unauthorized")
	}

	if err := creditPlayerCard(ctx, tx, sellerID, cardID, qty); err != nil {
		return err
	}

	return tx.Commit(ctx)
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
		WHERE id = $1 AND status = 'active' AND expires_at > NOW() FOR UPDATE`,
		listingID,
	).Scan(&sellerID, &cardID, &qty, &mode, &priceDP)
	if err != nil {
		return fmt.Errorf("listing unavailable")
	}
	if sellerID == buyerID {
		return fmt.Errorf("cannot buy your own listing")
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
	tax := int64(math.Floor(float64(priceDP) * saleTaxRate))
	sellerProceeds := priceDP - tax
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
