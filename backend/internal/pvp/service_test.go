package pvp

import "testing"

func TestComputeRank(t *testing.T) {
	cases := []struct {
		rp       int
		wantTier string
		wantDiv  int
	}{
		{0, "Rookie", 5},
		{100, "Bronze", 5},
		{500, "Silver", 5},
		{1200, "Gold", 3},
		{1900, "Platinum", 1},
		{2300, "Diamond", 2},
		{2500, "King of Games", 1},
		{4200, "King of Games", 1},
	}
	for _, tc := range cases {
		tier, div := ComputeRank(tc.rp)
		if tier != tc.wantTier || div != tc.wantDiv {
			t.Errorf("ComputeRank(%d) = (%q, %d), want (%q, %d)", tc.rp, tier, div, tc.wantTier, tc.wantDiv)
		}
	}
	if NextTierRP(0) != 100 || NextTierRP(650) != 1000 || NextTierRP(2600) != 2500 {
		t.Fatal("NextTierRP thresholds mismatch")
	}
	if PromotionSCBonus("Bronze") != 25 || PromotionSCBonus("King of Games") != 150 || PromotionSCBonus("Rookie") != 0 {
		t.Fatal("PromotionSCBonus values mismatch")
	}
}
