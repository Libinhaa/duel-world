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
