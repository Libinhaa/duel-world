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
	}
}

func TestAnimeDuelistsVersion1UnlockGating(t *testing.T) {
	svc := NewService(nil) // Uses default 1.0 launch editions: LOB, MRD, SRL, PSV, LON, IOC
	duelists, unlockedCount, editions, err := svc.ListAnimeDuelists(context.Background())
	if err != nil {
		t.Fatalf("ListAnimeDuelists failed: %v", err)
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

	// Must be unlocked in 1.0
	for _, id := range []string{"yami-yugi", "seto-kaiba", "joey-wheeler", "maximillion-pegasus", "mai-valentine", "weevil-underwood", "paradox-brothers", "bandit-keith", "espa-roba", "yami-bakura", "lumis-umbra"} {
		if !byID[id].Unlocked {
			t.Fatalf("expected %s to be unlocked in 1.0 (missing: %v)", id, byID[id].MissingEditions)
		}
	}

	// Must be locked in 1.0 (post-1.0 DM & GX/5D's/ZEXAL/ARC-V/VRAINS)
	for _, id := range []string{"marik-ishtar", "yami-marik", "dartz", "jaden-yuki", "zane-truesdale", "yusei-fudo", "yuma-tsukumo", "yuya-sakaki", "playmaker"} {
		if byID[id].Unlocked {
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
