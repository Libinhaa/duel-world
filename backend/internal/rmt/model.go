package rmt

import "time"

type RMTListing struct {
	ID            string    `json:"id"`
	SellerID      string    `json:"seller_id"`
	SellerName    string    `json:"seller_name,omitempty"`
	CardID        int64     `json:"card_id"`
	CardName      string    `json:"card_name,omitempty"`
	CardImage     string    `json:"card_image,omitempty"`
	Quantity      int       `json:"quantity"`
	PriceUSDCents int64     `json:"price_usd_cents"`
	Status        string    `json:"status"`
	ExpiresAt     time.Time `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateRMTListingRequest struct {
	CardID        int64 `json:"card_id"`
	Quantity      int   `json:"quantity"`
	PriceUSDCents int64 `json:"price_usd_cents"`
}

type RMTWallet struct {
	AccountID            string `json:"account_id"`
	AvailableUSDCents    int64  `json:"available_usd_cents"`
	PendingUSDCents      int64  `json:"pending_usd_cents"`
	MonthlySalesUSDCents int64  `json:"monthly_sales_usd_cents"`
	KYCVerified          bool   `json:"kyc_verified"`
	KYCRequired          bool   `json:"kyc_required"`
	SandboxMode          bool   `json:"sandbox_mode"`
}

type RMTOrder struct {
	ID               string    `json:"id"`
	ListingID        string    `json:"listing_id"`
	SellerID         string    `json:"seller_id"`
	BuyerID          string    `json:"buyer_id"`
	GrossUSDCents    int64     `json:"gross_usd_cents"`
	PlatformFeeCents int64     `json:"platform_fee_cents"`
	SellerNetCents   int64     `json:"seller_net_cents"`
	PaymentIntentID  string    `json:"stripe_payment_intent_id"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

type PayoutRequest struct {
	AmountUSDCents int64 `json:"amount_usd_cents"`
}
