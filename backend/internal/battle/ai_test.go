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
		PlayerLP:     3400,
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

func TestPlayerAI_IgnitionUsesValidActionAndRespectsPrereqs(t *testing.T) {
	st := &ManualDuelState{
		Turn:          3,
		Phase:         "MAIN1",
		CanAttackTurn: true,
		PlayerLP:      8000,
		OpponentLP:    8000,
		PlayerField: []ManualCard{
			{Name: "Black Luster Soldier - Envoy of the Beginning", CardType: "Effect Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
		},
		OpponentField: []ManualCard{
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
		},
	}
	dec := ChoosePlayerAIMove(st)
	if dec.Action.Action != "activate_effect" || dec.Action.SlotIndex != 0 {
		t.Fatalf("expected activate_effect on slot 0, got %+v (%s)", dec.Action, dec.Reason)
	}
}

func TestPlayerAI_SkipsRitualAndIllegalSameTurnPositionAndFullST(t *testing.T) {
	st := &ManualDuelState{
		Turn:          3,
		Phase:         "MAIN1",
		CanAttackTurn: true,
		PlayerLP:      8000,
		OpponentLP:    8000,
		Hand: []ManualCard{
			{Name: "Relinquished", CardType: "Ritual Effect Monster", Level: 1, ATK: 0, DEF: 0},
			{Name: "Trap Hole", CardType: "Trap Card"},
		},
		PlayerField: []ManualCard{
			{Name: "Giant Soldier of Stone", CardType: "Normal Monster", ATK: 1300, DEF: 2000, Position: "DEF", SummonedOnTurn: 3},
		},
		PlayerTraps:      []ManualCard{{Name: "Mirror Force"}, {Name: "Waboku"}, {Name: "Sakuretsu Armor"}},
		PlayerContinuous: []ManualCard{{Name: "Axe of Despair"}, {Name: "United We Stand"}},
		OpponentField:    []ManualCard{},
	}
	dec := ChoosePlayerAIMove(st)
	if dec.Action.Action != "end_turn" {
		t.Fatalf("expected end_turn (must skip Ritual summon, full 5/5 S/T trap set, and same-turn DEF->ATK switch), got %+v (%s)", dec.Action, dec.Reason)
	}
}

func TestIgnitionErrorDoesNotLockOutMonsterForTurn(t *testing.T) {
	st := &ManualDuelState{
		Turn:     2,
		Phase:    "MAIN1",
		PlayerLP: 8000,
		PlayerField: []ManualCard{
			{Name: "Levia-Dragon - Daedalus", CardType: "Effect Monster", ATK: 2600, DEF: 1500, Position: "ATK"},
			{Name: "Kuriboh", CardType: "Effect Monster", ATK: 300, DEF: 200, Position: "DEF"},
		},
		OpponentField: []ManualCard{
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
		},
	}
	// Fails because Umi is not active yet — must NOT set UsedEffectTurn!
	if err := st.ActivateMonsterIgnitionEffect(0); err == nil {
		t.Fatal("expected Daedalus without Umi to return an error")
	}
	if st.PlayerField[0].UsedEffectTurn == st.Turn {
		t.Fatal("failed ignition prerequisite must NOT mark UsedEffectTurn for the rest of the turn")
	}
	// Now activate Umi and retry — must succeed and send Kuriboh to PlayerGY!
	st.PlayerFieldSpell = &ManualCard{Name: "Umi", CardType: "Spell Card"}
	if err := st.ActivateMonsterIgnitionEffect(0); err != nil {
		t.Fatalf("expected Daedalus to succeed after Umi is active, got %v", err)
	}
	if len(st.PlayerField) != 1 || len(st.OpponentField) != 0 {
		t.Fatalf("expected only Daedalus left on field, got player=%d opp=%d", len(st.PlayerField), len(st.OpponentField))
	}
	if st.PlayerGYCount != 2 { // Umi + Kuriboh
		t.Fatalf("expected Umi + Kuriboh (2 cards) in PlayerGY, got %d", st.PlayerGYCount)
	}
}

func TestCannonSoldierSafeWhenSlotIndex1(t *testing.T) {
	st := &ManualDuelState{
		Turn:       2,
		Phase:      "MAIN1",
		PlayerLP:   8000,
		OpponentLP: 1000,
		PlayerField: []ManualCard{
			{Name: "Kuriboh", CardType: "Effect Monster", ATK: 300, DEF: 200, Position: "DEF"},
			{Name: "Cannon Soldier", CardType: "Effect Monster", ATK: 1400, DEF: 1300, Position: "ATK"},
		},
	}
	if err := st.ActivateMonsterIgnitionEffect(1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.OpponentLP != 500 || len(st.PlayerField) != 1 || st.PlayerField[0].Name != "Cannon Soldier" {
		t.Fatalf("unexpected state after Cannon Soldier effect: oppLP=%d field=%+v", st.OpponentLP, st.PlayerField)
	}
	if len(st.LastEvents) == 0 || st.LastEvents[0].Card != "Cannon Soldier" {
		t.Fatalf("expected event Card to be Cannon Soldier, got %+v", st.LastEvents)
	}
}

func TestOpponentAI_NeverClonesBeyondFinitePool(t *testing.T) {
	st := &ManualDuelState{
		Turn:         1,
		Difficulty:   "normal",
		OpponentName: "Solomon Muto (Grandpa)",
		PlayerLP:     8000,
		OpponentLP:   8000,
		PlayerField: []ManualCard{
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", Level: 8, ATK: 3000, DEF: 2500, Position: "ATK"},
		},
		npcPool: []ManualCard{
			{Name: "Mystical Elf", CardType: "Normal Monster", Level: 4, ATK: 800, DEF: 2000},
			{Name: "Mystical Elf", CardType: "Normal Monster", Level: 4, ATK: 800, DEF: 2000},
			{Name: "Giant Soldier of Stone", CardType: "Normal Monster", Level: 3, ATK: 1300, DEF: 2000},
		},
	}

	// Simulate 6 opponent turns, destroying opponent's field each turn to verify finite pool consumption
	for turn := 0; turn < 6; turn++ {
		RunOpponentTurnAI(st)
		st.OpponentGY = append(st.OpponentGY, st.OpponentField...)
		st.OpponentField = nil
		st.OpponentGYCount = len(st.OpponentGY)
	}

	mysticalElves := 0
	for _, c := range st.OpponentGY {
		if c.Name == "Mystical Elf" {
			mysticalElves++
		}
	}
	for _, c := range st.OpponentField {
		if c.Name == "Mystical Elf" {
			mysticalElves++
		}
	}
	if mysticalElves > 2 {
		t.Fatalf("NPC cloned Mystical Elf beyond its 2 legal copies in deck: summoned %d copies", mysticalElves)
	}
	if len(st.npcPool) != 0 {
		t.Fatalf("expected finite 3-monster pool to be exhausted after 6 turns, %d remaining", len(st.npcPool))
	}
	if len(st.OpponentGY) != 3 {
		t.Fatalf("expected exactly 3 total monsters summoned from 3-card pool, got %d", len(st.OpponentGY))
	}
}
