package market

import "time"

type Listing struct {
	ID            string    `json:"id"`
	SellerID      string    `json:"seller_id"`
	SellerName    string    `json:"seller_name,omitempty"`
	CardID        int64     `json:"card_id"`
	CardName      string    `json:"card_name,omitempty"`
	CardType      string    `json:"card_type,omitempty"`
	CardImage     string    `json:"card_image,omitempty"`
	Quantity      int       `json:"quantity"`
	Mode          string    `json:"mode"` // buyout, auction
	PriceDP       int64     `json:"price_dp"`
	PriceUSDCents *int64    `json:"price_usd_cents,omitempty"`
	IsRMT         bool      `json:"is_rmt"`
	Status        string    `json:"status"`
	ExpiresAt     time.Time `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateListingRequest struct {
	CardID   int64  `json:"card_id"`
	Quantity int    `json:"quantity"`
	Mode     string `json:"mode"` // buyout | auction
	PriceDP  int64  `json:"price_dp"`
}

type PricePoint struct {
	SoldPriceDP int64     `json:"sold_price_dp"`
	SoldAt      time.Time `json:"sold_at"`
}
