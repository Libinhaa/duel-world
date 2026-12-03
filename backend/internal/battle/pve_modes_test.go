package battle

import "testing"

func TestDifficultyAndMasteryStars(t *testing.T) {
	if NormalizeDifficulty("normal").StaminaCost != 0 {
		t.Fatal("normal should cost 0 stamina (energy cost disabled)")
	}
	if NormalizeDifficulty("hard").StaminaCost != 0 || NormalizeDifficulty("hard").RewardMult != 2.2 {
		t.Fatal("hard should cost 0 stamina and have 2.2x rewards")
	}
	if NormalizeDifficulty("shadow").StaminaCost != 0 || NormalizeDifficulty("shadow").ShadowEss != 3 {
		t.Fatal("shadow should cost 0 stamina and grant 3 Shadow Essence")
	}
	if ComputeMasteryStars(false, 8000, 3, false) != 0 {
		t.Fatal("loss must award 0 stars")
	}
	if ComputeMasteryStars(true, 2000, 8, false) != 1 {
		t.Fatal("win with <4000 LP must award 1 star")
	}
	if ComputeMasteryStars(true, 5000, 9, false) != 2 {
		t.Fatal("auto win >6 turns with >=4000 LP must award 2 stars")
	}
	if ComputeMasteryStars(true, 5000, 5, false) != 3 {
		t.Fatal("win <=6 turns with >=4000 LP must award 3 stars")
	}
	if ComputeMasteryStars(true, 5000, 10, true) != 3 {
		t.Fatal("manual win with >=4000 LP must award 3 stars")
	}
}

func TestAllSixPuzzlesBuildable(t *testing.T) {
	for _, p := range catalogPuzzles {
		st, err := BuildPuzzleState("acct-test", p.ID)
		if err != nil {
			t.Fatalf("puzzle %s failed to build: %v", p.ID, err)
		}
		if st.OpponentLP <= 0 || len(st.Hand) == 0 || !st.CanAttackTurn {
			t.Fatalf("puzzle %s invalid initial state: lp=%d hand=%d canAttack=%v", p.ID, st.OpponentLP, len(st.Hand), st.CanAttackTurn)
		}
	}
	if TowerFloorOpponent(5) != "Pegasus (Tower Guardian)" {
		t.Fatalf("unexpected F5 boss: %s", TowerFloorOpponent(5))
	}
}
