package monetization

import "testing"

func TestComputeVIPLevel(t *testing.T) {
	if ComputeVIPLevel(0).Level != 0 || ComputeVIPLevel(0).AutoFarmLoop {
		t.Fatal("0 points should be VIP 0 without AutoFarmLoop")
	}
	if v1 := ComputeVIPLevel(100); v1.Level != 1 || v1.FarmSpeedMult != 1.25 || v1.DPBonusPct != 10 || v1.OfflineCapHours != 18 {
		t.Fatalf("100 points should be VIP 1 (1.25x, +10%% DP, 18h cap), got %+v", v1)
	}
	if v5 := ComputeVIPLevel(2500); v5.Level != 5 || v5.FarmSpeedMult != 3.0 || v5.OfflineCapHours != 72 {
		t.Fatalf("2500 points should be VIP 5 (3.0x, 72h), got %+v", v5)
	}
}
