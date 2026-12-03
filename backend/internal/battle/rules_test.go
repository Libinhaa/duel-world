package battle

import "testing"

func TestOfficialTributeRules(t *testing.T) {
	if RequiredTributes(4) != 0 {
		t.Fatal("Lv 4 should require 0 tributes")
	}
	if RequiredTributes(5) != 1 || RequiredTributes(6) != 1 {
		t.Fatal("Lv 5-6 should require 1 tribute")
	}
	if RequiredTributes(7) != 2 || RequiredTributes(8) != 2 {
		t.Fatal("Lv 7+ should require 2 tributes")
	}
}

func TestOfficialBattleCalculation(t *testing.T) {
	// ATK vs ATK win: exact difference
	o1 := ResolveOfficialBattle(2500, 1800, 1200, "ATK")
	if !o1.DefenderDestroyed || o1.AttackerDestroyed || o1.DefenderDamage != 700 || o1.AttackerDamage != 0 {
		t.Fatalf("unexpected ATK>ATK outcome: %+v", o1)
	}
	// ATK vs ATK tie: Double KO, 0 damage
	o2 := ResolveOfficialBattle(2000, 2000, 1500, "ATK")
	if !o2.AttackerDestroyed || !o2.DefenderDestroyed || o2.AttackerDamage != 0 || o2.DefenderDamage != 0 {
		t.Fatalf("unexpected ATK==ATK tie outcome: %+v", o2)
	}
	// ATK vs DEF win: defender destroyed, 0 damage
	o3 := ResolveOfficialBattle(2000, 1000, 1500, "DEF")
	if !o3.DefenderDestroyed || o3.DefenderDamage != 0 || o3.AttackerDamage != 0 {
		t.Fatalf("unexpected ATK>DEF outcome: %+v", o3)
	}
	// ATK vs DEF loss: neither destroyed, attacker takes recoil
	o4 := ResolveOfficialBattle(1400, 800, 2000, "DEF")
	if o4.AttackerDestroyed || o4.DefenderDestroyed || o4.AttackerDamage != 600 {
		t.Fatalf("unexpected ATK<DEF outcome: %+v", o4)
	}
}
