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

func (s *Service) isProduction() bool {
	return s.cfg != nil && s.cfg.Environment == "production"
}

func (s *Service) CreateRMTListing(ctx context.Context, sellerID string, req CreateRMTListingRequest) (*RMTListing, error) {
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	if req.PriceUSDCents < MinRMTPriceUSDCents {
		return nil, fmt.Errorf("minimum RMT listing price is $%.2f", float64(MinRMTPriceUSDCents)/100)
	}

	walletOwner, _ := s.resolveWalletOwner(ctx, sellerID)
	curMonth := time.Now().UTC().Format("2006-01")

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Ensure rmt_wallets row exists & lock it for atomic monthly KYC cap enforcement
	if _, err := tx.Exec(ctx, `
		INSERT INTO rmt_wallets (account_id, monthly_sales_month) VALUES ($1, $2)
		ON CONFLICT (account_id) DO NOTHING`, walletOwner, curMonth); err != nil {
		return nil, err
	}
	var monthly int64
	var kyc bool
	var salesMonth string
	if err := tx.QueryRow(ctx, `
		SELECT monthly_sales_usd_cents, kyc_verified, monthly_sales_month
		FROM rmt_wallets WHERE account_id = $1 FOR UPDATE`, walletOwner,
	).Scan(&monthly, &kyc, &salesMonth); err != nil {
		return nil, err
	}
	if salesMonth != curMonth {
		monthly = 0
		_, _ = tx.Exec(ctx, `UPDATE rmt_wallets SET monthly_sales_usd_cents = 0, monthly_sales_month = $1 WHERE account_id = $2`, curMonth, walletOwner)
	}
	var activeListed int64
	_ = tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(ml.price_usd_cents), 0)
		FROM market_listings ml
		JOIN accounts a ON a.id = ml.seller_id
		WHERE ml.is_rmt = TRUE AND ml.status = 'active' AND ml.expires_at > NOW()
		  AND COALESCE(a.main_account_id, a.id)::text = $1`, walletOwner,
	).Scan(&activeListed)
	if monthly+activeListed+req.PriceUSDCents > KYCThresholdCents && !kyc {
		return nil, fmt.Errorf("KYC verification required once monthly RMT volume exceeds $500")
	}

	// Verify ownership, tradeable, anti-flip lock & escrow exact row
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

func (s *Service) CancelRMTListing(ctx context.Context, sellerID, listingID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var cardID int64
	var qty int
	err = tx.QueryRow(ctx, `
		UPDATE market_listings SET status = 'cancelled'
		WHERE id = $1 AND seller_id = $2 AND is_rmt = TRUE AND status = 'active'
		RETURNING card_id, quantity`,
		listingID, sellerID,
	).Scan(&cardID, &qty)
	if err != nil {
		return fmt.Errorf("active RMT listing not found or unauthorized")
	}

	tag, err := tx.Exec(ctx, `
		UPDATE player_cards SET quantity = quantity + $1
		WHERE account_id = $2 AND card_id = $3 AND is_tradeable = TRUE`, qty, sellerID, cardID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable) VALUES ($1, $2, $3, TRUE)`,
			sellerID, cardID, qty); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Service) BuyRMTListing(ctx context.Context, buyerID, listingID string) (*RMTOrder, error) {
	if s.isProduction() && (s.cfg.StripeSecretKey == "" || s.cfg.StripeWebhookSecret == "") {
		return nil, fmt.Errorf("RMT checkout unavailable: Stripe payment gateway not configured in production")
	}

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
	sellerOwner, _ := s.resolveWalletOwner(ctx, sellerID)
	buyerOwner, _ := s.resolveWalletOwner(ctx, buyerID)
	if sellerID == buyerID || (sellerOwner != "" && sellerOwner == buyerOwner) {
		return nil, fmt.Errorf("cannot buy your own or linked alt RMT listing")
	}

	feeCents, netCents := ComputeFeeSplit(priceCents)
	curMonth := time.Now().UTC().Format("2006-01")

	if s.isProduction() {
		// In production, do NOT credit withdrawable USD or transfer card until Stripe PaymentIntent settles via webhook
		return nil, fmt.Errorf("live Stripe PaymentIntent settlement webhook required in production")
	}

	// Sandbox/dev mode: credit pending_usd_cents (chargeback escrow) so dev flows can be tested safely
	paymentIntentID := "pi_sandbox_" + uuid.New().String()[:12]
	if _, err := tx.Exec(ctx, `
		INSERT INTO rmt_wallets (account_id, pending_usd_cents, monthly_sales_usd_cents, monthly_sales_month)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (account_id) DO UPDATE SET
			pending_usd_cents = rmt_wallets.pending_usd_cents + $2,
			monthly_sales_usd_cents = CASE WHEN rmt_wallets.monthly_sales_month = $4 THEN rmt_wallets.monthly_sales_usd_cents + $3 ELSE $3 END,
			monthly_sales_month = $4,
			updated_at = NOW()`,
		sellerOwner, netCents, priceCents, curMonth,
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
		return &RMTWallet{AccountID: ownerID, SandboxMode: !s.isProduction()}, nil
	}
	w.KYCRequired = w.MonthlySalesUSDCents >= KYCThresholdCents && !w.KYCVerified
	w.SandboxMode = !s.isProduction()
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
	var connectID *string
	err = tx.QueryRow(ctx, `
		SELECT available_usd_cents, monthly_sales_usd_cents, kyc_verified, stripe_connect_id
		FROM rmt_wallets WHERE account_id = $1 FOR UPDATE`, ownerID,
	).Scan(&avail, &monthly, &kyc, &connectID)
	if err != nil || avail < amountCents {
		return "", fmt.Errorf("insufficient available USD balance")
	}
	if monthly >= KYCThresholdCents && !kyc {
		return "", fmt.Errorf("KYC verification required before withdrawing over $500/month")
	}
	if s.isProduction() {
		if connectID == nil || *connectID == "" {
			return "", fmt.Errorf("Stripe Connect account onboarding required before requesting payouts")
		}
		return "", fmt.Errorf("live Stripe Connect payout transfer API is not enabled yet")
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
	if s.isProduction() {
		return fmt.Errorf("self-service KYC is disabled in production; complete Stripe Identity verification")
	}
	ownerID, _ := s.resolveWalletOwner(ctx, accountID)
	_, err := s.db.Exec(ctx, `
		INSERT INTO rmt_wallets (account_id, kyc_verified) VALUES ($1, TRUE)
		ON CONFLICT (account_id) DO UPDATE SET kyc_verified = TRUE, updated_at = NOW()`, ownerID)
	return err
}
