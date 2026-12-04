package trade

import "time"

type Trade struct {
	ID                 string      `json:"id"`
	InitiatorID        string      `json:"initiator_id"`
	InitiatorName      string      `json:"initiator_name,omitempty"`
	ReceiverID         string      `json:"receiver_id"`
	ReceiverName       string      `json:"receiver_name,omitempty"`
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
	ID        string `json:"id,omitempty"`
	OwnerID   string `json:"owner_id"`
	CardID    int64  `json:"card_id"`
	CardName  string `json:"card_name,omitempty"`
	CardImage string `json:"card_image,omitempty"`
	Quantity  int    `json:"quantity"`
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
