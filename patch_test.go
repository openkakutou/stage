package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// saveEdit parses original, applies edit and saves; it fails the test on an error.
func saveEdit(t *testing.T, original string, edit func(*Stage)) string {
	t.Helper()
	s := mustParseString(t, original)
	edit(&s)
	got, err := SerializeDef([]byte(original), s)
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	return string(got)
}

func wantText(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("unexpected bytes\n--- got ---\n%q\n--- want ---\n%q", got, want)
	}
}

func TestSerializeDef_KeyMissingFromItsSection_IsAddedAfterTheLastKeyLine(t *testing.T) {
	original := "[Camera]\nboundleft = -10\nboundright = 10 ; r\n\n; note\n[BG x]\ntype = normal\n"
	got := saveEdit(t, original, func(s *Stage) { s.CameraBounds.High = -5 })
	wantText(t, got, "[Camera]\nboundleft = -10\nboundright = 10 ; r\nboundhigh = -5\n\n; note\n[BG x]\ntype = normal\n")
}

func TestSerializeDef_SectionMissingFromTheFile_IsAddedAfterTheSectionThatPrecedesItInTheModel(t *testing.T) {
	original := "[Info]\nname = \"A\"\n\n[BGDef]\nspr = a.sff\n"
	got := saveEdit(t, original, func(s *Stage) { s.MusicFile = "m.mp3" })
	wantText(t, got, "[Info]\nname = \"A\"\n\n[Music]\nbgmusic = m.mp3\n\n[BGDef]\nspr = a.sff\n")

	original = "[PlayerInfo]\nleftbound = -5\n\n[BG x]\ntype = normal\n"
	got = saveEdit(t, original, func(s *Stage) { s.StageBoundaries.ScreenLeft = ptrTo(3) })
	wantText(t, got, "[PlayerInfo]\nleftbound = -5\n\n[Bound]\nscreenleft = 3\n\n[BG x]\ntype = normal\n")
}

func TestSerializeDef_SectionTheFileHoldsWithoutTheKey_GetsTheKey(t *testing.T) {
	original := "[Music]\nbgvolume = 5\n\n[BGDef]\nspr = a.sff\n"
	got := saveEdit(t, original, func(s *Stage) { s.MusicFile = "m.mp3" })
	wantText(t, got, "[Music]\nbgvolume = 5\nbgmusic = m.mp3\n\n[BGDef]\nspr = a.sff\n")
}

func TestSerializeDef_ValueTheModelNoLongerWrites_LeavesItsLineOrItsSection(t *testing.T) {
	original := "[Music]\nbgmusic = a.mp3\n\n[BGDef]\nspr = a.sff\n"
	got := saveEdit(t, original, func(s *Stage) { s.MusicFile = "" })
	wantText(t, got, "[BGDef]\nspr = a.sff\n")

	original = "[Music]\nbgmusic = a.mp3\nbgvolume = 5\n\n[BGDef]\nspr = a.sff\n"
	got = saveEdit(t, original, func(s *Stage) { s.MusicFile = "" })
	wantText(t, got, "[Music]\nbgvolume = 5\n\n[BGDef]\nspr = a.sff\n")
}

func TestSerializeDef_RepeatedSectionsAndKeys_ChangesTheLineIkemenGOReads(t *testing.T) {
	original := "[Camera]\nboundleft = 1\nboundleft = 2\n\n[Camera]\nboundleft = 3\n"
	got := saveEdit(t, original, func(s *Stage) { s.CameraBounds.Left = 9 })
	wantText(t, got, "[Camera]\nboundleft = 9\nboundleft = 2\n\n[Camera]\nboundleft = 3\n")
}

func TestSerializeDef_SectionAndKeyNamesInAnyCase_AreFound(t *testing.T) {
	original := "[CAMERA]\nBoundLeft=1 ;c\nBOUNDRIGHT\t=\t5\n"
	got := saveEdit(t, original, func(s *Stage) {
		s.CameraBounds.Left = 2
		s.CameraBounds.Right = 6
	})
	wantText(t, got, "[CAMERA]\nBoundLeft=2 ;c\nBOUNDRIGHT\t=\t6\n")
}

func TestSerializeDef_ValueWithSeveralParts_KeepsTheOnesNotEdited(t *testing.T) {
	original := "[BG a]\ntype = normal\nstart = 10.7,  20 ; at\ntile = 1\n"
	got := saveEdit(t, original, func(s *Stage) {
		s.Elements[0].StartY = 25
		s.Elements[0].TileY = 2
	})
	wantText(t, got, "[BG a]\ntype = normal\nstart = 10.7,  25 ; at\ntile = 1,2\n")
}

func TestSerializeDef_LineWithoutEqualsSign_GetsOne(t *testing.T) {
	original := "[Camera]\nboundleft 5\nboundright = 1\n"
	got := saveEdit(t, original, func(s *Stage) { s.CameraBounds.Left = 4 })
	wantText(t, got, "[Camera]\nboundleft = 4\nboundright = 1\n")
}

func TestSerializeDef_ShiftJISStageEdited_KeepsEveryOtherByte(t *testing.T) {
	original := "; \x93\xfa\x96\x7b\n[Info]\nname = \"\x93\xfa\x96\x7b\" ; \x83R\x83\x81\n\n[BGDef]\nspr = \x94\x77\x8c\x69.sff\n\n[BG \x8b\xf3]\ntype = normal\nspriteno = 0,0\nstart = 1,2 ; \x82\xa0\n"
	want := strings.Replace(original, "start = 1,2", "start = 5,2", 1)
	edit := func(s *Stage) { s.Elements[0].StartX = 5 }

	wantText(t, saveEdit(t, original, edit), want)

	s := mustParseString(t, original)
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var viaJSON Stage
	if err := json.Unmarshal(raw, &viaJSON); err != nil {
		t.Fatal(err)
	}
	edit(&viaJSON)
	got, err := SerializeDef([]byte(original), viaJSON)
	if err != nil {
		t.Fatal(err)
	}
	wantText(t, string(got), want)
}

func TestSerializeDef_ByteOrderMark_IsKept(t *testing.T) {
	original := "\xef\xbb\xbf; header\n[Camera]\nboundleft = 1\n"
	got := saveEdit(t, original, func(s *Stage) { s.CameraBounds.Left = 2 })
	wantText(t, got, "\xef\xbb\xbf; header\n[Camera]\nboundleft = 2\n")
}

func TestSerializeDef_WindowsLineEnds_AreUsedForNewLinesAndKept(t *testing.T) {
	original := "[Camera]\r\nboundleft = 1\r\n\r\n[BGDef]\r\nspr = a.sff\r\n"
	got := saveEdit(t, original, func(s *Stage) {
		s.CameraBounds.Left = 2
		s.CameraBounds.High = 7
		s.MusicFile = "m.mp3"
	})
	wantText(t, got, "[Music]\r\nbgmusic = m.mp3\r\n\r\n[Camera]\r\nboundleft = 2\r\nboundhigh = 7\r\n\r\n[BGDef]\r\nspr = a.sff\r\n")
}

func TestSerializeDef_MixedLineEnds_EachLineKeepsItsOwn(t *testing.T) {
	original := "[Camera]\r\nboundleft = 1\nboundright = 2\r\n"
	got := saveEdit(t, original, func(s *Stage) {
		s.CameraBounds.Left = 3
		s.CameraBounds.Right = 4
	})
	wantText(t, got, "[Camera]\r\nboundleft = 3\nboundright = 4\r\n")
}

func TestSerializeDef_FileWithoutFinalNewline_StaysWithout(t *testing.T) {
	original := "[Camera]\nboundleft = 1"
	got := saveEdit(t, original, func(s *Stage) { s.CameraBounds.Left = 2 })
	wantText(t, got, "[Camera]\nboundleft = 2")

	got = saveEdit(t, original, func(s *Stage) { s.CameraBounds.Right = 5 })
	wantText(t, got, "[Camera]\nboundleft = 1\nboundright = 5")

	got = saveEdit(t, original, func(s *Stage) { s.MusicFile = "m.mp3" })
	wantText(t, got, "[Music]\nbgmusic = m.mp3\n\n[Camera]\nboundleft = 1")
}

const elementsOriginal = `[BGDef]
spr = s.sff

[BG sky]
type = normal
spriteno = 0,0
start = 1,2 ; keep

[BG floor]
type = normal
spriteno = 1,0

; about the wall
[BG wall]
type = normal
spriteno = 2,0
`

const newElementText = "[BG new]\ntype = normal\nspriteno = 0,0\nlayerno = 0\nstart = 5,2\ndelta = 1,1\ntile = 0,0\ntilespacing = 0,0\nscalestart = 1,1\nscaledelta = 0,0\nxscale = 1,1\n\n"

func newElementLike(s Stage) BGElement {
	el := s.Elements[0]
	el.Name = "new"
	el.StartX = 5
	return el
}

func TestSerializeDef_ElementAdded_WritesItsSectionOnly(t *testing.T) {
	atEnd := saveEdit(t, elementsOriginal, func(s *Stage) { s.Elements = append(s.Elements, newElementLike(*s)) })
	wantText(t, atEnd, elementsOriginal+"\n"+newElementText)

	inMiddle := saveEdit(t, elementsOriginal, func(s *Stage) {
		el := newElementLike(*s)
		s.Elements = []BGElement{s.Elements[0], el, s.Elements[1], s.Elements[2]}
	})
	wantText(t, inMiddle, strings.Replace(elementsOriginal, "[BG floor]", newElementText+"[BG floor]", 1))

	atStart := saveEdit(t, elementsOriginal, func(s *Stage) {
		el := newElementLike(*s)
		s.Elements = append([]BGElement{el}, s.Elements...)
	})
	wantText(t, atStart, strings.Replace(elementsOriginal, "[BG sky]", newElementText+"[BG sky]", 1))
}

func TestSerializeDef_ElementRemoved_RemovesItsSectionOnly(t *testing.T) {
	got := saveEdit(t, elementsOriginal, func(s *Stage) { s.Elements = []BGElement{s.Elements[0], s.Elements[2]} })
	wantText(t, got, strings.Replace(elementsOriginal, "[BG floor]\ntype = normal\nspriteno = 1,0\n\n", "", 1))

	got = saveEdit(t, elementsOriginal, func(s *Stage) { s.Elements = s.Elements[:2] })
	wantText(t, got, strings.Replace(elementsOriginal, "; about the wall\n[BG wall]\ntype = normal\nspriteno = 2,0\n", "", 1))
}

func TestSerializeDef_ElementMoved_MovesItsSectionOnly(t *testing.T) {
	got := saveEdit(t, elementsOriginal, func(s *Stage) {
		s.Elements = []BGElement{s.Elements[1], s.Elements[2], s.Elements[0]}
	})
	want := "[BGDef]\nspr = s.sff\n\n" +
		"[BG floor]\ntype = normal\nspriteno = 1,0\n\n" +
		"; about the wall\n[BG wall]\ntype = normal\nspriteno = 2,0\n\n" +
		"[BG sky]\ntype = normal\nspriteno = 0,0\nstart = 1,2 ; keep\n\n"
	wantText(t, got, want)
}

func TestSerializeDef_ElementMovedAndAnotherEdited_KeepsBothSections(t *testing.T) {
	got := saveEdit(t, elementsOriginal, func(s *Stage) {
		s.Elements[2].StartX = 9
		s.Elements = []BGElement{s.Elements[2], s.Elements[0], s.Elements[1]}
	})
	want := "[BGDef]\nspr = s.sff\n\n" +
		"; about the wall\n[BG wall]\ntype = normal\nspriteno = 2,0\nstart = 9,0\n\n" +
		"[BG sky]\ntype = normal\nspriteno = 0,0\nstart = 1,2 ; keep\n\n" +
		"[BG floor]\ntype = normal\nspriteno = 1,0\n\n"
	wantText(t, got, want)
}

func TestSerializeDef_ElementRenamed_ChangesItsHeaderOnly(t *testing.T) {
	original := "[BG  floor ] ; ground\ntype = normal\nspriteno = 1,0\n"
	got := saveEdit(t, original, func(s *Stage) { s.Elements[0].Name = "ground" })
	wantText(t, got, "[BG  ground ] ; ground\ntype = normal\nspriteno = 1,0\n")
}

func TestSerializeDef_ElementAddedToAFileWithoutElements_GoesAfterItsLastSection(t *testing.T) {
	original := "[BGDef]\nspr = s.sff\n\n[Begin Action 1]\n0,0, 0,0, 1\n"
	got := saveEdit(t, original, func(s *Stage) {
		s.Elements = []BGElement{{Name: "n", Type: BGElementDummy, NoSprite: true, NoAction: true, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1}}
	})
	wantText(t, got, "[BGDef]\nspr = s.sff\n\n[BG n]\ntype = dummy\nlayerno = 0\nstart = 0,0\ndelta = 1,1\ntile = 0,0\ntilespacing = 0,0\nscalestart = 1,1\nscaledelta = 0,0\nxscale = 1,1\n\n[Begin Action 1]\n0,0, 0,0, 1\n")
}

const animationsOriginal = "[BGDef]\nspr = a.sff\n\n[BG fire]\ntype = anim\nactionno = 3\n\n[Begin Action 3]\n0,0, 0,0, 5 ; first\n0,1, 0,0, 5\n\n[Begin Action 4]\n1,0, 0,0, 2\n"

func TestSerializeDef_AnimationEdited_ReplacesItsBlockOnly(t *testing.T) {
	got := saveEdit(t, animationsOriginal, func(s *Stage) {
		s.Animations[3] = BGAnimation{Frames: []BGAnimFrame{{Sprite: SpriteRef{Group: 0, Image: 0}, Time: 9}}}
	})
	wantText(t, got, strings.Replace(animationsOriginal, "[Begin Action 3]\n0,0, 0,0, 5 ; first\n0,1, 0,0, 5\n\n", "[Begin Action 3]\n0,0, 0,0, 9 ; first\n\n", 1))
}

func TestSerializeDef_AnimationRemoved_RemovesItsBlockOnly(t *testing.T) {
	got := saveEdit(t, animationsOriginal, func(s *Stage) { delete(s.Animations, 4) })
	wantText(t, got, strings.Replace(animationsOriginal, "[Begin Action 4]\n1,0, 0,0, 2\n", "", 1))
}

func TestSerializeDef_AnimationAdded_GoesAfterTheLastSection(t *testing.T) {
	got := saveEdit(t, animationsOriginal, func(s *Stage) {
		s.Animations[5] = BGAnimation{Frames: []BGAnimFrame{{Sprite: SpriteRef{Group: 2, Image: 0}, Time: 1}}}
	})
	wantText(t, got, animationsOriginal+"\n[Begin Action 5]\n2,0, 0,0, 1\n\n")
}

func TestSerializeDef_ControllerRemoved_RemovesItsSectionOnly(t *testing.T) {
	data := readTestdataFile(t, bgctrlFixture)
	got := editFixture(t, data, func(s *Stage) {
		c := s.BGCtrlDefs[0].Controllers
		s.BGCtrlDefs[0].Controllers = []BGCtrl{c[0], c[2]}
	})
	want := strings.Replace(string(data), "[bgctrl Fade]\ntype = PalFX\ntime = 60,90,120\nadd = 10, 20, 30  ; brighten\nmul = 256,256,256\n\n", "", 1)
	wantText(t, got, want)
}

func TestSerializeDef_ControllerAdded_GoesAfterTheLastOfItsGroup(t *testing.T) {
	data := readTestdataFile(t, bgctrlFixture)
	got := editFixture(t, data, func(s *Stage) {
		g := &s.BGCtrlDefs[0]
		g.Controllers = append(g.Controllers, BGCtrl{Type: "visible", Params: []BGCtrlParam{{Key: "value", Value: "1"}}})
	})
	want := strings.Replace(string(data), "value = 2\n\n[BGCtrlDef Lights]", "value = 2\n\n[BGCtrl 4]\ntype = visible\nvalue = 1\n\n[BGCtrlDef Lights]", 1)
	wantText(t, got, want)
}

func TestSerializeDef_GroupRemoved_RemovesItsSectionsOnly(t *testing.T) {
	data := readTestdataFile(t, bgctrlFixture)
	got := editFixture(t, data, func(s *Stage) {
		g := s.BGCtrlDefs
		s.BGCtrlDefs = []BGCtrlDef{g[0], g[2]}
	})
	want := strings.Replace(string(data), "[BGCtrlDef Lights]\nlooptime = 240\n\n[BGCtrl Again]\ntype = enable\ntime = 5\nvalue = \"1\"\n\n", "", 1)
	wantText(t, got, want)
}

func TestSerializeDef_GroupAdded_GoesAfterTheLastGroup(t *testing.T) {
	data := readTestdataFile(t, bgctrlFixture)
	got := editFixture(t, data, func(s *Stage) {
		s.BGCtrlDefs = append(s.BGCtrlDefs, BGCtrlDef{Name: "More", CtrlIDs: []int{3}})
	})
	wantText(t, got, string(data)+"\n[BGCtrlDef More]\nctrlID = 3\n\n")
}

func TestSerializeDef_EditThatReadsBackDifferently_ReturnsAnErrorNamingTheField(t *testing.T) {
	original := "[StageInfo]\nlocalcoord = 320,240\nhires = 1\nxscale = 2\n"
	s := mustParseString(t, original)
	s.BGdef.Hires = false // while XScaleWritten stays true: Parse never gives that
	_, err := SerializeDef([]byte(original), s)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "BGdef.XScaleWritten") {
		t.Errorf("the error does not name the field: %v", err)
	}
}

func TestSerializeDef_ValueThatCannotBeWritten_ReturnsAnErrorInsteadOfLosingIt(t *testing.T) {
	original := "[Info]\nname = \"A\"\n"
	s := mustParseString(t, original)
	s.Name = "a;b" // a ';' starts a comment: the text would read back as "a
	_, err := SerializeDef([]byte(original), s)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "Name") {
		t.Errorf("the error does not name the field: %v", err)
	}
}

func TestSerializeDef_StageWithoutOriginal_IsWrittenWholeAsSerializeDoes(t *testing.T) {
	s := mustParseString(t, elementsOriginal)
	var whole bytes.Buffer
	if err := Serialize(&whole, s); err != nil {
		t.Fatal(err)
	}
	got, err := SerializeDef(nil, s)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, whole.Bytes()) {
		t.Errorf("got\n%s\nwant\n%s", got, whole.Bytes())
	}
}

// Real stages repeat a layer with one value changed (GGXXS_A.D.2172): an edit
// that makes a layer equal to its neighbour is still an edit of its own line, not
// a removal and an addition around the neighbour.
func TestSerializeDef_ElementEditedIntoItsNeighbour_ChangesItsOwnLineOnly(t *testing.T) {
	original := "; first\n[BG]\ntype = normal\nspriteno = 2, 0 ; a\n\n; second\n[BG]\ntype = normal\nspriteno = 2, 1 ; b\n\n; third\n[BG]\ntype = normal\nspriteno = 2, 2 ; c\n"
	got := saveEdit(t, original, func(s *Stage) { s.Elements[0].Sprite.Image = 1 })
	wantText(t, got, strings.Replace(original, "2, 0 ; a", "2, 1 ; a", 1))

	controllers := "[BGCtrlDef g]\n; first\n[BGCtrl 1]\ntype = visible\nvalue = 0 ; a\n; second\n[BGCtrl 2]\ntype = visible\nvalue = 1 ; b\n"
	got = saveEdit(t, controllers, func(s *Stage) { s.BGCtrlDefs[0].Controllers[0].Params[0].Value = "1" })
	wantText(t, got, strings.Replace(controllers, "0 ; a", "1 ; a", 1))
}

func TestSerializeDef_TwoElementsSwapped_MoveWithTheirComments(t *testing.T) {
	original := "[BGdef]\nspr = a.sff\n\n; first\n[BG a]\ntype = normal\nspriteno = 1,0\n\n; second\n[BG b]\ntype = normal\nspriteno = 2,0\n\n; third\n[BG c]\ntype = normal\nspriteno = 3,0\n\n"
	got := saveEdit(t, original, func(s *Stage) {
		s.Elements = []BGElement{s.Elements[2], s.Elements[1], s.Elements[0]}
	})
	wantText(t, got, "[BGdef]\nspr = a.sff\n\n; third\n[BG c]\ntype = normal\nspriteno = 3,0\n\n; second\n[BG b]\ntype = normal\nspriteno = 2,0\n\n; first\n[BG a]\ntype = normal\nspriteno = 1,0\n\n")
}
