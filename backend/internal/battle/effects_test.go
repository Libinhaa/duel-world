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
	stopped := st.ResolveTrapOnOpponentAttack(st.OpponentField[0], 0)
	if !stopped || len(st.OpponentField) != 1 || st.OpponentField[0].Name != "Mystical Elf" {
		t.Fatalf("Mirror Force failed: stopped=%v oppField=%+v", stopped, st.OpponentField)
	}

	// PSV Jinzo locks Traps!
	st.PlayerField = []ManualCard{{Name: "Jinzo", CardType: "Effect Monster", ATK: 2400}}
	st.PlayerTraps = []ManualCard{{Name: "Magic Cylinder", CardType: "Trap Card", SummonedOnTurn: 1}}
	if st.ResolveTrapOnOpponentAttack(ManualCard{Name: "BEWD", ATK: 3000}, 0) {
		t.Fatal("Jinzo must prevent Trap activation!")
	}

	// LON Magic Cylinder reflects exact ATK damage when Jinzo is absent
	st.PlayerField = nil
	if !st.ResolveTrapOnOpponentAttack(ManualCard{Name: "BEWD", ATK: 3000}, 0) {
		t.Fatal("Magic Cylinder should negate attack")
	}
	if st.OpponentLP != 5000 {
		t.Fatalf("expected OpponentLP=5000 after Magic Cylinder, got %d", st.OpponentLP)
	}

	// Distinct Trap Tests:
	// 1. LOB Trap Hole triggers on Summon (ATK >= 1000), NOT on attack
	st.OpponentField = []ManualCard{{Name: "La Jinn", ATK: 1800, Position: "ATK"}}
	st.PlayerTraps = []ManualCard{{Name: "Trap Hole", CardType: "Trap Card", SummonedOnTurn: 1}}
	if !st.ResolveTrapOnOpponentSummon(0) || len(st.OpponentField) != 0 {
		t.Fatal("Trap Hole should destroy 1800 ATK monster on Summon")
	}

	// 2. PSV Mirror Wall halves attacker's ATK and lets battle continue (stopped == false)
	st.OpponentField = []ManualCard{{Name: "Summoned Skull", ATK: 2500, Position: "ATK"}}
	st.PlayerTraps = []ManualCard{{Name: "Mirror Wall", CardType: "Trap Card", SummonedOnTurn: 1}}
	if st.ResolveTrapOnOpponentAttack(st.OpponentField[0], 0) {
		t.Fatal("Mirror Wall should not stop battle; it halves ATK")
	}
	if st.OpponentField[0].ATK != 1250 {
		t.Fatalf("expected Mirror Wall to halve ATK to 1250, got %d", st.OpponentField[0].ATK)
	}

	// 3. PSV Enchanted Javelin heals LP equal to attacker ATK (battle continues)
	st.PlayerLP = 4000
	st.PlayerTraps = []ManualCard{{Name: "Enchanted Javelin", CardType: "Trap Card", SummonedOnTurn: 1}}
	if st.ResolveTrapOnOpponentAttack(st.OpponentField[0], 0) {
		t.Fatal("Enchanted Javelin should heal LP, not negate attack")
	}
	if st.PlayerLP != 5250 {
		t.Fatalf("expected PlayerLP=5250 after Enchanted Javelin, got %d", st.PlayerLP)
	}

	// 4. Manual activation of Jar of Greed on player's own turn draws 1 card
	st.pDeck = []ManualCard{{Name: "Kuriboh", ATK: 300}}
	st.PlayerTraps = []ManualCard{{Name: "Jar of Greed", CardType: "Trap Card", SummonedOnTurn: 1}}
	if err := st.ActivateSetTrapManually(0); err != nil {
		t.Fatalf("ActivateSetTrapManually(Jar of Greed) failed: %v", err)
	}
	if len(st.Hand) != 1 || st.Hand[0].Name != "Kuriboh" {
		t.Fatalf("Jar of Greed should draw 1 card, hand=%+v", st.Hand)
	}
	st.Hand = nil
	st.OpponentField = []ManualCard{{Name: "Mystical Elf", ATK: 800, DEF: 2000, Position: "DEF"}}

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
	st.PlayerLP = 8000
	st.ResolveSpellEffect(ManualCard{Name: "Custom Heal Spell", CardType: "Spell Card", Desc: "Increase your Life Points by 1200 points."})
	if st.PlayerLP != 9200 {
		t.Fatalf("expected text-parsed heal to 9200 LP, got %d", st.PlayerLP)
	}
}

func TestStarterDeckAuthenticSpellEffects(t *testing.T) {
	st := &ManualDuelState{
		Turn:       2,
		PlayerLP:   8000,
		OpponentLP: 8000,
		OpponentField: []ManualCard{
			{Name: "Blue-Eyes White Dragon", CardType: "Normal Monster", ATK: 3000, DEF: 2500, Position: "ATK"},
		},
	}

	// 1. De-Spell must NEVER destroy an opponent's Monster!
	st.ResolveSpellEffect(ManualCard{Name: "De-Spell", CardType: "Spell Card", Desc: "Target 1 face-up Spell on the field; destroy that target."})
	if len(st.OpponentField) != 1 {
		t.Fatalf("De-Spell must NOT destroy monsters, opponent field len = %d", len(st.OpponentField))
	}

	// 2. Block Attack switches ATK -> DEF
	st.ResolveSpellEffect(ManualCard{Name: "Block Attack", CardType: "Spell Card"})
	if st.OpponentField[0].Position != "DEF" {
		t.Fatalf("Block Attack should switch Blue-Eyes to DEF, got %s", st.OpponentField[0].Position)
	}

	// 3. Stop Defense switches DEF -> ATK
	st.ResolveSpellEffect(ManualCard{Name: "Stop Defense", CardType: "Spell Card"})
	if st.OpponentField[0].Position != "ATK" {
		t.Fatalf("Stop Defense should switch Blue-Eyes to ATK, got %s", st.OpponentField[0].Position)
	}

	// 4. Shield & Sword swaps ATK and DEF
	st.ResolveSpellEffect(ManualCard{Name: "Shield & Sword", CardType: "Spell Card"})
	if st.OpponentField[0].ATK != 2500 || st.OpponentField[0].DEF != 3000 {
		t.Fatalf("Shield & Sword should swap 3000/2500 -> 2500/3000, got %d/%d", st.OpponentField[0].ATK, st.OpponentField[0].DEF)
	}

	// 5. Scapegoat summons 4 Sheep Tokens (0/0 DEF)
	st.ResolveSpellEffect(ManualCard{Name: "Scapegoat", CardType: "Quick-Play Spell Card"})
	if len(st.PlayerField) != 4 || st.PlayerField[0].Name != "Sheep Token" || st.PlayerField[0].Position != "DEF" {
		t.Fatalf("Scapegoat should summon 4 DEF Sheep Tokens, got %d", len(st.PlayerField))
	}

	// 6. Toon World pays 1000 LP and goes to Continuous S/T Zone (not Field Spell Zone)
	st.ResolveSpellEffect(ManualCard{Name: "Toon World", CardType: "Continuous Spell Card"})
	if st.PlayerLP != 7000 || st.PlayerFieldSpell != nil || len(st.PlayerContinuous) != 1 {
		t.Fatalf("Toon World should cost 1000 LP and be Continuous Spell (LP=%d, cont=%d)", st.PlayerLP, len(st.PlayerContinuous))
	}
}
