package market

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestCalculateListingFeeAndSaleTax(t *testing.T) {
	if fee := CalculateListingFee(100); fee != 2 {
		t.Fatalf("expected 2 DP fee for 100 DP, got %d", fee)
	}
	if fee := CalculateListingFee(101); fee != 3 {
		t.Fatalf("expected ceiling 3 DP fee for 101 DP, got %d", fee)
	}
	tax, proceeds := CalculateSaleTax(1000)
	if tax != 50 || proceeds != 950 {
		t.Fatalf("expected (50 tax, 950 proceeds), got (%d, %d)", tax, proceeds)
	}
	tax2, proceeds2 := CalculateSaleTax(105)
	if tax2 != 5 || proceeds2 != 100 {
		t.Fatalf("expected (5 tax, 100 proceeds), got (%d, %d)", tax2, proceeds2)
	}
	vipTax, vipProceeds := CalculateSaleTaxForSeller(1000, true)
	if vipTax != 20 || vipProceeds != 980 {
		t.Fatalf("expected VIP 2%% sale tax (20 tax, 980 proceeds), got (%d, %d)", vipTax, vipProceeds)
	}
}

func TestValidateCreateListingRequest(t *testing.T) {
	cases := []struct {
		name    string
		req     CreateListingRequest
		wantErr bool
		wantQty int
		wantMod string
	}{
		{"valid default buyout", CreateListingRequest{CardID: 89631139, PriceDP: 500}, false, 1, "buyout"},
		{"valid auction", CreateListingRequest{CardID: 46986414, Quantity: 2, Mode: "auction", PriceDP: 1000}, false, 2, "auction"},
		{"valid SC buyout", CreateListingRequest{CardID: 89631139, Currency: "sc", PriceAmount: 25}, false, 1, "buyout"},
		{"valid Dust buyout", CreateListingRequest{CardID: 89631139, Currency: "dust", PriceAmount: 40}, false, 1, "buyout"},
		{"valid Essence buyout", CreateListingRequest{CardID: 89631139, Currency: "essence", PriceAmount: 10}, false, 1, "buyout"},
		{"unsupported currency rejected", CreateListingRequest{CardID: 89631139, Currency: "usd", PriceAmount: 50}, true, 0, ""},
		{"below SC price floor", CreateListingRequest{CardID: 89631139, Currency: "sc", PriceAmount: 5}, true, 0, ""},
		{"missing card id", CreateListingRequest{CardID: 0, PriceDP: 500}, true, 0, ""},
		{"below price floor", CreateListingRequest{CardID: 123, PriceDP: 99}, true, 0, ""},
		{"invalid mode", CreateListingRequest{CardID: 123, PriceDP: 500, Mode: "barter"}, true, 0, ""},
		{"exceeds anti-manipulation cap", CreateListingRequest{CardID: 123, Quantity: 11, PriceDP: 500}, true, 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ValidateCreateListingRequest(tc.req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Quantity != tc.wantQty || got.Mode != tc.wantMod {
				t.Fatalf("got qty=%d mode=%q, want qty=%d mode=%q", got.Quantity, got.Mode, tc.wantQty, tc.wantMod)
			}
		})
	}
}

func TestHandlerValidationErrors(t *testing.T) {
	h := NewHandler(NewService(nil))
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("account_id", "acct-1")
		return c.Next()
	})
	app.Post("/market", h.CreateListing)
	app.Get("/market/cards/:cardId/history", h.GetPriceHistory)
	app.Post("/market/:id/bid", h.PlaceBid)

	// Invalid JSON body
	req := httptest.NewRequest(http.MethodPost, "/market", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad JSON, got %v (err=%v)", resp, err)
	}

	// Price below floor
	req2 := httptest.NewRequest(http.MethodPost, "/market", bytes.NewBufferString(`{"card_id":123,"price_dp":50}`))
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := app.Test(req2)
	if err != nil || resp2.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for price below floor, got %v (err=%v)", resp2, err)
	}

	// Invalid cardId on price history
	req3 := httptest.NewRequest(http.MethodGet, "/market/cards/notanumber/history", nil)
	resp3, err := app.Test(req3)
	if err != nil || resp3.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid cardId, got %v (err=%v)", resp3, err)
	}

	// Invalid JSON on PlaceBid
	req4 := httptest.NewRequest(http.MethodPost, "/market/abc/bid", bytes.NewBufferString("nope"))
	req4.Header.Set("Content-Type", "application/json")
	resp4, err := app.Test(req4)
	if err != nil || resp4.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid bid body, got %v (err=%v)", resp4, err)
	}
}
