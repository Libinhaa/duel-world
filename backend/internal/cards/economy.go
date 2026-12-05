package cards

import (
	"math/rand"
	"strings"
)

// RarityTier represents the 5 canonical TCG card rarity tiers used across
// Booster Packs, Disenchanting, Tradeable Crafting, and Marketplace valuation.
type RarityTier string

const (
	RarityCommon     RarityTier = "Common"
	RarityRare       RarityTier = "Rare"
	RaritySuperRare  RarityTier = "Super Rare"
	RarityUltraRare  RarityTier = "Ultra Rare"
	RaritySecretRare RarityTier = "Secret Rare"
)

// CraftCost defines the multi-resource cost to craft a tradeable copy of a card.
type CraftCost struct {
	Rarity  RarityTier `json:"rarity"`
	Dust    int64      `json:"dust"`
	Essence int64      `json:"essence"`
	DP      int64      `json:"dp"`
}

// FoilEvolutionSpec defines the permanent card-burn + Essence + DP cost for one Foil upgrade step.
type FoilEvolutionSpec struct {
	NextFoilLevel int    `json:"next_foil_level"`
	TierName      string `json:"tier_name"`
	CopiesToBurn  int    `json:"copies_to_burn"`  // Duplicate copies permanently destroyed
	MinOwned      int    `json:"min_owned"`       // Must own at least CopiesToBurn + 1 so 1 copy survives
	EssenceCost   int64  `json:"essence_cost"`
	DPCost        int64  `json:"dp_cost"`
}

// RarityRank returns 1..5 in ascending scarcity order.
func RarityRank(r RarityTier) int {
	switch r {
	case RarityRare:
		return 2
	case RaritySuperRare:
		return 3
	case RarityUltraRare:
		return 4
	case RaritySecretRare:
		return 5
	default:
		return 1
	}
}

// NormalizeRarityTier maps raw YGOProDeck set_rarity strings into one of the 5 canonical tiers.
func NormalizeRarityTier(raw string) RarityTier {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return RarityCommon
	}
	switch {
	case strings.Contains(s, "secret"),
		strings.Contains(s, "ultimate"),
		strings.Contains(s, "ghost"),
		strings.Contains(s, "starlight"),
		strings.Contains(s, "collector"),
		strings.Contains(s, "prismatic"),
		strings.Contains(s, "quarter century"):
		return RaritySecretRare
	case strings.Contains(s, "ultra"),
		strings.Contains(s, "gold"):
		return RarityUltraRare
	case strings.Contains(s, "super"):
		return RaritySuperRare
	case strings.Contains(s, "rare"),
		strings.Contains(s, "mosaic"),
		strings.Contains(s, "shatterfoil"),
		strings.Contains(s, "starfoil"):
		return RarityRare
	default:
		return RarityCommon
	}
}

// DisenchantDustForRarity returns how much Card Dust is gained by destroying 1 copy.
// Intentionally ~8%-12% of Craft Dust to prevent crafting/disenchanting arbitrage.
func DisenchantDustForRarity(r RarityTier) int64 {
	switch r {
	case RaritySecretRare:
		return 220
	case RarityUltraRare:
		return 100
	case RaritySuperRare:
		return 40
	case RarityRare:
		return 15
	default:
		return 5
	}
}

// CraftCostForRarity returns the multi-resource cost (Dust + Shadow Essence + DP)
// required to forge 1 tradeable copy of a card of the given rarity.
// Establishes a strong economic price floor so pulled cards remain valuable on the Player Market.
func CraftCostForRarity(r RarityTier) CraftCost {
	switch r {
	case RaritySecretRare:
		return CraftCost{Rarity: RaritySecretRare, Dust: 1800, Essence: 30, DP: 5000}
	case RarityUltraRare:
		return CraftCost{Rarity: RarityUltraRare, Dust: 900, Essence: 15, DP: 2500}
	case RaritySuperRare:
		return CraftCost{Rarity: RaritySuperRare, Dust: 400, Essence: 6, DP: 1000}
	case RarityRare:
		return CraftCost{Rarity: RarityRare, Dust: 160, Essence: 2, DP: 400}
	default:
		return CraftCost{Rarity: RarityCommon, Dust: 60, Essence: 0, DP: 150}
	}
}

// FoilEvolutionSpecFor returns the duplicate-burning & currency sink required to upgrade
// a card from currentFoil -> currentFoil+1 (returns nil if already maxed at Foil 5).
func FoilEvolutionSpecFor(currentFoil int) *FoilEvolutionSpec {
	if currentFoil < 0 || currentFoil >= maxFoilLevel {
		return nil
	}
	next := currentFoil + 1
	specs := map[int]FoilEvolutionSpec{
		1: {NextFoilLevel: 1, TierName: foilTierNames[1], CopiesToBurn: 1, MinOwned: 2, EssenceCost: 5, DPCost: 250},
		2: {NextFoilLevel: 2, TierName: foilTierNames[2], CopiesToBurn: 1, MinOwned: 2, EssenceCost: 10, DPCost: 500},
		3: {NextFoilLevel: 3, TierName: foilTierNames[3], CopiesToBurn: 2, MinOwned: 3, EssenceCost: 20, DPCost: 1000},
		4: {NextFoilLevel: 4, TierName: foilTierNames[4], CopiesToBurn: 2, MinOwned: 3, EssenceCost: 35, DPCost: 2000},
		5: {NextFoilLevel: 5, TierName: foilTierNames[5], CopiesToBurn: 3, MinOwned: 4, EssenceCost: 50, DPCost: 4000},
	}
	sp := specs[next]
	return &sp
}

// RollPackSlotRarities generates 5 authentic TCG rarity slots for a booster pack.
// - Slots 1-3: Common slots (92% Common, 8% Rare upgrade)
// - Slot 4: Guaranteed Rare+ (85% Rare, 15% Super Rare)
// - Slot 5 (Chase/Foil):
//   - Standard DP Pack: 58% Rare, 25% Super Rare, 13% Ultra Rare, 4% Secret Rare
//   - Premium SC Pack:  30% Rare, 38% Super Rare, 23% Ultra Rare, 9% Secret Rare
func RollPackSlotRarities(currency string, rng *rand.Rand) [5]RarityTier {
	rollFloat := rand.Float64
	if rng != nil {
		rollFloat = rng.Float64
	}
	var slots [5]RarityTier
	for i := 0; i < 3; i++ {
		if rollFloat() < 0.08 {
			slots[i] = RarityRare
		} else {
			slots[i] = RarityCommon
		}
	}
	if rollFloat() < 0.15 {
		slots[3] = RaritySuperRare
	} else {
		slots[3] = RarityRare
	}
	r := rollFloat()
	if strings.EqualFold(currency, "sc") {
		switch {
		case r < 0.09:
			slots[4] = RaritySecretRare
		case r < 0.32:
			slots[4] = RarityUltraRare
		case r < 0.70:
			slots[4] = RaritySuperRare
		default:
			slots[4] = RarityRare
		}
	} else {
		switch {
		case r < 0.04:
			slots[4] = RaritySecretRare
		case r < 0.17:
			slots[4] = RarityUltraRare
		case r < 0.42:
			slots[4] = RaritySuperRare
		default:
			slots[4] = RarityRare
		}
	}
	return slots
}

// pickFromRarityBuckets selects a card from the desired rarity bucket, falling back gracefully
// to the closest available tier if a set/filter lacks cards in that exact bucket.
func pickFromRarityBuckets(buckets map[RarityTier][]Card, desired RarityTier, rng *rand.Rand) (Card, bool) {
	order := []RarityTier{RarityCommon, RarityRare, RaritySuperRare, RarityUltraRare, RaritySecretRare}
	startIdx := RarityRank(desired) - 1
	if startIdx < 0 || startIdx >= len(order) {
		startIdx = 0
	}
	pick := func(list []Card) Card {
		if rng != nil {
			return list[rng.Intn(len(list))]
		}
		return list[rand.Intn(len(list))]
	}
	if list := buckets[order[startIdx]]; len(list) > 0 {
		return pick(list), true
	}
	// Search outward by distance (preferring slightly lower rarity first so scarcity isn't inflated)
	for dist := 1; dist < len(order); dist++ {
		if lo := startIdx - dist; lo >= 0 {
			if list := buckets[order[lo]]; len(list) > 0 {
				return pick(list), true
			}
		}
		if hi := startIdx + dist; hi < len(order) {
			if list := buckets[order[hi]]; len(list) > 0 {
				return pick(list), true
			}
		}
	}
	return Card{}, false
}
