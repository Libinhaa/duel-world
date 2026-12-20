package social

import (
	"testing"
	"time"
)

func TestComputePresence(t *testing.T) {
	if got := computePresence(time.Now().Add(-30 * time.Second)); got != PresenceOnline {
		t.Fatalf("expected online, got %q", got)
	}
	if got := computePresence(time.Now().Add(-10 * time.Minute)); got != PresenceRecent {
		t.Fatalf("expected recent, got %q", got)
	}
	if got := computePresence(time.Now().Add(-2 * time.Hour)); got != PresenceOffline {
		t.Fatalf("expected offline, got %q", got)
	}
}

func TestParseDuelistSearchQuery(t *testing.T) {
	isID, id, _ := parseDuelistSearchQuery("#42")
	if !isID || id != 42 {
		t.Fatalf("expected #42 -> id=42, got isID=%v id=%d", isID, id)
	}
	isID, id, clean := parseDuelistSearchQuery("YamiYugi")
	if isID || id != 0 || clean != "YamiYugi" {
		t.Fatalf("expected username query, got isID=%v id=%d clean=%q", isID, id, clean)
	}
}

func TestComputeWinRate(t *testing.T) {
	if got := computeWinRate(0, 0); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
	if got := computeWinRate(7, 3); got != 70 {
		t.Fatalf("expected 70, got %d", got)
	}
}
