package battle

import "testing"

func TestParseFusionMaterials(t *testing.T) {
	mats := parseFusionMaterials(`"Dark Magician" + "Buster Blader"`)
	if len(mats) != 2 || mats[0] != "Dark Magician" || mats[1] != "Buster Blader" {
		t.Fatalf("unexpected materials: %#v", mats)
	}
	beud := parseFusionMaterials(`"Blue-Eyes White Dragon" + "Blue-Eyes White Dragon" + "Blue-Eyes White Dragon"`)
	if len(beud) != 3 {
		t.Fatalf("expected 3 materials for BEUD, got %#v", beud)
	}
	generic := parseFusionMaterials("2 Dragon-Type monsters\nMust be Fusion Summoned.")
	if len(generic) != 0 {
		t.Fatalf("expected nil for non-quoted materials, got %#v", generic)
	}
}

func TestFusionSummonWithPolymerization(t *testing.T) {
	st := &ManualDuelState{
		Turn:     1,
		Phase:    "MAIN1",
		PlayerLP: 8000,
		Hand: []ManualCard{
			{Name: "Polymerization", CardType: "Spell Card"},
			{Name: "Dark Magician", CardType: "Normal Monster", ATK: 2500, DEF: 2100, Level: 7},
		},
		PlayerField: []ManualCard{
			{Name: "Buster Blader", CardType: "Effect Monster", ATK: 2600, DEF: 2300, Level: 7, Position: "ATK"},
		},
		ExtraDeck: []ManualCard{
			{Name: "Dark Paladin", CardType: "Fusion Monster", ATK: 2900, DEF: 2400, Level: 8, Desc: `"Dark Magician" + "Buster Blader"`},
		},
	}

	if err := st.FusionSummon(0); err != nil {
		t.Fatalf("expected Fusion Summon to succeed, got err: %v", err)
	}
	if len(st.ExtraDeck) != 0 {
		t.Fatalf("expected Extra Deck to be empty after summon, got %d", len(st.ExtraDeck))
	}
	if len(st.PlayerField) != 1 || st.PlayerField[0].Name != "Dark Paladin" {
		t.Fatalf("expected Dark Paladin on field, got %#v", st.PlayerField)
	}
	if len(st.Hand) != 0 {
		t.Fatalf("expected hand to be empty after consuming Poly + DM, got %#v", st.Hand)
	}
	if st.PlayerGYCount != 3 {
		t.Fatalf("expected 3 cards in GY (Poly + DM + Buster Blader), got %d", st.PlayerGYCount)
	}
}
