package rmt

import "testing"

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
