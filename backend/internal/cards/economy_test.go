package cards

import (
	"math/rand"
	"testing"
)

func TestNormalizeRarityTier(t *testing.T) {
	cases := map[string]RarityTier{
		"":                             RarityCommon,
		"Common":                       RarityCommon,
		"Short Print":                  RarityCommon,
		"Rare":                         RarityRare,
		"Starfoil Rare":                RarityRare,
		"Super Rare":                   RaritySuperRare,
		"Ultra Rare":                   RarityUltraRare,
		"Gold Rare":                    RarityUltraRare,
		"Secret Rare":                  RaritySecretRare,
		"Ultimate Rare":                RaritySecretRare,
		"Prismatic Secret Rare":        RaritySecretRare,
		"Quarter Century Secret Rare":  RaritySecretRare,
	}
	for raw, want := range cases {
		if got := NormalizeRarityTier(raw); got != want {
			t.Fatalf("NormalizeRarityTier(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestCraftingNeverAllowsDisenchantArbitrage(t *testing.T) {
	tiers := []RarityTier{RarityCommon, RarityRare, RaritySuperRare, RarityUltraRare, RaritySecretRare}
	var prevCraft CraftCost
	var prevDisenchant int64

	for i, tier := range tiers {
		cc := CraftCostForRarity(tier)
		dis := DisenchantDustForRarity(tier)
		if cc.Dust <= 0 || cc.DP <= 0 {
			t.Fatalf("tier %s must require positive Dust & DP: %+v", tier, cc)
		}
		if dis <= 0 || dis*6 >= cc.Dust {
			t.Fatalf("tier %s disenchant (%d) too high relative to craft dust (%d) — risk of arbitrage", tier, dis, cc.Dust)
		}
		if cc.Essence != 0 {
			t.Fatalf("tier %s must not require Essence: %+v", tier, cc)
		}
		if i > 0 {
			if cc.Dust <= prevCraft.Dust || cc.DP <= prevCraft.DP || dis <= prevDisenchant {
				t.Fatalf("tier %s economy costs must strictly increase over previous tier", tier)
			}
		}
		prevCraft = cc
		prevDisenchant = dis
	}
}

func TestRollPackSlotRaritiesDistribution(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	const packs = 10000
	dpCounts := map[RarityTier]int{}
	scCounts := map[RarityTier]int{}

	for i := 0; i < packs; i++ {
		dpSlots := RollPackSlotRarities("dp", rng)
		scSlots := RollPackSlotRarities("sc", rng)
		// Slot 4 (index 3) is always Rare or Super Rare
		if RarityRank(dpSlots[3]) < RarityRank(RarityRare) {
			t.Fatalf("DP slot 4 must be at least Rare, got %s", dpSlots[3])
		}
		// Slot 5 (index 4) is chase slot
		dpCounts[dpSlots[4]]++
		scCounts[scSlots[4]]++
	}

	// Secret Rare in DP pack slot 5 should be ~1.2% (between 0.7% and 1.8%)
	if dpCounts[RaritySecretRare] < 70 || dpCounts[RaritySecretRare] > 180 {
		t.Fatalf("unexpected DP Secret Rare count in 10k packs: %d", dpCounts[RaritySecretRare])
	}
	// Secret Rare in SC pack slot 5 should be ~4.0% (strictly > 2x DP)
	if scCounts[RaritySecretRare] < 280 || scCounts[RaritySecretRare] > 520 {
		t.Fatalf("unexpected SC Secret Rare count in 10k packs: %d", scCounts[RaritySecretRare])
	}
	if scCounts[RaritySecretRare] <= dpCounts[RaritySecretRare]*2 {
		t.Fatalf("expected SC Secret Rare (%d) to be >2x DP (%d)",
			scCounts[RaritySecretRare], dpCounts[RaritySecretRare])
	}
	// Ultra Rare should be rarer than Super Rare in both DP and SC packs
	if dpCounts[RarityUltraRare] >= dpCounts[RaritySuperRare] {
		t.Fatalf("expected Ultra Rare (%d) < Super Rare (%d) in DP packs",
			dpCounts[RarityUltraRare], dpCounts[RaritySuperRare])
	}
	if scCounts[RarityUltraRare] <= dpCounts[RarityUltraRare]*2 {
		t.Fatalf("expected SC Ultra Rare (%d) to be >2x DP (%d)",
			scCounts[RarityUltraRare], dpCounts[RarityUltraRare])
	}
}

func TestFoilEvolutionDuplicateBurnSchedule(t *testing.T) {
	totalBurned := 0
	var prevDP int64
	for cur := 0; cur < maxFoilLevel; cur++ {
		spec := FoilEvolutionSpecFor(cur)
		if spec == nil {
			t.Fatalf("expected non-nil evolution spec for foil %d", cur)
		}
		if spec.CopiesToBurn < 1 {
			t.Fatalf("foil %d -> %d must permanently burn at least 1 duplicate copy", cur, cur+1)
		}
		if spec.MinOwned != spec.CopiesToBurn+1 {
			t.Fatalf("foil %d -> %d must require MinOwned = CopiesToBurn+1 so 1 card survives, got min=%d burn=%d",
				cur, cur+1, spec.MinOwned, spec.CopiesToBurn)
		}
		if spec.EssenceCost != 0 || spec.DPCost <= prevDP {
			t.Fatalf("foil %d -> %d DP sink must strictly increase with zero Essence", cur, cur+1)
		}
		totalBurned += spec.CopiesToBurn
		prevDP = spec.DPCost
	}
	if totalBurned != 9 {
		t.Fatalf("expected 9 total duplicate copies permanently burned to reach Ultimate Prismatic, got %d", totalBurned)
	}
	if FoilEvolutionSpecFor(maxFoilLevel) != nil {
		t.Fatal("expected nil evolution spec at max Foil 5")
	}
}

func TestPickFromRarityBucketsFallback(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	buckets := map[RarityTier][]Card{
		RarityCommon: {{ID: 1, Name: "Kuriboh", Rarity: RarityCommon}},
		RarityUltraRare: {{ID: 2, Name: "Blue-Eyes White Dragon", Rarity: RarityUltraRare}},
	}
	// Asking for Secret Rare should gracefully fall back to Ultra Rare (distance 1)
	got, ok := pickFromRarityBuckets(buckets, RaritySecretRare, rng)
	if !ok || got.ID != 2 {
		t.Fatalf("expected fallback to Ultra Rare (ID 2), got %+v (ok=%v)", got, ok)
	}
	// Asking for Rare should prefer Common (distance 1 lower) before inflating to Ultra
	got2, ok2 := pickFromRarityBuckets(buckets, RarityRare, rng)
	if !ok2 || got2.ID != 1 {
		t.Fatalf("expected fallback to Common (ID 1), got %+v (ok=%v)", got2, ok2)
	}
}
