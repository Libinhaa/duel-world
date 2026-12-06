package farming

import "testing"

func TestCalcRewards(t *testing.T) {
	svc := &Service{}
	r := svc.calcRewards(4.0, 1.5) // 6 effective hours
	if r.DuelPoints != 3000 {
		t.Fatalf("expected 3000 DP, got %d", r.DuelPoints)
	}
	if r.CardDust != 90 {
		t.Fatalf("expected 90 dust (consolidated shards), got %d", r.CardDust)
	}
	if r.CardFragments != 0 {
		t.Fatalf("expected 0 legacy fragments after currency consolidation, got %d", r.CardFragments)
	}
	if r.ShadowEssence != 6 {
		t.Fatalf("expected 6 essence, got %d", r.ShadowEssence)
	}
	if r.DuelistXP != 180 {
		t.Fatalf("expected 180 XP, got %d", r.DuelistXP)
	}
	if len(r.CardsDropped) < 3 {
		t.Fatalf("expected at least 3 guaranteed card drops, got %d", len(r.CardsDropped))
	}
}

func TestComputePreviewAndRatesConsistency(t *testing.T) {
	svc := &Service{}
	// 2 hours, Zone Base 1.5x, VIP 2 (1.5x speed, +20% DP), Weekly Spotlight (+50% DP, 2x cards)
	prev, rates := computePreviewAndRates(2.0, 1.5, 1.5, 2, true)
	r := svc.calcRewardsWithMultipliers(2.0, 1.5, 1.5, 2, true)

	if prev.DuelPoints != r.DuelPoints || prev.CardDust != r.CardDust || prev.ShadowEssence != r.ShadowEssence || prev.DuelistXP != r.DuelistXP {
		t.Fatalf("preview %+v must match actual payout %+v", prev, r)
	}
	// Effective speed = 2.25; DP/hr = 500 * 2.25 * 1.2 * 1.5 = 2025 -> 2h = 4050 DP
	if prev.DuelPoints != 4050 {
		t.Fatalf("expected 4050 DP with VIP+Spotlight multipliers, got %d", prev.DuelPoints)
	}
	if rates.DPPerHour != 2025 {
		t.Fatalf("expected 2025 DP/hr, got %d", rates.DPPerHour)
	}
	// Spotlight doubles card rate: 0.5 * 2.25 * 2.0 = 2.25 cards/hr -> 2h = 4.5 (4 guaranteed, 50% next)
	if prev.GuaranteedCards != 4 || prev.NextCardPct != 50 {
		t.Fatalf("expected 4 guaranteed cards (50%% next), got %d (%d%%)", prev.GuaranteedCards, prev.NextCardPct)
	}
	if len(r.CardsDropped) < 4 {
		t.Fatalf("expected at least 4 dropped cards on spotlight haul, got %d", len(r.CardsDropped))
	}
}

func TestVIPProfileAndRankTierOrder(t *testing.T) {
	var prevSpeed float64
	var prevCap int
	var prevDP float64
	for lvl := 0; lvl <= 5; lvl++ {
		spd, capH, dpM, _ := vipProfile(lvl)
		if spd <= prevSpeed || capH <= prevCap || dpM < prevDP {
			t.Fatalf("VIP %d profile must monotonically increase: spd=%v cap=%d dpM=%v", lvl, spd, capH, dpM)
		}
		prevSpeed, prevCap, prevDP = spd, capH, dpM
	}
	if rankTierOrder("King of Games") <= rankTierOrder("Diamond") || rankTierOrder("Rookie") != 0 {
		t.Fatal("unexpected rankTierOrder hierarchy")
	}
}
