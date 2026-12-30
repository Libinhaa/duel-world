package market

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	minSellerLevel = 25
	minBuyerLevel  = 5
	listingFeeRate = 0.02 // 2% currency sink on listing
	saleTaxRate    = 0.05 // 5% currency sink on completed sale
	vipSaleTaxRate = 0.02 // 2% reduced sale tax for active VIP sellers
	maxSameCardCap = 10   // anti-manipulation cap
)

// CurrencySpec defines floor price, auction increment, display label, and wallet DB column.
type CurrencySpec struct {
	Code       string
	Label      string
	WalletCol  string
	MinPrice   int64
	AuctionInc int64
}

var supportedCurrencies = map[string]CurrencySpec{
	"dp":      {Code: "dp", Label: "DP", WalletCol: "duel_points", MinPrice: 100, AuctionInc: 10},
	"sc":      {Code: "sc", Label: "SC", WalletCol: "soul_crystals", MinPrice: 10, AuctionInc: 5},
	"dust":    {Code: "dust", Label: "CP", WalletCol: "card_dust", MinPrice: 20, AuctionInc: 5},
	"essence": {Code: "essence", Label: "ESS", WalletCol: "shadow_essence", MinPrice: 5, AuctionInc: 1},
}

// NormalizeCurrency validates and normalizes a market currency code (default "dp").
func NormalizeCurrency(raw string) (CurrencySpec, error) {
	c := strings.ToLower(strings.TrimSpace(raw))
	if c == "" {
		c = "dp"
	}
	spec, ok := supportedCurrencies[c]
	if !ok {
		return CurrencySpec{}, fmt.Errorf("unsupported market currency %q (allowed: dp, sc, dust, essence)", raw)
	}
	return spec, nil
}

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// CalculateListingFee returns the 2% currency listing sink (rounded up, min 1).
func CalculateListingFee(price int64) int64 {
	if price <= 0 {
		return 0
	}
	fee := int64(math.Ceil(float64(price) * listingFeeRate))
	if fee < 1 {
		fee = 1
	}
	return fee
}

// CalculateSaleTax returns (platformTax, sellerProceeds) for a completed sale (5% tax, min 1).
func CalculateSaleTax(price int64) (int64, int64) {
	return CalculateSaleTaxForSeller(price, false)
}

// CalculateSaleTaxForSeller returns (platformTax, sellerProceeds) applying 2% for active VIP sellers and 5% otherwise.
func CalculateSaleTaxForSeller(price int64, isVIP bool) (int64, int64) {
	if price <= 0 {
		return 0, 0
	}
	rate := saleTaxRate
	if isVIP {
		rate = vipSaleTaxRate
	}
	tax := int64(math.Floor(float64(price) * rate))
	if tax < 1 && price > 1 {
		tax = 1
	}
	return tax, price - tax
}

func isSellerVIP(ctx context.Context, tx pgx.Tx, sellerID string) bool {
	var active bool
	_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM player_vip WHERE account_id = $1::uuid AND vip_expires_at > NOW())`, sellerID).Scan(&active)
	return active
}

// ValidateCreateListingRequest normalizes defaults and validates multi-currency listing parameters.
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
	spec, err := NormalizeCurrency(req.Currency)
	if err != nil {
		return req, err
	}
	req.Currency = spec.Code
	if req.PriceAmount <= 0 && req.PriceDP > 0 {
		req.PriceAmount = req.PriceDP
	}
	req.PriceDP = req.PriceAmount
	if req.PriceAmount < spec.MinPrice {
		return req, fmt.Errorf("minimum listing price is %d %s", spec.MinPrice, spec.Label)
	}
	return req, nil
}

func (s *Service) ListListings(ctx context.Context, cardID int64, archetype, search, mode, currency string, limit, offset int) ([]Listing, error) {
	q := `SELECT ml.id, ml.seller_id, a.username, ml.card_id, c.name, c.card_type, COALESCE(c.image_url_small,''),
	             ml.quantity, ml.mode::text, COALESCE(ml.currency, 'dp'),
	             CASE WHEN ml.price_amount > 0 THEN ml.price_amount ELSE ml.price_dp END,
	             ml.status::text, ml.expires_at, ml.created_at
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
	if currency != "" {
		if spec, err := NormalizeCurrency(currency); err == nil {
			q += fmt.Sprintf(" AND ml.currency = $%d", i)
			args = append(args, spec.Code)
			i++
		}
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
			&l.Quantity, &l.Mode, &l.Currency, &l.PriceAmount, &l.Status, &l.ExpiresAt, &l.CreatedAt,
		); err != nil {
			return nil, err
		}
		l.PriceDP = l.PriceAmount
		out = append(out, l)
	}
	return out, nil
}

func (s *Service) GetListing(ctx context.Context, listingID string) (*Listing, error) {
	var l Listing
	err := s.db.QueryRow(ctx, `
		SELECT ml.id, ml.seller_id, a.username, ml.card_id, c.name, c.card_type, COALESCE(c.image_url_small,''),
		       ml.quantity, ml.mode::text, COALESCE(ml.currency, 'dp'),
		       CASE WHEN ml.price_amount > 0 THEN ml.price_amount ELSE ml.price_dp END,
		       ml.status::text, ml.expires_at, ml.created_at
		FROM market_listings ml
		JOIN accounts a ON a.id = ml.seller_id
		JOIN cards c ON c.id = ml.card_id
		WHERE ml.id = $1 AND ml.is_rmt = FALSE`, listingID,
	).Scan(
		&l.ID, &l.SellerID, &l.SellerName, &l.CardID, &l.CardName, &l.CardType, &l.CardImage,
		&l.Quantity, &l.Mode, &l.Currency, &l.PriceAmount, &l.Status, &l.ExpiresAt, &l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	l.PriceDP = l.PriceAmount
	return &l, nil
}

func debitWalletCurrency(ctx context.Context, tx pgx.Tx, accountID string, spec CurrencySpec, amount int64) error {
	if amount <= 0 {
		return nil
	}
	q := fmt.Sprintf(`UPDATE account_wallets SET %s = %s - $1, updated_at = NOW() WHERE account_id = $2 AND %s >= $1`,
		spec.WalletCol, spec.WalletCol, spec.WalletCol)
	tag, err := tx.Exec(ctx, q, amount, accountID)
	if err != nil || tag.RowsAffected() == 0 {
		return fmt.Errorf("insufficient %s (need %d %s)", spec.Label, amount, spec.Label)
	}
	return nil
}

func creditWalletCurrency(ctx context.Context, tx pgx.Tx, accountID string, spec CurrencySpec, amount int64) error {
	if amount <= 0 {
		return nil
	}
	q := fmt.Sprintf(`UPDATE account_wallets SET %s = %s + $1, updated_at = NOW() WHERE account_id = $2`,
		spec.WalletCol, spec.WalletCol)
	_, err := tx.Exec(ctx, q, amount, accountID)
	return err
}

func (s *Service) CreateListing(ctx context.Context, sellerID string, req CreateListingRequest) (*Listing, error) {
	req, err := ValidateCreateListingRequest(req)
	if err != nil {
		return nil, err
	}
	spec, _ := NormalizeCurrency(req.Currency)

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

	listingFee := CalculateListingFee(req.PriceAmount)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Deduct 2% listing fee in the chosen listing currency
	if err := debitWalletCurrency(ctx, tx, sellerID, spec, listingFee); err != nil {
		return nil, fmt.Errorf("insufficient %s for 2%% listing fee (%d %s)", spec.Label, listingFee, spec.Label)
	}

	// Escrow cards from player_cards (checking tradeable & anti-flip lock, targeting exact locked row)
	var pcID string
	var owned int
	var tradeable bool
	var lockedUntil *time.Time
	err = tx.QueryRow(ctx, `
		SELECT id::text, quantity, is_tradeable, trade_locked_until FROM player_cards
		WHERE account_id = $1 AND card_id = $2 AND foil_level = 0 AND is_tradeable = TRUE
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
		INSERT INTO market_listings (id, seller_id, card_id, quantity, mode, currency, price_amount, price_dp, is_rmt)
		VALUES ($1, $2, $3, $4, $5::listing_mode, $6, $7, $7, FALSE)
		RETURNING id, seller_id, card_id, quantity, mode::text, currency, price_amount, status::text, expires_at, created_at`,
		listingID, sellerID, req.CardID, req.Quantity, req.Mode, spec.Code, req.PriceAmount,
	).Scan(&l.ID, &l.SellerID, &l.CardID, &l.Quantity, &l.Mode, &l.Currency, &l.PriceAmount, &l.Status, &l.ExpiresAt, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	l.PriceDP = l.PriceAmount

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
	var mode, cur string
	err = tx.QueryRow(ctx, `
		UPDATE market_listings SET status = 'cancelled'
		WHERE id = $1 AND seller_id = $2 AND status = 'active' AND is_rmt = FALSE
		RETURNING card_id, quantity, mode::text, COALESCE(currency, 'dp')`,
		listingID, sellerID,
	).Scan(&cardID, &qty, &mode, &cur)
	if err != nil {
		return fmt.Errorf("active listing not found or unauthorized")
	}

	// If auction has an active highest bidder, refund their escrowed currency
	if mode == "auction" {
		spec, _ := NormalizeCurrency(cur)
		var topBidder string
		var topBid int64
		if err := tx.QueryRow(ctx, `
			SELECT bidder_id::text, bid_dp FROM market_auction_bids
			WHERE listing_id = $1 ORDER BY bid_dp DESC LIMIT 1`, listingID,
		).Scan(&topBidder, &topBid); err == nil && topBidder != "" && topBid > 0 {
			if err := creditWalletCurrency(ctx, tx, topBidder, spec, topBid); err != nil {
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

	var sellerID, mode, cur string
	var cardID int64
	var qty int
	var priceAmt int64
	err = tx.QueryRow(ctx, `
		SELECT seller_id, card_id, quantity, mode::text, COALESCE(currency, 'dp'),
		       CASE WHEN price_amount > 0 THEN price_amount ELSE price_dp END
		FROM market_listings
		WHERE id = $1 AND status = 'active' AND is_rmt = FALSE AND expires_at > NOW() FOR UPDATE`,
		listingID,
	).Scan(&sellerID, &cardID, &qty, &mode, &cur, &priceAmt)
	if err != nil {
		return fmt.Errorf("listing unavailable")
	}
	if s.sameAccountOwner(ctx, tx, sellerID, buyerID) {
		return fmt.Errorf("cannot buy your own or linked alt listing")
	}
	if mode != "buyout" {
		return fmt.Errorf("auction listings cannot be instant-bought")
	}

	spec, err := NormalizeCurrency(cur)
	if err != nil {
		return err
	}

	// Deduct listing currency from buyer
	if err := debitWalletCurrency(ctx, tx, buyerID, spec, priceAmt); err != nil {
		return err
	}

	// Credit seller minus platform sale tax (2% for active VIP sellers, 5% standard)
	_, sellerProceeds := CalculateSaleTaxForSeller(priceAmt, isSellerVIP(ctx, tx, sellerID))
	if err := creditWalletCurrency(ctx, tx, sellerID, spec, sellerProceeds); err != nil {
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
		INSERT INTO market_price_history (card_id, currency, sold_price_dp) VALUES ($1, $2, $3)`,
		cardID, spec.Code, priceAmt/int64(qty),
	); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *Service) GetPriceHistory(ctx context.Context, cardID int64) ([]PricePoint, error) {
	rows, err := s.db.Query(ctx, `
		SELECT COALESCE(currency, 'dp'), sold_price_dp, sold_at FROM market_price_history
		WHERE card_id = $1 AND sold_at >= NOW() - INTERVAL '7 days'
		ORDER BY sold_at ASC`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []PricePoint
	for rows.Next() {
		var p PricePoint
		if err := rows.Scan(&p.Currency, &p.SoldPrice, &p.SoldAt); err != nil {
			return nil, err
		}
		p.SoldPriceDP = p.SoldPrice
		history = append(history, p)
	}
	return history, nil
}

func creditPlayerCard(ctx context.Context, tx pgx.Tx, accountID string, cardID int64, qty int) error {
	tag, err := tx.Exec(ctx, `
		UPDATE player_cards SET quantity = quantity + $1
		WHERE account_id = $2 AND card_id = $3 AND foil_level = 0 AND is_tradeable = TRUE`,
		qty, accountID, cardID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		_, err = tx.Exec(ctx, `
			INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable)
			VALUES ($1, $2, $3, 0, TRUE)`,
			accountID, cardID, qty,
		)
		return err
	}
	return nil
}

// SettleExpiredListings finalizes expired auctions (awarding cards to winners & paying sellers minus 5% tax)
// and returns escrowed cards for expired unsold listings.
func (s *Service) SettleExpiredListings(ctx context.Context) (int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT id::text, seller_id::text, card_id, quantity, mode::text, COALESCE(currency, 'dp'), is_rmt
		FROM market_listings
		WHERE status = 'active' AND expires_at <= NOW()
		ORDER BY expires_at ASC
		LIMIT 50
		FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	type expItem struct {
		id, sellerID, mode, cur string
		cardID                  int64
		qty                     int
		isRMT                   bool
	}
	var items []expItem
	for rows.Next() {
		var it expItem
		if err := rows.Scan(&it.id, &it.sellerID, &it.cardID, &it.qty, &it.mode, &it.cur, &it.isRMT); err != nil {
			rows.Close()
			return 0, err
		}
		items = append(items, it)
	}
	rows.Close()

	for _, it := range items {
		if it.mode == "auction" && !it.isRMT {
			spec, _ := NormalizeCurrency(it.cur)
			var winnerID string
			var winBid int64
			err := tx.QueryRow(ctx, `
				SELECT bidder_id::text, bid_dp FROM market_auction_bids
				WHERE listing_id = $1 ORDER BY bid_dp DESC LIMIT 1`, it.id,
			).Scan(&winnerID, &winBid)
			if err == nil && winnerID != "" && winBid > 0 {
				_, proceeds := CalculateSaleTaxForSeller(winBid, isSellerVIP(ctx, tx, it.sellerID))
				if err := creditWalletCurrency(ctx, tx, it.sellerID, spec, proceeds); err != nil {
					return 0, err
				}
				if err := creditPlayerCard(ctx, tx, winnerID, it.cardID, it.qty); err != nil {
					return 0, err
				}
				if _, err := tx.Exec(ctx, `UPDATE market_listings SET status = 'sold', buyer_id = $1, sold_at = NOW() WHERE id = $2`, winnerID, it.id); err != nil {
					return 0, err
				}
				_, _ = tx.Exec(ctx, `INSERT INTO market_price_history (card_id, currency, sold_price_dp) VALUES ($1, $2, $3)`, it.cardID, spec.Code, winBid)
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
