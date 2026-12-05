package market

import "time"

type Listing struct {
	ID          string    `json:"id"`
	SellerID    string    `json:"seller_id"`
	SellerName  string    `json:"seller_name,omitempty"`
	CardID      int64     `json:"card_id"`
	CardName    string    `json:"card_name,omitempty"`
	CardType    string    `json:"card_type,omitempty"`
	CardImage   string    `json:"card_image,omitempty"`
	Quantity    int       `json:"quantity"`
	Mode        string    `json:"mode"`     // buyout, auction
	Currency    string    `json:"currency"` // dp, sc, dust, essence
	PriceAmount int64     `json:"price_amount"`
	PriceDP     int64     `json:"price_dp"` // backward-compatible alias of PriceAmount
	Status      string    `json:"status"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateListingRequest struct {
	CardID      int64  `json:"card_id"`
	Quantity    int    `json:"quantity"`
	Mode        string `json:"mode"`     // buyout | auction
	Currency    string `json:"currency"` // dp (default) | sc | dust | essence
	PriceAmount int64  `json:"price_amount"`
	PriceDP     int64  `json:"price_dp"` // backward-compatible alias when price_amount is omitted
}

type PricePoint struct {
	Currency    string    `json:"currency"`
	SoldPrice   int64     `json:"sold_price"`
	SoldPriceDP int64     `json:"sold_price_dp"`
	SoldAt      time.Time `json:"sold_at"`
}
