package farming

import "testing"

func TestRankTierOrder(t *testing.T) {
	if rankTierOrder("King of Games") <= rankTierOrder("Diamond") {
		t.Fatal("expected King of Games > Diamond")
	}
	if rankTierOrder("Diamond") <= rankTierOrder("Platinum") || rankTierOrder("Bronze") <= rankTierOrder("Rookie") {
		t.Fatal("unexpected rankTierOrder hierarchy")
	}
	if rankTierOrder("Rookie") != 0 {
		t.Fatalf("expected Rookie order 0, got %d", rankTierOrder("Rookie"))
	}
}
