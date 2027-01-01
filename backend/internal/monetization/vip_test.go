package monetization

import "testing"

func TestComputeVIPLevel(t *testing.T) {
	free := ComputeVIPLevel(0)
	if free.Level != 0 || free.FarmSpeedMult != 1.0 || free.OfflineCapHours != 12 || free.OfflineCooldownMin != 30 || free.MarketTaxPct != 5 {
		t.Fatalf("unexpected Free tier: %+v", free)
	}
	vip := ComputeVIPLevel(100)
	if vip.Level != 3 || vip.FarmSpeedMult != 2.0 || vip.OfflineCapHours != 36 || vip.OfflineCooldownMin != 15 || vip.DPBonusPct != 30 || vip.MarketTaxPct != 2 || vip.ShopDiscountPct != 20 {
		t.Fatalf("unexpected Active VIP tier: %+v", vip)
	}
}

func TestVIPSustainabilityNoInfiniteFreeLoop(t *testing.T) {
	if DailyFreeBonusSC != 5 {
		t.Fatalf("expected DailyFreeBonusSC = 5, got %d", DailyFreeBonusSC)
	}
	if VIPDailyRewardDP != 250 || VIPDailyRewardDust != 75 || VIPDailyRewardSC != 5 {
		t.Fatalf("unexpected VIP daily rewards: dp=%d dust=%d sc=%d", VIPDailyRewardDP, VIPDailyRewardDust, VIPDailyRewardSC)
	}
	monthlyMaxFreeAndCashbackSC := 30 * (DailyFreeBonusSC + VIPDailyRewardSC)
	var vip30Cost int
	for _, p := range VIPPasses {
		if p.Code == "vip_30d" {
			vip30Cost = p.CostSC
		}
	}
	if vip30Cost != 550 || monthlyMaxFreeAndCashbackSC >= vip30Cost {
		t.Fatalf("VIP 30d (%d SC) must exceed 30d free+cashback emission (%d SC) to prevent infinite free renewal", vip30Cost, monthlyMaxFreeAndCashbackSC)
	}
	direct := findBundleByCode("vip_30d_direct")
	if direct == nil || direct.VIPDays != 30 || direct.BonusSC != 150 || direct.PriceBRLCents != 2490 || direct.PriceUSDCents != 499 {
		t.Fatalf("unexpected DirectVIPBundle: %+v", direct)
	}
}
