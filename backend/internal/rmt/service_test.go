package rmt

import (
	"context"
	"testing"

	"github.com/duelworld/backend/pkg/config"
)

func TestComputeFeeSplit(t *testing.T) {
	fee, net := ComputeFeeSplit(500) // $5.00
	if fee != 75 || net != 425 {
		t.Fatalf("expected ($0.75 fee, $4.25 net), got (%d, %d)", fee, net)
	}
	fee2, net2 := ComputeFeeSplit(1000) // $10.00
	if fee2 != 150 || net2 != 850 {
		t.Fatalf("expected (150, 850), got (%d, %d)", fee2, net2)
	}
}

func TestProductionGuardsAndFloors(t *testing.T) {
	prodSvc := NewService(nil, &config.Config{Environment: "production"})

	if err := prodSvc.VerifyKYC(context.Background(), "acct-1"); err == nil {
		t.Fatal("expected VerifyKYC to be rejected in production")
	}
	if _, err := prodSvc.CreateRMTListing(context.Background(), "acct-1", CreateRMTListingRequest{CardID: 1, PriceUSDCents: 50}); err == nil {
		t.Fatal("expected listing below $1.00 floor to fail")
	}
	if _, err := prodSvc.RequestPayout(context.Background(), "acct-1", 500); err == nil {
		t.Fatal("expected payout below $10.00 minimum to fail")
	}
	if _, err := prodSvc.BuyRMTListing(context.Background(), "acct-1", "listing-1"); err == nil {
		t.Fatal("expected production BuyRMTListing without Stripe keys to fail")
	}
}
