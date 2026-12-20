package battle

import (
	"fmt"
	"strings"
	"testing"

	"github.com/duelworld/backend/internal/cards"
)

func TestAuditAllNPCDecksAgainstSeason1Rules(t *testing.T) {
	unlocked := map[string]bool{"LOB": true, "MRD": true, "SRL": true, "PSV": true, "LON": true, "IOC": true}
	var count int
	for _, d := range AnimeDuelistCatalog {
		isUnlocked, _ := EvaluateDuelistUnlock(d, unlocked)
		if !isUnlocked {
			continue
		}
		count++
		counts := map[string]int{}
		for _, cn := range d.Deck {
			k := strings.ToLower(strings.TrimSpace(cn))
			counts[k]++
		}
		for k, qty := range counts {
			status := cards.EffectiveBanStatus(1, k, "Unlimited")
			limit := cards.MaxCopiesForStatus(status)
			if qty > limit {
				t.Errorf("VIOLATION %s: %q x%d > Season 1 limit %d (%s)", d.Name, k, qty, limit, status)
			}
		}
		for _, ed := range d.RequiredEditions {
			if !unlocked[ed] {
				t.Errorf("EDITION LOCKED %s: requires locked edition %s", d.Name, ed)
			}
		}
		if len(d.Deck) != 40 {
			t.Errorf("SIZE %s: expected 40 cards, got %d", d.Name, len(d.Deck))
		}
		t.Logf("%2d. %-26s T%d Lv.%2d | %2d cards | %s | Ace: %s",
			count, d.Name, d.Tier, d.UnlockLevel, len(d.Deck), strings.Join(d.RequiredEditions, ","), d.AceCard)
	}
	fmt.Printf("Total unlocked Season 1 NPCs audited: %d\n", count)
}
