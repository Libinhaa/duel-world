package trade

import "time"

type Trade struct {
	ID                 string      `json:"id"`
	InitiatorID        string      `json:"initiator_id"`
	ReceiverID         string      `json:"receiver_id"`
	Status             string      `json:"status"`
	InitiatorConfirmed bool        `json:"initiator_confirmed"`
	ReceiverConfirmed  bool        `json:"receiver_confirmed"`
	TaxDP              int64       `json:"tax_dp"`
	ExpiresAt          time.Time   `json:"expires_at"`
	CompletedAt        *time.Time  `json:"completed_at,omitempty"`
	CreatedAt          time.Time   `json:"created_at"`
	Items              []TradeItem `json:"items,omitempty"`
}

type TradeItem struct {
	ID       string `json:"id,omitempty"`
	OwnerID  string `json:"owner_id"`
	CardID   int64  `json:"card_id"`
	Quantity int    `json:"quantity"`
}

type InitiateTradeRequest struct {
	ReceiverID     string           `json:"receiver_id"`
	OfferedCards   []TradeCardInput `json:"offered_cards"`
	RequestedCards []TradeCardInput `json:"requested_cards"`
}

type TradeCardInput struct {
	CardID   int64 `json:"card_id"`
	Quantity int   `json:"quantity"`
}
