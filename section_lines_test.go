package stage

import (
	"strings"
	"testing"
)

// A line with no '=' but a space or tab after its name is an occurrence of
// that name with an empty value in Ikemen GO (IniSection.Parse, src/common.go:
// 1071-1091 @ 54d4148a): it blocks a later line of the same name.
func TestParse_LineWithoutEqualsInCamera_BlocksLaterLineOfSameName(t *testing.T) {
	s := mustParseString(t, "[Camera]\ntension 10\ntension = 5\n")
	if s.BGdef.Tension != 50 {
		t.Errorf("Tension = %d, want the default 50", s.BGdef.Tension)
	}
}

func TestParse_KeyEndsAtFirstSpaceInEveryReadSection(t *testing.T) {
	src := "[Info]\nname Foo = Bar\n" +
		"[Music]\nbgmusic\tx = m.mp3\n" +
		"[BGDef]\nspr extra = a.sff\n" +
		"[StageInfo]\nzoffset 1 = 200\n" +
		"[Camera]\ntension high = 77\n" +
		"[PlayerInfo]\nleftbound x = -500\n" +
		"[Bound]\nscreenleft x = 15\n" +
		"[Scaling]\ntopz x = 7\n"
	s := mustParseString(t, src)
	if s.Name != "Bar" || s.MusicFile != "m.mp3" || s.BGdef.SpriteFile != "a.sff" {
		t.Errorf("Name/MusicFile/SpriteFile = %q/%q/%q, want Bar/m.mp3/a.sff", s.Name, s.MusicFile, s.BGdef.SpriteFile)
	}
	if s.BGdef.ZOffset != 200 || s.BGdef.Tension != 77 {
		t.Errorf("ZOffset/Tension = %d/%d, want 200/77", s.BGdef.ZOffset, s.BGdef.Tension)
	}
	if s.StageBoundaries.Left != -500 {
		t.Errorf("Left = %d, want -500", s.StageBoundaries.Left)
	}
	if s.StageBoundaries.ScreenLeft == nil || *s.StageBoundaries.ScreenLeft != 15 {
		t.Errorf("ScreenLeft = %v, want 15", s.StageBoundaries.ScreenLeft)
	}
	if s.Scaling.TopZ != 7 {
		t.Errorf("TopZ = %v, want 7", s.Scaling.TopZ)
	}
}

func TestParse_LineWithNoSeparatorAtAll_IsIgnoredAndBlocksNothing(t *testing.T) {
	s := mustParseString(t, "[Camera]\ntension\ntension = 5\n")
	if s.BGdef.Tension != 5 {
		t.Errorf("Tension = %d, want 5", s.BGdef.Tension)
	}
}

func TestParse_LineWithEmptyNameBeforeEquals_IsIgnored(t *testing.T) {
	s := mustParseString(t, "[Camera]\n = 9\ntension = 5\n")
	if s.BGdef.Tension != 5 {
		t.Errorf("Tension = %d, want 5", s.BGdef.Tension)
	}
}

func TestParse_BGCtrlLineKeys_EndAtFirstSpaceAndKeepEmptyValues(t *testing.T) {
	src := "[BGCtrlDef d]\nlooptime 5\nlooptime = 9\n" +
		"[BGCtrl c]\ntype Null\ntype = visible\ntime 7\nvalue 1 = 2\nflag\n"
	def := mustParseString(t, src).BGCtrlDefs[0]
	if def.LoopTime != 0 {
		t.Errorf("LoopTime = %d, want 0 (the first looptime line has no value)", def.LoopTime)
	}
	c := def.Controllers[0]
	if c.Type != "" || c.Time != 0 {
		t.Errorf("Type/Time = %q/%d, want empty/0", c.Type, c.Time)
	}
	if len(c.Params) != 1 || c.Params[0].Key != "value" || c.Params[0].Value != "2" {
		t.Errorf("Params = %#v, want one value=2", c.Params)
	}
}

func TestSerializeDef_EditOfBGCtrlLineWithoutEquals_PatchesInPlace(t *testing.T) {
	src := "[BGCtrlDef d]\nlooptime = 5\n[BGCtrl c]\ntype = visible\nvalue 1 ; one\ntime = 3\n"
	s := mustParseString(t, src)
	s.BGCtrlDefs[0].Controllers[0].Params[0].Value = "0"
	out, err := SerializeDef([]byte(src), s)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(src, "value 1 ; one", "value = 0 ; one", 1)
	if string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestDocument_SectionLinesWithoutEquals_RoundTripByteExact(t *testing.T) {
	src := "[Camera]\ntension 10\ntension = 5\n[BGCtrl c]\nvalue 1\n"
	doc, err := ParseDocument(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	out, err := SerializeDef([]byte(src), doc.Stage)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != src {
		t.Errorf("got %q, want %q", out, src)
	}
}

func TestSerializeDef_EditOfBGCtrlLineWithoutEqualsOrComment_LeavesNoTrailingSpace(t *testing.T) {
	src := "[BGCtrlDef d]\n[BGCtrl c]\ntype = visible\nvalue 1\n"
	s := mustParseString(t, src)
	s.BGCtrlDefs[0].Controllers[0].Params[0].Value = "0"
	out, err := SerializeDef([]byte(src), s)
	if err != nil {
		t.Fatal(err)
	}
	want := "[BGCtrlDef d]\n[BGCtrl c]\ntype = visible\nvalue = 0\n"
	if string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
}
