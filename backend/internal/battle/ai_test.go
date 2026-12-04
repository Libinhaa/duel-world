package battle

import "testing"

func TestPlayerAI_DoesNotWasteDarkHoleWhenWinning(t *testing.T) {
	st := &ManualDuelState{
		Turn:          3,
		Phase:         "MAIN1",
		CanAttackTurn: true,
		PlayerLP:      8000,
		OpponentLP:    2000,
		Hand: []ManualCard{
			{Name: "Dark Hole", CardType: "Spell Card"},
		},
		PlayerField: []ManualCard{
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
		},
		OpponentField: []ManualCard{},
	}
	dec := ChoosePlayerAIMove(st)
	if dec.Action.Action != "attack" {
		t.Fatalf("expected AI to attack directly for lethal instead of playing Dark Hole, got %+v (%s)", dec.Action, dec.Reason)
	}
}

func TestPlayerAI_UsesDarkHoleWhenOutmatched(t *testing.T) {
	st := &ManualDuelState{
		Turn:          3,
		Phase:         "MAIN1",
		CanAttackTurn: true,
		PlayerLP:      8000,
		OpponentLP:    8000,
		Hand: []ManualCard{
			{Name: "Dark Hole", CardType: "Spell Card"},
		},
		PlayerField: []ManualCard{},
		OpponentField: []ManualCard{
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
		},
	}
	dec := ChoosePlayerAIMove(st)
	if dec.Action.Action != "play_card" || dec.Action.HandIndex != 0 {
		t.Fatalf("expected AI to play Dark Hole when outmatched, got %+v", dec.Action)
	}
}

func TestPlayerAI_SetsDefWallWhenOutmatched(t *testing.T) {
	st := &ManualDuelState{
		Turn:          2,
		Phase:         "MAIN1",
		CanAttackTurn: true,
		PlayerLP:      8000,
		OpponentLP:    8000,
		Hand: []ManualCard{
			{Name: "Giant Soldier of Stone", CardType: "Normal Monster", Level: 3, ATK: 1300, DEF: 2000},
		},
		OpponentField: []ManualCard{
			{Name: "Summoned Skull", CardType: "Normal Monster", Level: 6, ATK: 2500, DEF: 1200, Position: "ATK"},
		},
	}
	dec := ChoosePlayerAIMove(st)
	if dec.Action.Action != "play_card" || dec.Action.Position != "DEF" {
		t.Fatalf("expected AI to Set Giant Soldier of Stone in DEF against 2500 ATK, got %+v", dec.Action)
	}
}

func TestPlayerAI_NeverSuicidesIntoStrongerMonster(t *testing.T) {
	st := &ManualDuelState{
		Turn:             3,
		Phase:            "MAIN1",
		CanAttackTurn:    true,
		SummonedThisTurn: true,
		PlayerLP:         8000,
		OpponentLP:       8000,
		PlayerField: []ManualCard{
			{Name: "Celtic Guardian", CardType: "Normal Monster", ATK: 1400, DEF: 1200, Position: "ATK"},
		},
		OpponentField: []ManualCard{
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
		},
	}
	dec := ChoosePlayerAIMove(st)
	if dec.Action.Action != "end_turn" {
		t.Fatalf("expected AI to end_turn instead of suiciding 1400 into 3000, got %+v (%s)", dec.Action, dec.Reason)
	}
}

func TestOpponentAI_MultiMonsterLethalAndNoSuicide(t *testing.T) {
	st := &ManualDuelState{
		Turn:         2,
		Difficulty:   "hard",
		OpponentName: "Kaiba",
		PlayerLP:     3500,
		OpponentLP:   8000,
		PlayerField: []ManualCard{
			{Name: "Celtic Guardian", CardType: "Normal Monster", ATK: 1400, DEF: 1200, Position: "ATK"},
		},
		OpponentField: []ManualCard{
			{Name: "La Jinn", CardType: "Normal Monster", ATK: 1800, DEF: 1000, Position: "ATK"},
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
		},
	}
	RunOpponentTurnAI(st)
	if st.PlayerLP != 0 {
		t.Fatalf("expected opponent AI to clear 1400 ATK and follow up for lethal (0 LP), got %d LP left", st.PlayerLP)
	}
}
