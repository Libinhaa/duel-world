package trade

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestCalculateTradeTax(t *testing.T) {
	if got := CalculateTradeTax(0); got != 0 {
		t.Fatalf("expected 0 tax for 0 cards, got %d", got)
	}
	if got := CalculateTradeTax(-3); got != 0 {
		t.Fatalf("expected 0 tax for negative count, got %d", got)
	}
	if got := CalculateTradeTax(2); got != 100 {
		t.Fatalf("expected 100 DP tax for 2 cards, got %d", got)
	}
	if tax, net := CalculateCurrencyTradeTax(100); tax != 5 || net != 95 {
		t.Fatalf("expected (5 tax, 95 net) for 100 currency, got (%d, %d)", tax, net)
	}
	if tax, net := CalculateCurrencyTradeTax(10); tax != 1 || net != 9 {
		t.Fatalf("expected min 1 tax (1, 9) for 10 currency, got (%d, %d)", tax, net)
	}
}

func TestValidateInitiateTradeRequest(t *testing.T) {
	cases := []struct {
		name      string
		initiator string
		req       InitiateTradeRequest
		wantTotal int
		wantErr   bool
	}{
		{
			name:      "valid 1-for-1 trade",
			initiator: "u1",
			req: InitiateTradeRequest{
				ReceiverID:     "u2",
				OfferedCards:   []TradeCardInput{{CardID: 89631139, Quantity: 1}},
				RequestedCards: []TradeCardInput{{CardID: 46986414, Quantity: 2}},
			},
			wantTotal: 3,
		},
		{
			name:      "self trade rejected",
			initiator: "u1",
			req: InitiateTradeRequest{
				ReceiverID:   "u1",
				OfferedCards: []TradeCardInput{{CardID: 1, Quantity: 1}},
			},
			wantErr: true,
		},
		{
			name:      "empty receiver rejected",
			initiator: "u1",
			req: InitiateTradeRequest{
				OfferedCards: []TradeCardInput{{CardID: 1, Quantity: 1}},
			},
			wantErr: true,
		},
		{
			name:      "empty cards rejected",
			initiator: "u1",
			req:       InitiateTradeRequest{ReceiverID: "u2"},
			wantErr:   true,
		},
		{
			name:      "zero quantity rejected",
			initiator: "u1",
			req: InitiateTradeRequest{
				ReceiverID:   "u2",
				OfferedCards: []TradeCardInput{{CardID: 100, Quantity: 0}},
			},
			wantErr: true,
		},
		{
			name:      "invalid card id rejected",
			initiator: "u1",
			req: InitiateTradeRequest{
				ReceiverID:     "u2",
				RequestedCards: []TradeCardInput{{CardID: -5, Quantity: 1}},
			},
			wantErr: true,
		},
		{
			name:      "duplicate card id rejected",
			initiator: "u1",
			req: InitiateTradeRequest{
				ReceiverID:   "u2",
				OfferedCards: []TradeCardInput{{CardID: 89631139, Quantity: 1}, {CardID: 89631139, Quantity: 1}},
			},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			total, err := ValidateInitiateTradeRequest(tc.initiator, tc.req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tc.wantTotal {
				t.Fatalf("got total=%d, want %d", total, tc.wantTotal)
			}
		})
	}
}

func TestTradeHandlerValidation(t *testing.T) {
	h := NewHandler(NewService(nil))
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("account_id", "acct-1")
		return c.Next()
	})
	app.Post("/trades", h.InitiateTrade)

	req := httptest.NewRequest(http.MethodPost, "/trades", bytes.NewBufferString(`{"receiver_id":"acct-1","offered_cards":[{"card_id":1,"quantity":1}]}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on self-trade, got %v (err=%v)", resp, err)
	}
}
