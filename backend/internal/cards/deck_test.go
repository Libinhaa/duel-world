package cards

import (
	"context"
	"testing"
)

func TestSaveDeckValidation(t *testing.T) {
	svc := &Service{}
	ctx := context.Background()

	// Empty name
	if _, err := svc.SaveDeck(ctx, "acct-1", "", SaveDeckRequest{Name: "", Slot: 1}); err == nil {
		t.Fatal("expected error for empty deck name")
	}
	// Invalid slot
	if _, err := svc.SaveDeck(ctx, "acct-1", "", SaveDeckRequest{Name: "Test", Slot: 9}); err == nil {
		t.Fatal("expected error for invalid slot")
	}
	// Too few main deck cards (<40)
	if _, err := svc.SaveDeck(ctx, "acct-1", "", SaveDeckRequest{
		Name: "Small Deck", Slot: 1,
		Cards: []DeckCard{{CardID: 46986414, Zone: "main", Quantity: 3}},
	}); err == nil {
		t.Fatal("expected error for <40 main deck cards")
	}
}
