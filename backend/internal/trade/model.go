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
	OfferedDP          int64       `json:"offered_dp"`
	OfferedSC          int64       `json:"offered_sc"`
	OfferedDust        int64       `json:"offered_dust"`
	OfferedEssence     int64       `json:"offered_essence"`
	RequestedDP        int64       `json:"requested_dp"`
	RequestedSC        int64       `json:"requested_sc"`
	RequestedDust      int64       `json:"requested_dust"`
	RequestedEssence   int64       `json:"requested_essence"`
	TaxDP              int64       `json:"tax_dp"`
	TaxSC              int64       `json:"tax_sc"`
	TaxDust            int64       `json:"tax_dust"`
	TaxEssence         int64       `json:"tax_essence"`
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
	ReceiverID       string           `json:"receiver_id"`
	OfferedCards     []TradeCardInput `json:"offered_cards"`
	RequestedCards   []TradeCardInput `json:"requested_cards"`
	OfferedDP        int64            `json:"offered_dp"`
	OfferedSC        int64            `json:"offered_sc"`
	OfferedDust      int64            `json:"offered_dust"`
	OfferedEssence   int64            `json:"offered_essence"`
	RequestedDP      int64            `json:"requested_dp"`
	RequestedSC      int64            `json:"requested_sc"`
	RequestedDust    int64            `json:"requested_dust"`
	RequestedEssence int64            `json:"requested_essence"`
}

type TradeCardInput struct {
	CardID   int64 `json:"card_id"`
	Quantity int   `json:"quantity"`
}
