package stage

import (
	"strings"
	"testing"
)

// introStoryboard is the shape of a storyboard whose scene says bg.name =
// intro: its background is named "intro" in the file itself.
const introStoryboard = "[Info]\nname = Intro\n" +
	"[IntroDef]\nspr = intro.sff\n" +
	"[Intro Sky]\ntype = normal\nspriteno = 1, 0\nlayerno = 1\nid = 4\n" +
	"[Intro Water]\ntype = anim\nactionno = 7\n" +
	"[Intro]\ntype = normal\nspriteno = 2, 0\n" +
	"[IntroCtrlDef Lights]\nctrlID = 4\nlooptime = 100\n" +
	"[IntroCtrl 1]\ntype = visible\ntime = 5\nvalue = 0\n" +
	"[Begin Action 7]\n1,0, 0,0, 3\n1,1, 0,0, 3\n" +
	"[BGDef]\nspr = stage.sff\n" +
	"[BG Floor]\ntype = normal\nspriteno = 9, 9\n" +
	"[BGCtrlDef Other]\nlooptime = 9\n" +
	"[BGCtrl 1]\ntype = enable\n"

func mustParseBackground(t *testing.T, src, name string) Stage {
	t.Helper()
	s, err := ParseBackground(strings.NewReader(src), name)
	if err != nil {
		t.Fatalf("ParseBackground: %v", err)
	}
	return s
}

func TestParseBackground_NamedIntro_ReadsTheIntroSectionsOnly(t *testing.T) {
	s := mustParseBackground(t, introStoryboard, "intro")
	if s.BGdef.SpriteFile != "intro.sff" {
		t.Errorf("SpriteFile = %q, want intro.sff", s.BGdef.SpriteFile)
	}
	var names []string
	for _, el := range s.Elements {
		names = append(names, el.Name)
	}
	if got := strings.Join(names, ","); got != "Sky,Water," {
		t.Errorf("element names = %q, want Sky,Water, (the last one being the bare [Intro])", got)
	}
	if s.Elements[0].ID != 4 || s.Elements[0].Sprite != (SpriteRef{Group: 1, Image: 0}) {
		t.Errorf("Sky = id %d sprite %+v, want id 4 sprite 1,0", s.Elements[0].ID, s.Elements[0].Sprite)
	}
	if len(s.BGCtrlDefs) != 1 || s.BGCtrlDefs[0].Name != "Lights" || s.BGCtrlDefs[0].LoopTime != 100 {
		t.Fatalf("BGCtrlDefs = %+v, want the one group Lights, looptime 100", s.BGCtrlDefs)
	}
	c := s.BGCtrlDefs[0].Controllers
	if len(c) != 1 || c[0].Type != "visible" || c[0].Time != 5 {
		t.Errorf("controllers = %+v, want one visible at time 5", c)
	}
}

func TestParseBackground_Animations_AreReadWhateverTheName(t *testing.T) {
	s := mustParseBackground(t, introStoryboard, "intro")
	anim, ok := s.Animations[7]
	if !ok || len(anim.Frames) != 2 {
		t.Fatalf("Animations[7] = %+v (found %v), want 2 frames", anim, ok)
	}
}

func TestParseBackground_NameIsMatchedCaseInsensitively(t *testing.T) {
	s := mustParseBackground(t, introStoryboard, "InTrO")
	if len(s.Elements) != 3 {
		t.Errorf("elements = %d, want 3", len(s.Elements))
	}
}

func TestParseBackground_BGName_EqualsParse(t *testing.T) {
	got := mustParseBackground(t, introStoryboard, "bg")
	want := mustParseString(t, introStoryboard)
	if len(got.Elements) != 1 || got.Elements[0].Name != "Floor" || got.BGdef.SpriteFile != "stage.sff" {
		t.Errorf("BG background = %+v, want the one element Floor of stage.sff", got.Elements)
	}
	if len(got.BGCtrlDefs) != 1 || got.BGCtrlDefs[0].Name != "Other" {
		t.Errorf("BGCtrlDefs = %+v, want the one group Other", got.BGCtrlDefs)
	}
	if got.BGdef != want.BGdef || len(got.Elements) != len(want.Elements) {
		t.Errorf("ParseBackground(bg) differs from Parse")
	}
}

func TestParseBackground_ASectionOfAnotherName_IsNotReadAsAControllerGroup(t *testing.T) {
	s := mustParseBackground(t, "[BGCtrlDef x]\nlooptime = 5\n[BGCtrl 1]\ntype = visible\n[IntroCtrlDef]\n[IntroCtrl 1]\ntype = enable\n", "intro")
	if len(s.BGCtrlDefs) != 1 || len(s.BGCtrlDefs[0].Controllers) != 1 || s.BGCtrlDefs[0].Controllers[0].Type != "enable" {
		t.Errorf("BGCtrlDefs = %+v, want one group with the enable controller", s.BGCtrlDefs)
	}
}

func TestParseBackground_EmptyName_IsAnError(t *testing.T) {
	if _, err := ParseBackground(strings.NewReader(introStoryboard), " "); err == nil {
		t.Error("an empty background name gave no error")
	}
}

func TestParse_BareBGSection_IsAnElementWithNoName(t *testing.T) {
	s := mustParseString(t, "[BG]\ntype = normal\nspriteno = 3, 0\n")
	if len(s.Elements) != 1 || s.Elements[0].Name != "" || s.Elements[0].Sprite != (SpriteRef{Group: 3, Image: 0}) {
		t.Errorf("Elements = %+v, want one element with no name, sprite 3,0", s.Elements)
	}
}

func TestBGCtrlSimulationStateInto_FillsTheCallersSliceWithoutAllocating(t *testing.T) {
	s := mustParseString(t, "[BG a]\ntype = normal\nid = 1\n[BG b]\ntype = normal\n"+
		"[BGCtrlDef g]\nctrlID = 1\n[BGCtrl 1]\ntype = visible\ntime = 2\nvalue = 0\n")
	sim := NewBGCtrlSimulation(s)
	buffer := make([]BGLayerState, 0, 2)
	got := sim.StateInto(buffer, 3)
	if len(got) != 2 || got[0].Visible || !got[1].Visible || got[0].Name != "a" {
		t.Fatalf("StateInto = %+v, want a hidden, b visible", got)
	}
	if &got[0] != &buffer[:1][0] {
		t.Error("the result does not reuse the caller's buffer")
	}
	allocs := testing.AllocsPerRun(20, func() {
		got = sim.StateInto(got, 3)
	})
	if allocs != 0 {
		t.Errorf("allocations per call = %v, want 0", allocs)
	}
}

func TestBGCtrlSimulationStateInto_GivesWhatStateAtGives(t *testing.T) {
	s := mustParseString(t, "[BG a]\ntype = normal\n[BGCtrlDef g]\n[BGCtrl 1]\ntype = posadd\ntime = 0, 9\nx = 2\n")
	want := NewBGCtrlSimulation(s).StateAt(5)
	got := NewBGCtrlSimulation(s).StateInto(make([]BGLayerState, 7), 5)
	if len(got) != 1 || got[0] != want[0] || got[0].OffsetX != 12 {
		t.Errorf("StateInto = %+v, StateAt = %+v, want offset 12", got, want)
	}
}
