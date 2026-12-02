package battle

import "testing"

func TestEffectivePowerAndXP(t *testing.T) {
	c := duelCard{Name: "Blue-Eyes", ATK: 3000, DEF: 2500}
	if got := effectivePower(c, "Aggressive", true); got != 3300 {
		t.Fatalf("expected 3300 aggressive ATK, got %d", got)
	}
	if got := effectivePower(c, "Control", true); got != 2750 {
		t.Fatalf("expected 2750 control power, got %d", got)
	}
	if got := xpForNextLevel(10); got != 2000 {
		t.Fatalf("expected 2000 XP for level 10, got %d", got)
	}
	if got := xpForNextLevel(100); got != 50000 {
		t.Fatalf("expected 50000 XP for soft-cap level 100, got %d", got)
	}
}
