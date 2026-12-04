package cards

import "testing"

func TestStarterDeckCatalog(t *testing.T) {
	if len(StarterDeckCatalog) != 4 {
		t.Fatalf("expected 4 original retail starter decks, got %d", len(StarterDeckCatalog))
	}
	for _, code := range []string{"SDY", "SDK", "SDJ", "SDP"} {
		def := FindStarterDeckDef(code)
		if def == nil {
			t.Fatalf("missing starter deck %s", code)
		}
		if len(def.CardNames) != 40 {
			t.Fatalf("starter deck %s should have 40 cards, got %d", code, len(def.CardNames))
		}
	}
	if FindStarterDeckDef("") == nil || FindStarterDeckDef("").Code != "SDY" {
		t.Fatal("empty code should default to SDY")
	}
	if FindStarterDeckDef("INVALID") != nil {
		t.Fatal("invalid code should return nil")
	}
}
