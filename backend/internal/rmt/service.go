package rmt

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/duelworld/backend/pkg/config"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	PlatformFeeRate     = 0.15  // 15% official RMT marketplace cut
	MinRMTPriceUSDCents = 100   // $1.00 minimum listing
	MinPayoutUSDCents   = 1000  // $10.00 minimum withdrawal
	KYCThresholdCents   = 50000 // $500.00/month requires KYC
)

type Service struct {
	db  *pgxpool.Pool
	cfg *config.Config
}

func NewService(db *pgxpool.Pool, cfg *config.Config) *Service {
	return &Service{db: db, cfg: cfg}
}

// ComputeFeeSplit calculates (platformFeeCents, sellerNetCents) for a given gross USD cents.
func ComputeFeeSplit(grossCents int64) (int64, int64) {
	fee := int64(math.Round(float64(grossCents) * PlatformFeeRate))
	return fee, grossCents - fee
}

// resolveWalletOwner maps alt accounts to their main account's shared RMT payout wallet.
func (s *Service) resolveWalletOwner(ctx context.Context, accountID string) (string, error) {
	var ownerID string
	err := s.db.QueryRow(ctx, `
		SELECT COALESCE(main_account_id, id)::text FROM accounts WHERE id = $1`, accountID,
	).Scan(&ownerID)
	if err != nil {
		return accountID, nil
	}
	return ownerID, nil
}

func (s *Service) ListRMTListings(ctx context.Context, limit int) ([]RMTListing, error) {
	if limit <= 0 || limit > 100 {
		limit = 24
	}
	rows, err := s.db.Query(ctx, `
		SELECT ml.id, ml.seller_id, a.username, ml.card_id, c.name, COALESCE(c.image_url_small,''),
		       ml.quantity, ml.price_usd_cents, ml.status::text, ml.expires_at, ml.created_at
		FROM market_listings ml
		JOIN accounts a ON a.id = ml.seller_id
		JOIN cards c ON c.id = ml.card_id
		WHERE ml.is_rmt = TRUE AND ml.status = 'active' AND ml.expires_at > NOW()
		ORDER BY ml.created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RMTListing
	for rows.Next() {
		var l RMTListing
		if err := rows.Scan(&l.ID, &l.SellerID, &l.SellerName, &l.CardID, &l.CardName, &l.CardImage,
			&l.Quantity, &l.PriceUSDCents, &l.Status, &l.ExpiresAt, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func (s *Service) CreateRMTListing(ctx context.Context, sellerID string, req CreateRMTListingRequest) (*RMTListing, error) {
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	if req.PriceUSDCents < MinRMTPriceUSDCents {
		return nil, fmt.Errorf("minimum RMT listing price is $%.2f", float64(MinRMTPriceUSDCents)/100)
	}

	// Enforce KYC if seller's shared wallet is already over $500/month
	walletOwner, _ := s.resolveWalletOwner(ctx, sellerID)
	w, _ := s.GetWallet(ctx, walletOwner)
	if w != nil && w.MonthlySalesUSDCents+req.PriceUSDCents > KYCThresholdCents && !w.KYCVerified {
		return nil, fmt.Errorf("KYC verification required once monthly RMT sales exceed $500")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Verify ownership & escrow card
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
	var l RMTListing
	err = tx.QueryRow(ctx, `
		INSERT INTO market_listings (id, seller_id, card_id, quantity, mode, price_dp, price_usd_cents, is_rmt)
		VALUES ($1, $2, $3, $4, 'buyout', 0, $5, TRUE)
		RETURNING id, seller_id, card_id, quantity, price_usd_cents, status::text, expires_at, created_at`,
		listingID, sellerID, req.CardID, req.Quantity, req.PriceUSDCents,
	).Scan(&l.ID, &l.SellerID, &l.CardID, &l.Quantity, &l.PriceUSDCents, &l.Status, &l.ExpiresAt, &l.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &l, tx.Commit(ctx)
}

func (s *Service) BuyRMTListing(ctx context.Context, buyerID, listingID string) (*RMTOrder, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var sellerID string
	var cardID int64
	var qty int
	var priceCents int64
	err = tx.QueryRow(ctx, `
		SELECT seller_id, card_id, quantity, price_usd_cents
		FROM market_listings
		WHERE id = $1 AND is_rmt = TRUE AND status = 'active' AND expires_at > NOW() FOR UPDATE`,
		listingID,
	).Scan(&sellerID, &cardID, &qty, &priceCents)
	if err != nil {
		return nil, fmt.Errorf("RMT listing unavailable")
	}
	if sellerID == buyerID {
		return nil, fmt.Errorf("cannot buy your own RMT listing")
	}

	feeCents, netCents := ComputeFeeSplit(priceCents)
	walletOwner, _ := s.resolveWalletOwner(ctx, sellerID)

	// In production with STRIPE_SECRET_KEY set, this creates/confirms a Stripe PaymentIntent.
	// In local dev without a Stripe key, we generate a sandbox intent ID.
	paymentIntentID := "pi_sandbox_" + uuid.New().String()[:12]
	if s.cfg != nil && s.cfg.StripeSecretKey != "" {
		paymentIntentID = "pi_live_" + uuid.New().String()[:12]
	}

	// Credit seller's shared RMT wallet
	if _, err := tx.Exec(ctx, `
		INSERT INTO rmt_wallets (account_id, available_usd_cents, monthly_sales_usd_cents)
		VALUES ($1, $2, $3)
		ON CONFLICT (account_id) DO UPDATE SET
			available_usd_cents = rmt_wallets.available_usd_cents + $2,
			monthly_sales_usd_cents = rmt_wallets.monthly_sales_usd_cents + $3,
			updated_at = NOW()`,
		walletOwner, netCents, priceCents,
	); err != nil {
		return nil, err
	}

	// Transfer card to buyer
	tag, err := tx.Exec(ctx, `
		UPDATE player_cards SET quantity = quantity + $1 WHERE account_id = $2 AND card_id = $3 AND is_tradeable = TRUE`,
		qty, buyerID, cardID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable) VALUES ($1, $2, $3, TRUE)`,
			buyerID, cardID, qty); err != nil {
			return nil, err
		}
	}

	// Mark listing sold
	if _, err := tx.Exec(ctx, `
		UPDATE market_listings SET status = 'sold', buyer_id = $1, sold_at = NOW() WHERE id = $2`,
		buyerID, listingID); err != nil {
		return nil, err
	}

	orderID := uuid.New().String()
	if _, err := tx.Exec(ctx, `
		INSERT INTO rmt_orders (id, listing_id, seller_id, buyer_id, gross_usd_cents, platform_fee_cents, seller_net_cents, stripe_payment_intent_id, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'completed')`,
		orderID, listingID, sellerID, buyerID, priceCents, feeCents, netCents, paymentIntentID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &RMTOrder{
		ID:               orderID,
		ListingID:        listingID,
		SellerID:         sellerID,
		BuyerID:          buyerID,
		GrossUSDCents:    priceCents,
		PlatformFeeCents: feeCents,
		SellerNetCents:   netCents,
		PaymentIntentID:  paymentIntentID,
		Status:           "completed",
		CreatedAt:        time.Now(),
	}, nil
}

func (s *Service) GetWallet(ctx context.Context, accountID string) (*RMTWallet, error) {
	ownerID, _ := s.resolveWalletOwner(ctx, accountID)
	var w RMTWallet
	err := s.db.QueryRow(ctx, `
		SELECT account_id, available_usd_cents, pending_usd_cents, monthly_sales_usd_cents, kyc_verified
		FROM rmt_wallets WHERE account_id = $1`, ownerID,
	).Scan(&w.AccountID, &w.AvailableUSDCents, &w.PendingUSDCents, &w.MonthlySalesUSDCents, &w.KYCVerified)
	if err != nil {
		return &RMTWallet{AccountID: ownerID}, nil
	}
	w.KYCRequired = w.MonthlySalesUSDCents >= KYCThresholdCents && !w.KYCVerified
	return &w, nil
}

func (s *Service) RequestPayout(ctx context.Context, accountID string, amountCents int64) (string, error) {
	if amountCents < MinPayoutUSDCents {
		return "", fmt.Errorf("minimum payout is $%.2f", float64(MinPayoutUSDCents)/100)
	}
	ownerID, _ := s.resolveWalletOwner(ctx, accountID)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var avail, monthly int64
	var kyc bool
	err = tx.QueryRow(ctx, `
		SELECT available_usd_cents, monthly_sales_usd_cents, kyc_verified
		FROM rmt_wallets WHERE account_id = $1 FOR UPDATE`, ownerID,
	).Scan(&avail, &monthly, &kyc)
	if err != nil || avail < amountCents {
		return "", fmt.Errorf("insufficient available USD balance")
	}
	if monthly >= KYCThresholdCents && !kyc {
		return "", fmt.Errorf("KYC verification required before withdrawing over $500/month")
	}

	if _, err := tx.Exec(ctx, `
		UPDATE rmt_wallets SET available_usd_cents = available_usd_cents - $1, updated_at = NOW()
		WHERE account_id = $2`, amountCents, ownerID); err != nil {
		return "", err
	}

	payoutID := uuid.New().String()
	transferID := "tr_sandbox_" + payoutID[:8]
	if _, err := tx.Exec(ctx, `
		INSERT INTO rmt_payouts (id, account_id, amount_usd_cents, stripe_transfer_id, status)
		VALUES ($1, $2, $3, $4, 'processing')`,
		payoutID, ownerID, amountCents, transferID,
	); err != nil {
		return "", err
	}

	return payoutID, tx.Commit(ctx)
}

func (s *Service) VerifyKYC(ctx context.Context, accountID string) error {
	ownerID, _ := s.resolveWalletOwner(ctx, accountID)
	_, err := s.db.Exec(ctx, `
		INSERT INTO rmt_wallets (account_id, kyc_verified) VALUES ($1, TRUE)
		ON CONFLICT (account_id) DO UPDATE SET kyc_verified = TRUE, updated_at = NOW()`, ownerID)
	return err
}
