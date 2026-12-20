package tournament

import "testing"

func TestValidateCreateRequest(t *testing.T) {
	if _, _, _, err := validateCreateRequest(CreateTournamentRequest{Name: "ab", MaxPlayers: 4}); err == nil {
		t.Fatalf("expected error for short name")
	}
	if _, _, _, err := validateCreateRequest(CreateTournamentRequest{Name: "Cup", MaxPlayers: 6}); err == nil {
		t.Fatalf("expected error for invalid max players")
	}
	if _, _, _, err := validateCreateRequest(CreateTournamentRequest{Name: "Cup", MaxPlayers: 4, EntryFeeDP: 9999}); err == nil {
		t.Fatalf("expected error for excessive fee")
	}
	name, maxP, fee, err := validateCreateRequest(CreateTournamentRequest{Name: " Kingdom Cup ", MaxPlayers: 8, EntryFeeDP: 200})
	if err != nil || name != "Kingdom Cup" || maxP != 8 || fee != 200 {
		t.Fatalf("unexpected result: name=%q maxP=%d fee=%d err=%v", name, maxP, fee, err)
	}
}

func TestCalculatePrizes(t *testing.T) {
	champ, runner := calculatePrizes(1000)
	if champ != 700 || runner != 300 {
		t.Fatalf("expected 700/300 split, got %d/%d", champ, runner)
	}
	champ, runner = calculatePrizes(0)
	if champ != 0 || runner != 0 {
		t.Fatalf("expected 0/0 split, got %d/%d", champ, runner)
	}
}
