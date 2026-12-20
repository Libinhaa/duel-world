package cards

import "testing"

func TestAllStarterDecksLegalInSeason1(t *testing.T) {
	if len(StarterDeckCatalog) == 0 {
		t.Fatal("StarterDeckCatalog is empty")
	}
	for _, deck := range StarterDeckCatalog {
		counts := make(map[string]int, len(deck.CardNames))
		for _, name := range deck.CardNames {
			counts[name]++
		}
		for name, qty := range counts {
			// Simulate modern TCG marking iconic cards as Forbidden in DB
			status := EffectiveBanStatus(1, name, "Forbidden")
			limit := MaxCopiesForStatus(status)
			if qty > limit {
				t.Errorf("Starter Deck %s: card %q has %d copies, but Season 1 limit is %d (status=%s)",
					deck.Code, name, qty, limit, status)
			}
		}
	}
}

func TestSeason2BansPowerStaples(t *testing.T) {
	cases := []struct {
		card string
		want string
	}{
		{"Pot of Greed", "Forbidden"},
		{"Graceful Charity", "Forbidden"},
		{"Change of Heart", "Forbidden"},
		{"Chaos Emperor Dragon - Envoy of the End", "Forbidden"},
		{"Monster Reborn", "Limited"},
		{"Cyber Dragon", "Semi-Limited"},
	}
	for _, tc := range cases {
		got := EffectiveBanStatus(2, tc.card, "Unlimited")
		if got != tc.want {
			t.Errorf("Season 2 %q: got %s, want %s", tc.card, got, tc.want)
		}
	}
}
