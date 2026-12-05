package battle

import (
	"context"
	"strings"
	"testing"
)

func TestAnimeDuelistCatalogIntegrity(t *testing.T) {
	if len(AnimeDuelistCatalog) < 60 {
		t.Fatalf("expected 60+ anime duelists in catalog, got %d", len(AnimeDuelistCatalog))
	}
	seen := map[string]bool{}
	for _, d := range AnimeDuelistCatalog {
		if d.ID == "" || d.Name == "" || d.Era == "" || d.AceCard == "" {
			t.Fatalf("incomplete duelist metadata: %+v", d)
		}
		if seen[d.ID] {
			t.Fatalf("duplicate duelist id: %s", d.ID)
		}
		seen[d.ID] = true
		if len(d.RequiredEditions) == 0 {
			t.Fatalf("duelist %s has no required editions", d.ID)
		}
		if len(d.Deck) < 4 {
			t.Fatalf("duelist %s has too few signature cards (%d)", d.ID, len(d.Deck))
		}
		if d.Tier < 1 || d.Tier > 5 {
			t.Fatalf("duelist %s has invalid tier %d", d.ID, d.Tier)
		}
		if d.UnlockLevel < 1 {
			t.Fatalf("duelist %s has invalid unlock level %d", d.ID, d.UnlockLevel)
		}
	}
}

func TestAllAnimeDuelistDecksObeyTCGCopyLimits(t *testing.T) {
	for _, d := range AnimeDuelistCatalog {
		counts := map[string]int{}
		for _, cardName := range d.Deck {
			key := strings.ToLower(strings.TrimSpace(cardName))
			counts[key]++
			limit := MaxAllowedCopies(cardName)
			if counts[key] > limit {
				t.Fatalf("duelist %s violates TCG copy limit for %q: has %d copies (max allowed: %d)", d.Name, cardName, counts[key], limit)
			}
		}
	}

	// Regression checks for previously audited decks
	solomon, ok := GetAnimeDuelistByID("solomon-muto")
	if !ok {
		t.Fatal("solomon-muto missing from catalog")
	}
	elfCount := 0
	for _, c := range solomon.Deck {
		if c == "Mystical Elf" {
			elfCount++
		}
	}
	if elfCount > 3 || elfCount == 0 {
		t.Fatalf("expected Solomon Muto to have 1-3 Mystical Elf copies, got %d", elfCount)
	}
	if !HasAllExodiaPieces(solomon.Deck) {
		t.Fatal("expected Solomon Muto's deck to contain all 5 distinct Exodia pieces")
	}

	espa, ok := GetAnimeDuelistByID("espa-roba")
	if !ok {
		t.Fatal("espa-roba missing from catalog")
	}
	jinzoCount := 0
	for _, c := range espa.Deck {
		if c == "Jinzo" {
			jinzoCount++
		}
	}
	if jinzoCount != 1 {
		t.Fatalf("expected Espa Roba to have exactly 1 Limited Jinzo, got %d", jinzoCount)
	}
}

func TestAnimeDuelistsOrderedByAscendingDifficultyAndLevel(t *testing.T) {
	svc := NewService(nil)
	duelists, unlockedCount, _, _, err := svc.ListAnimeDuelists(context.Background(), "")
	if err != nil {
		t.Fatalf("ListAnimeDuelists failed: %v", err)
	}
	if unlockedCount != 26 {
		t.Fatalf("expected 26 unlocked 1.0 duelists, got %d", unlockedCount)
	}

	// First 26 must all be unlocked and monotonically non-decreasing in Tier and UnlockLevel
	for i := 0; i < unlockedCount; i++ {
		if !duelists[i].Unlocked {
			t.Fatalf("index %d (%s) should be unlocked in 1.0", i, duelists[i].Name)
		}
		if i > 0 {
			prev, cur := duelists[i-1], duelists[i]
			if cur.Tier < prev.Tier {
				t.Fatalf("unlocked duelists not sorted by ascending Tier: %s (Tier %d) before %s (Tier %d)", prev.Name, prev.Tier, cur.Name, cur.Tier)
			}
			if cur.UnlockLevel < prev.UnlockLevel {
				t.Fatalf("unlocked duelists not sorted by ascending UnlockLevel: %s (Lv.%d) before %s (Lv.%d)", prev.Name, prev.UnlockLevel, cur.Name, cur.UnlockLevel)
			}
		}
	}

	// Remaining 37 locked duelists must also be monotonically non-decreasing in Tier and UnlockLevel
	for i := unlockedCount; i < len(duelists); i++ {
		if duelists[i].Unlocked {
			t.Fatalf("index %d (%s) should be locked in 1.0", i, duelists[i].Name)
		}
		if i > unlockedCount {
			prev, cur := duelists[i-1], duelists[i]
			if cur.Tier < prev.Tier {
				t.Fatalf("locked duelists not sorted by ascending Tier: %s (Tier %d) before %s (Tier %d)", prev.Name, prev.Tier, cur.Name, cur.Tier)
			}
			if cur.UnlockLevel < prev.UnlockLevel {
				t.Fatalf("locked duelists not sorted by ascending UnlockLevel: %s (Lv.%d) before %s (Lv.%d)", prev.Name, prev.UnlockLevel, cur.Name, cur.UnlockLevel)
			}
		}
	}
}

func TestAnimeDuelistsVersion1UnlockAndLevelGating(t *testing.T) {
	svc := NewService(nil) // Uses default 1.0 launch editions: LOB, MRD, SRL, PSV, LON, IOC & player level 1
	duelists, unlockedCount, editions, playerLvl, err := svc.ListAnimeDuelists(context.Background(), "")
	if err != nil {
		t.Fatalf("ListAnimeDuelists failed: %v", err)
	}
	if playerLvl != 1 {
		t.Fatalf("expected default player level 1, got %d", playerLvl)
	}
	if len(editions) != 6 {
		t.Fatalf("expected 6 unlocked 1.0 editions, got %v", editions)
	}
	if unlockedCount != 26 {
		t.Fatalf("expected exactly 26 unlocked DM 1.0 duelists, got %d", unlockedCount)
	}

	byID := map[string]AnimeDuelist{}
	for _, d := range duelists {
		byID[d.ID] = d
	}

	// Must be edition-unlocked in 1.0
	for _, id := range []string{"mokuba-kaiba", "solomon-muto", "yami-yugi", "seto-kaiba", "joey-wheeler", "maximillion-pegasus", "mai-valentine", "weevil-underwood", "paradox-brothers", "bandit-keith", "espa-roba", "yami-bakura", "lumis-umbra"} {
		if !byID[id].Unlocked {
			t.Fatalf("expected %s to be unlocked in 1.0 (missing: %v)", id, byID[id].MissingEditions)
		}
	}

	// Level gating at Lv. 1: Mokuba (Lv. 1) is playable, Solomon (Lv. 20) & Yami Yugi (Lv. 60) are level-locked
	if !byID["mokuba-kaiba"].LevelUnlocked || !byID["mokuba-kaiba"].CanDuel {
		t.Fatalf("expected Mokuba Kaiba (Lv.1) to be playable at Lv.1: %+v", byID["mokuba-kaiba"])
	}
	if byID["solomon-muto"].LevelUnlocked || byID["solomon-muto"].CanDuel {
		t.Fatalf("expected Solomon Muto (Lv.20) to be level-locked at Lv.1: %+v", byID["solomon-muto"])
	}
	if byID["yami-yugi"].LevelUnlocked || byID["yami-yugi"].CanDuel {
		t.Fatalf("expected Yami Yugi (Lv.60) to be level-locked at Lv.1: %+v", byID["yami-yugi"])
	}

	// Must be locked in 1.0 (post-1.0 DM & GX/5D's/ZEXAL/ARC-V/VRAINS)
	for _, id := range []string{"marik-ishtar", "yami-marik", "dartz", "jaden-yuki", "zane-truesdale", "yusei-fudo", "yuma-tsukumo", "yuya-sakaki", "playmaker"} {
		if byID[id].Unlocked || byID[id].CanDuel {
			t.Fatalf("expected %s to be LOCKED in 1.0", id)
		}
		if len(byID[id].MissingEditions) == 0 {
			t.Fatalf("expected %s to report missing editions", id)
		}
	}

	// Attempting to load a locked duelist's deck must fail with clear lock error
	jaden, _ := GetAnimeDuelistByID("jaden-yuki")
	if _, err := svc.LoadAnimeDuelistDeck(context.Background(), jaden); err == nil || !strings.Contains(err.Error(), "locked in Version 1.0") {
		t.Fatalf("expected locked error for Jaden Yuki in 1.0, got: %v", err)
	}

	// Dynamic future unlock: once TLM unlocks, Jaden unlocks while Zane (CRV) stays locked
	withTLM := map[string]bool{"LOB": true, "MRD": true, "SRL": true, "PSV": true, "LON": true, "IOC": true, "TLM": true}
	if ok, _ := EvaluateDuelistUnlock(*jaden, withTLM); !ok {
		t.Fatal("expected Jaden Yuki to unlock automatically when TLM is unlocked")
	}
	zane, _ := GetAnimeDuelistByID("zane-truesdale")
	if ok, missing := EvaluateDuelistUnlock(*zane, withTLM); ok || len(missing) != 1 || missing[0] != "CRV" {
		t.Fatalf("expected Zane Truesdale to remain locked needing CRV, got ok=%v missing=%v", ok, missing)
	}
}
