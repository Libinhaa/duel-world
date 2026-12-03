package battle

import "testing"

func TestSeason1LOBEffects(t *testing.T) {
	st := &ManualDuelState{
		Turn:       2,
		PlayerLP:   8000,
		OpponentLP: 8000,
		PlayerGY: []ManualCard{
			{Name: "Dark Magician", CardType: "Normal Monster", ATK: 2500, Race: "Spellcaster", Attribute: "DARK"},
		},
		OpponentField: []ManualCard{
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
			{Name: "Kuriboh", CardType: "Effect Monster", ATK: 300, DEF: 200, Position: "ATK"},
		},
	}

	// LOB: Monster Reborn revives Dark Magician from GY
	st.ResolveSpellEffect(ManualCard{Name: "Monster Reborn", CardType: "Spell Card"})
	if len(st.PlayerField) != 1 || st.PlayerField[0].Name != "Dark Magician" {
		t.Fatalf("Monster Reborn failed to revive Dark Magician: %+v", st.PlayerField)
	}

	// LOB: Yami Field Spell boosts Spellcaster by +200 ATK
	st.ResolveSpellEffect(ManualCard{Name: "Yami", CardType: "Spell Card"})
	if st.PlayerFieldSpell == nil || st.PlayerFieldSpell.Name != "Yami" {
		t.Fatalf("Yami did not occupy Field Spell Zone")
	}
	if atk := st.computeMonsterEffectiveATK(st.PlayerField[0], true); atk != 2700 {
		t.Fatalf("expected Dark Magician ATK 2700 under Yami, got %d", atk)
	}

	// LOB: Fissure destroys ONLY lowest-ATK opponent monster (Kuriboh 300), leaving BEWD intact
	st.ResolveSpellEffect(ManualCard{Name: "Fissure", CardType: "Spell Card"})
	if len(st.OpponentField) != 1 || st.OpponentField[0].Name != "Blue-Eyes White Dragon" {
		t.Fatalf("Fissure should destroy only lowest-ATK monster, got: %+v", st.OpponentField)
	}

	// LOB: Man-Eater Bug FLIP destroys opponent's BEWD
	st.TriggerFlipEffect(ManualCard{Name: "Man-Eater Bug", CardType: "Flip Effect Monster"})
	if len(st.OpponentField) != 0 {
		t.Fatalf("Man-Eater Bug FLIP should destroy BEWD, remaining: %d", len(st.OpponentField))
	}

	// LOB: Swords of Revealing Light sets 3-turn stall
	st.ResolveSpellEffect(ManualCard{Name: "Swords of Revealing Light", CardType: "Spell Card"})
	if st.SwordsTurnsLeft != 3 {
		t.Fatalf("expected SwordsTurnsLeft=3, got %d", st.SwordsTurnsLeft)
	}
}

func TestSeason1MRD_SRL_PSV_LON_IOCEffects(t *testing.T) {
	// MRD Mirror Force destroys ATK monsters and spares DEF monsters
	st := &ManualDuelState{
		Turn:       3,
		PlayerLP:   8000,
		OpponentLP: 8000,
		PlayerTraps: []ManualCard{
			{Name: "Mirror Force", CardType: "Trap Card", SummonedOnTurn: 1},
		},
		OpponentField: []ManualCard{
			{Name: "Summoned Skull", ATK: 2500, Position: "ATK"},
			{Name: "Mystical Elf", ATK: 800, DEF: 2000, Position: "DEF"},
		},
	}
	stopped := st.ResolveTrapOnOpponentAttack(st.OpponentField[0])
	if !stopped || len(st.OpponentField) != 1 || st.OpponentField[0].Name != "Mystical Elf" {
		t.Fatalf("Mirror Force failed: stopped=%v oppField=%+v", stopped, st.OpponentField)
	}

	// PSV Jinzo locks Traps!
	st.PlayerField = []ManualCard{{Name: "Jinzo", CardType: "Effect Monster", ATK: 2400}}
	st.PlayerTraps = []ManualCard{{Name: "Magic Cylinder", CardType: "Trap Card", SummonedOnTurn: 1}}
	if st.ResolveTrapOnOpponentAttack(ManualCard{Name: "BEWD", ATK: 3000}) {
		t.Fatal("Jinzo must prevent Trap activation!")
	}

	// LON Magic Cylinder reflects exact ATK damage when Jinzo is absent
	st.PlayerField = nil
	if !st.ResolveTrapOnOpponentAttack(ManualCard{Name: "BEWD", ATK: 3000}) {
		t.Fatal("Magic Cylinder should negate attack")
	}
	if st.OpponentLP != 5000 {
		t.Fatalf("expected OpponentLP=5000 after Magic Cylinder, got %d", st.OpponentLP)
	}

	// IOC Black Luster Soldier - Envoy of the Beginning Special Summon + Banish Ignition
	st.PlayerGY = []ManualCard{
		{Name: "Shining Angel", Attribute: "LIGHT", ATK: 1400},
		{Name: "Mystic Tomato", Attribute: "DARK", ATK: 1400},
	}
	bls := ManualCard{Name: "Black Luster Soldier - Envoy of the Beginning", CardType: "Effect Monster", ATK: 3000, Level: 8}
	okSS, _ := st.TrySpecialSummonFromHand(bls)
	if !okSS || st.PlayerBanished != 2 {
		t.Fatalf("BLS Special Summon failed: ok=%v banished=%d", okSS, st.PlayerBanished)
	}
	st.PlayerField = append(st.PlayerField, bls)
	if st.MaxAttacksPerTurn(bls) != 2 {
		t.Fatal("BLS should allow 2 attacks per turn")
	}
	st.Phase = "MAIN1"
	if err := st.ActivateMonsterIgnitionEffect(0); err != nil {
		t.Fatalf("BLS banish ignition failed: %v", err)
	}
	if st.OpponentBanished != 1 || len(st.OpponentField) != 0 {
		t.Fatalf("BLS ignition should banish Mystical Elf, oppBanished=%d", st.OpponentBanished)
	}

	// MRD Kuriboh Hand Trap blocks battle damage
	st.Hand = []ManualCard{{Name: "Kuriboh", CardType: "Effect Monster"}}
	if !st.TryKuribohHandTrap(2500) || len(st.Hand) != 0 {
		t.Fatal("Kuriboh should discard from hand and negate battle damage")
	}

	// Generic official card-text parser (LP gain & burn)
	st.ResolveSpellEffect(ManualCard{Name: "Custom Heal Spell", CardType: "Spell Card", Desc: "Increase your Life Points by 1200 points."})
	if st.PlayerLP != 9200 {
		t.Fatalf("expected text-parsed heal to 9200 LP, got %d", st.PlayerLP)
	}
}
