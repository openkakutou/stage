package stage

import (
	"strings"
	"testing"
)

// Ikemen GO floors the camera for the layers of a stage of an old MUGEN
// version (stage.go:1233-1237, 637-649). Numbers by hand: delta 2.2, camera
// 8.5 (a recorded Dark Phoenix match on JB_Jungle at tick 371: cam.x 8.5).
func TestPlaceBGElement_RoundPos_ScrollsAgainstTheFlooredCamera(t *testing.T) {
	cam := BGCamera{X: 8.5, Y: 0, Zoom: 1}
	el := placeElement()
	el.DeltaX, el.DeltaY = 2.2, 2.2
	// x = 160 + (0 - 8.5*2.2) - axis 50 = 91.3
	smooth := placeOne(t, placeStage(el), placeSprite, cam, shownState)
	wantFloats(t, "X without roundpos", smooth.X, 91.3)
	el.RoundPos = true
	// x = 160 + (0 - 8*2.2) - 50 = 92.4
	rounded := placeOne(t, placeStage(el), placeSprite, cam, shownState)
	wantFloats(t, "X with roundpos", rounded.X, 92.4)
}

func TestPlaceBGElement_RoundPos_FloorsTheCameraHeightOfAHiresStage(t *testing.T) {
	cam := BGCamera{X: 0, Y: -6.918, Zoom: 1}
	el := placeElement()
	el.DeltaX, el.DeltaY = 2, 2
	el.RoundPos = true
	s := placeStage(el)
	s.BGdef.Hires = true
	// y = (start - scrollY*delta) * 0.5 with scrollY -6.918 or floor = -7: the
	// floored layer sits (7 - 6.918) * 2 * 0.5 = 0.082 lower (y grows down).
	floored := placeOne(t, s, placeSprite, cam, shownState)
	s.Elements[0].RoundPos = false
	smooth := placeOne(t, s, placeSprite, cam, shownState)
	wantFloats(t, "Y shift of the floor", floored.Y-smooth.Y, 0.082)
}

func TestParse_RoundPos_FollowsTheStagesVersionsAndTheKeys(t *testing.T) {
	cases := []struct {
		name, src string
		stage     bool
		element   bool
	}{
		{"no version is WinMugen", "[Info]\nname = a\n[BG x]\ntype = normal\n", true, true},
		{"mugenversion 1.1", "[Info]\nmugenversion = 1.1\n[BG x]\ntype = normal\n", false, false},
		{"mugenversion 1.0", "[Info]\nmugenversion = 1.0\n[BG x]\ntype = normal\n", false, false},
		{"mugenversion 1.1.1 reads as 1.1 (a third part is ignored)", "[Info]\nmugenversion = 1.1.1\n[BG x]\ntype = normal\n", false, false},
		{"mugenversion 1.1 then text is WinMugen only when a first two parts are not numbers", "[Info]\nmugenversion = 1.x\n[BG x]\ntype = normal\n", true, true},
		{"ikemenversion 0.x1: the numbers before a bad part count", "[Info]\nikemenversion = 1.x\n[BG x]\ntype = normal\n", false, false},
		{"mugenversion 0.9", "[Info]\nmugenversion = 0.9\n[BG x]\ntype = normal\n", true, true},
		{"ikemenversion 1.0", "[Info]\nikemenversion = 1.0\n[BG x]\ntype = normal\n", false, false},
		{"ikemenversion 0.1", "[Info]\nikemenversion = 0.1\n[BG x]\ntype = normal\n", false, false},
		{"BGdef roundpos 0", "[BGdef]\nroundpos = 0\n[BG x]\ntype = normal\n", false, false},
		{"BGdef roundpos 1 on 1.1", "[Info]\nmugenversion = 1.1\n[BGdef]\nroundpos = 1\n[BG x]\ntype = normal\n", true, true},
		{"no [Info] section does not floor", "[BG x]\ntype = normal\n", false, false},
		{"element key wins", "[Info]\n[BG x]\ntype = normal\nroundpos = 0\n[BG y]\ntype = normal\n", true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := mustParseString(t, c.src)
			if s.BGdef.RoundPos != c.stage || s.Elements[0].RoundPos != c.element {
				t.Errorf("RoundPos stage %v element %v, want %v and %v", s.BGdef.RoundPos, s.Elements[0].RoundPos, c.stage, c.element)
			}
		})
	}
}

// A stage saved from memory (no document to patch) keeps its camera rounding:
// a stage that does not floor says so with a mugenversion, since a file with no
// version floors in Ikemen GO (a new stage of the editor was previewed
// unfloored); an element that differs from its stage writes its own key.
func TestSerialize_RoundPos_ReadsBackAsItWasPlaced(t *testing.T) {
	for _, stageRounds := range []bool{false, true} {
		s := Stage{Elements: []BGElement{{Type: BGElementNormal}, {Type: BGElementNormal}}}
		s.BGdef.RoundPos = stageRounds
		s.Elements[0].RoundPos = stageRounds
		s.Elements[1].RoundPos = !stageRounds

		var out strings.Builder
		if err := Serialize(&out, s); err != nil {
			t.Fatal(err)
		}
		back := mustParseString(t, out.String())

		if back.BGdef.RoundPos != stageRounds || back.Elements[0].RoundPos != stageRounds || back.Elements[1].RoundPos != !stageRounds {
			t.Errorf("stage rounds %v: read back %v, elements %v and %v\n%s", stageRounds, back.BGdef.RoundPos, back.Elements[0].RoundPos, back.Elements[1].RoundPos, out.String())
		}
	}
}
