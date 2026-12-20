package social

import "testing"

func TestTradeReputationLabel(t *testing.T) {
	if got := tradeReputationLabel(0); got != "New Trader" {
		t.Fatalf("expected New Trader, got %q", got)
	}
	if got := tradeReputationLabel(3); got != "Verified Trader" {
		t.Fatalf("expected Verified Trader, got %q", got)
	}
	if got := tradeReputationLabel(10); got != "Trusted Trader" {
		t.Fatalf("expected Trusted Trader, got %q", got)
	}
	if got := tradeReputationLabel(30); got != "Grand Merchant" {
		t.Fatalf("expected Grand Merchant, got %q", got)
	}
}

func TestNormalizeFeedScope(t *testing.T) {
	if got := normalizeFeedScope("Friends"); got != "friends" {
		t.Fatalf("expected friends, got %q", got)
	}
	if got := normalizeFeedScope("GUILD"); got != "guild" {
		t.Fatalf("expected guild, got %q", got)
	}
	if got := normalizeFeedScope("other"); got != "global" {
		t.Fatalf("expected global, got %q", got)
	}
}
