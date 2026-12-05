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
	if len(r.CardsDropped) < 3 {
		t.Fatalf("expected at least 3 guaranteed card drops, got %d", len(r.CardsDropped))
	}
}
