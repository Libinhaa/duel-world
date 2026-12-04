package pvp

import "testing"

func TestLiveMatchViewMasksOpponentHandAndFaceDown(t *testing.T) {
	p0 := &LivePlayer{
		AccountID: "p0", Username: "Yugi", LP: 8000,
		Hand:  []LiveCard{{Name: "Dark Magician", ATK: 2500}},
		Field: []LiveCard{{Name: "Celtic Guardian", ATK: 1400, Position: "ATK"}},
	}
	p1 := &LivePlayer{
		AccountID: "p1", Username: "Kaiba", LP: 8000,
		Hand:  []LiveCard{{Name: "Blue-Eyes White Dragon", ATK: 3000}, {Name: "Monster Reborn"}},
		Field: []LiveCard{{Name: "Man-Eater Bug", ATK: 450, DEF: 600, Position: "DEF", FaceDown: true}},
		Traps: []LiveCard{{Name: "Mirror Force", FaceDown: true}},
	}
	m := &LiveMatch{ID: "m1", Mode: "ranked", Players: [2]*LivePlayer{p0, p1}, ActiveSeat: 0, Turn: 1, Phase: "MAIN1"}

	v0 := m.viewFor(0)
	if !v0.IsMyTurn || v0.OpponentHandCount != 2 || v0.OpponentTrapsCount != 1 {
		t.Fatalf("unexpected perspective view: %+v", v0)
	}
	if len(v0.OpponentField) != 1 || v0.OpponentField[0].Name != "Face-Down Monster" || !v0.OpponentField[0].FaceDown {
		t.Fatalf("opponent face-down monster should be masked, got %+v", v0.OpponentField)
	}
}
