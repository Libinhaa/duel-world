package farming

import "testing"

func TestCalcRewards(t *testing.T) {
	svc := &Service{}
	r := svc.calcRewards(4.0, 1.5) // 6 effective hours
	if r.DuelPoints != 1080 {
		t.Fatalf("expected 1080 DP, got %d", r.DuelPoints)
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
	// Effective speed = 2.25; Unified VIP DP mult = 1.3 * 1.5 (Spotlight) = 1.95; DP/hr = 180 * 2.25 * 1.3 * 1.5 = 789.75 -> 2h = 1579 DP
	if prev.DuelPoints != 1579 {
		t.Fatalf("expected 1579 DP with unified VIP+Spotlight multipliers, got %d", prev.DuelPoints)
	}
	if rates.DPPerHour != 790 {
		t.Fatalf("expected 790 DP/hr, got %d", rates.DPPerHour)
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
	fSpd, fCap, fDP, _ := vipProfile(0)
	vSpd, vCap, vDP, _ := vipProfile(3)
	if fSpd != 1.0 || fCap != 12 || fDP != 1.0 {
		t.Fatalf("unexpected Free profile: spd=%v cap=%d dpM=%v", fSpd, fCap, fDP)
	}
	if vSpd != 2.0 || vCap != 36 || vDP != 1.30 {
		t.Fatalf("unexpected Unified VIP profile: spd=%v cap=%d dpM=%v", vSpd, vCap, vDP)
	}
	if minCollectForVIP(0) != 1800 || minCollectForVIP(3) != 900 {
		t.Fatalf("unexpected collect cooldowns: free=%d vip=%d", minCollectForVIP(0), minCollectForVIP(3))
	}
	if rankTierOrder("King of Games") <= rankTierOrder("Diamond") || rankTierOrder("Rookie") != 0 {
		t.Fatal("unexpected rankTierOrder hierarchy")
	}
}
