package battle

import "testing"

func TestExodiaDistinctPieces(t *testing.T) {
	// Duplicate pieces must NOT trigger Exodia
	dupes := []string{
		"Left Arm of the Forbidden One",
		"Left Arm of the Forbidden One",
		"Left Arm of the Forbidden One",
		"Right Arm of the Forbidden One",
		"Right Arm of the Forbidden One",
	}
	if HasAllExodiaPieces(dupes) {
		t.Fatal("duplicate Forbidden One pieces must not trigger Exodia")
	}

	// All 5 distinct pieces MUST trigger Exodia
	valid := []string{
		"Exodia the Forbidden One",
		"Right Arm of the Forbidden One",
		"Left Arm of the Forbidden One",
		"Right Leg of the Forbidden One",
		"Left Leg of the Forbidden One",
	}
	if !HasAllExodiaPieces(valid) {
		t.Fatal("all 5 distinct Exodia pieces must trigger Exodia")
	}
}
