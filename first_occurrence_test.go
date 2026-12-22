package stage

import (
	"bytes"
	"strings"
	"testing"
)

// churchBeachCamera is the shape of the real stage Church Beach: the same
// camera keys written twice in one [Camera] section.
const churchBeachCamera = "[Camera]\ntension = 200\ntensionhigh = 150\ntensionlow = 600\n" +
	"zoomin = 0.92\nzoomout = .5\n" +
	"tension = 300\ntensionhigh = 200\ntensionlow = -300\nzoomin = 1.0\nzoomout = 0.8\n"

func TestParse_CameraKeyWrittenTwice_KeepsTheFirstValue(t *testing.T) {
	b := mustParseString(t, churchBeachCamera).BGdef
	if b.Tension != 200 || b.TensionHigh != 150 {
		t.Errorf("Tension/TensionHigh = %d/%d, want 200/150", b.Tension, b.TensionHigh)
	}
	if b.TensionLow == nil || *b.TensionLow != 600 {
		t.Errorf("TensionLow = %v, want 600", b.TensionLow)
	}
	if b.ZoomIn != 0.92 || b.ZoomOut != 0.5 {
		t.Errorf("ZoomIn/ZoomOut = %v/%v, want 0.92/0.5", b.ZoomIn, b.ZoomOut)
	}
}

func TestParse_KeyWrittenTwiceInEveryReadSection_KeepsTheFirstValue(t *testing.T) {
	src := "[Info]\nname = first\nname = second\n" +
		"[Music]\nbgmusic = a.mp3\nbgmusic = b.mp3\n" +
		"[BGDef]\nspr = a.sff\nspr = b.sff\n" +
		"[StageInfo]\nzoffset = 200\nzoffset = 300\nlocalcoord = 640,480\nlocalcoord = 1280,720\n" +
		"[PlayerInfo]\nleftbound = -500\nleftbound = -900\n" +
		"[Bound]\nscreenleft = 15\nscreenleft = 25\n" +
		"[Model]\noffset = 1,2,3\noffset = 4,5,6\n" +
		"[Scaling]\ntopz = 7\ntopz = 8\n"
	s := mustParseString(t, src)
	if s.Name != "first" {
		t.Errorf("Name = %q, want first", s.Name)
	}
	if s.MusicFile != "a.mp3" {
		t.Errorf("MusicFile = %q, want a.mp3", s.MusicFile)
	}
	if s.BGdef.SpriteFile != "a.sff" {
		t.Errorf("SpriteFile = %q, want a.sff", s.BGdef.SpriteFile)
	}
	if s.BGdef.ZOffset != 200 || s.BGdef.LocalCoordWidth != 640 || s.BGdef.LocalCoordHeight != 480 {
		t.Errorf("ZOffset/LocalCoord = %d/%dx%d, want 200/640x480", s.BGdef.ZOffset, s.BGdef.LocalCoordWidth, s.BGdef.LocalCoordHeight)
	}
	if s.StageBoundaries.Left != -500 {
		t.Errorf("StageBoundaries.Left = %d, want -500", s.StageBoundaries.Left)
	}
	if s.StageBoundaries.ScreenLeft == nil || *s.StageBoundaries.ScreenLeft != 15 {
		t.Errorf("ScreenLeft = %v, want 15", s.StageBoundaries.ScreenLeft)
	}
	if s.Model.OffsetX != 1 || s.Model.OffsetZ != 3 {
		t.Errorf("Model offset = %v,%v,%v, want 1,2,3", s.Model.OffsetX, s.Model.OffsetY, s.Model.OffsetZ)
	}
	if s.Scaling.TopZ != 7 {
		t.Errorf("Scaling.TopZ = %v, want 7", s.Scaling.TopZ)
	}
}

func TestParse_KeyWrittenTwiceWithAnotherCase_KeepsTheFirstValue(t *testing.T) {
	s := mustParseString(t, "[Camera]\nTension = 11\ntension = 22\n")
	if s.BGdef.Tension != 11 {
		t.Errorf("Tension = %d, want 11", s.BGdef.Tension)
	}
}

func TestParse_BlankFirstOccurrenceOfAKey_HidesALaterOne(t *testing.T) {
	// Ikemen GO stores the empty value of the first line (common.go:1085-1088),
	// so the key reads as absent and the later line is never seen.
	b := mustParseString(t, "[Camera]\ntensionlow =\ntensionlow = 5\ntension =\ntension = 9\n").BGdef
	if b.TensionLow != nil {
		t.Errorf("TensionLow = %v, want nil", *b.TensionLow)
	}
	if b.Tension != 50 {
		t.Errorf("Tension = %d, want the default 50 kept", b.Tension)
	}
}

func TestParse_MalformedLaterDuplicateInModel_IsNotValidated(t *testing.T) {
	s, err := Parse(strings.NewReader("[Model]\noffset = 1,2,3\noffset = bad\n"))
	if err != nil {
		t.Fatalf("Parse: %v (a repeated key is never read, so never validated)", err)
	}
	if s.Model.OffsetX != 1 {
		t.Errorf("OffsetX = %v, want 1", s.Model.OffsetX)
	}
}

func TestParse_SecondSectionOfTheSameName_IsNotRead(t *testing.T) {
	// Outside the BG sections Ikemen GO reads the first section of a name
	// only (stage.go:1206-1214): keys the first one lacks stay at their
	// defaults even when a later section has them.
	src := "[Camera]\nboundleft = -10\n\n[Camera]\nboundleft = -99\nboundright = 99\ntension = 7\n"
	s := mustParseString(t, src)
	if s.CameraBounds.Left != -10 {
		t.Errorf("CameraBounds.Left = %d, want -10", s.CameraBounds.Left)
	}
	if s.CameraBounds.Right != 0 {
		t.Errorf("CameraBounds.Right = %d, want 0 (boundright is only in the second section)", s.CameraBounds.Right)
	}
	if s.BGdef.Tension != 50 {
		t.Errorf("Tension = %d, want the default 50", s.BGdef.Tension)
	}
}

func TestParse_SecondSectionOfAnotherCase_IsNotRead(t *testing.T) {
	s := mustParseString(t, "[Info]\nname = first\n[INFO]\nauthor = late\n")
	if s.Name != "first" || s.Author != "" {
		t.Errorf("Name/Author = %q/%q, want first/\"\"", s.Name, s.Author)
	}
}

func TestParse_SecondStageInfo_DoesNotResetTheScaleDefaults(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nxscale = 0.35\nyscale = 0.35\n[StageInfo]\nzoffset = 5\n")
	if s.BGdef.XScale != 0.35 || s.BGdef.YScale != 0.35 || s.BGdef.ZOffset != 0 {
		t.Errorf("XScale/YScale/ZOffset = %v/%v/%d, want 0.35/0.35/0", s.BGdef.XScale, s.BGdef.YScale, s.BGdef.ZOffset)
	}
}

func TestParse_RepeatedBGAndBGCtrlDefSections_AreAllRead(t *testing.T) {
	// The BG elements are read one per section (stage.go:1655), and the
	// BGCtrlDef and BGCtrl sections one by one in file order (stage.go:1686-1722).
	src := "[BG a]\ntype = normal\n[BG a]\ntype = normal\n" +
		"[BGCtrlDef x]\nlooptime = 1\n[BGCtrl y]\ntype = visible\n" +
		"[BGCtrlDef x]\nlooptime = 2\n[BGCtrl z]\ntype = enable\n"
	s := mustParseString(t, src)
	if len(s.Elements) != 2 {
		t.Errorf("got %d elements, want 2", len(s.Elements))
	}
	if len(s.BGCtrlDefs) != 2 || s.BGCtrlDefs[0].LoopTime != 1 || s.BGCtrlDefs[1].LoopTime != 2 {
		t.Errorf("BGCtrlDefs = %+v, want two groups with looptime 1 and 2", s.BGCtrlDefs)
	}
}

func TestSerializeDef_EditAfterARepeatedCameraKey_ReadsBackTheEditedValue(t *testing.T) {
	original := []byte(churchBeachCamera + "\n[Camera]\ntensionlow = 1\n")
	s := mustParseBytes(t, original)
	edited := 111
	s.BGdef.TensionLow = &edited
	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	back, err := Parse(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("saved text does not parse: %v\n%s", err, out)
	}
	if back.BGdef.TensionLow == nil || *back.BGdef.TensionLow != 111 {
		t.Errorf("TensionLow after the save = %v, want 111\n%s", back.BGdef.TensionLow, out)
	}
	if back.BGdef.Tension != 200 {
		t.Errorf("Tension after the save = %d, want 200 unchanged", back.BGdef.Tension)
	}
}

func TestSerializeDef_UneditedRepeatedCameraKeys_IsByteIdentical(t *testing.T) {
	original := []byte(churchBeachCamera + "\n[Camera]\ntensionlow = 1\n")
	out, err := SerializeDef(original, mustParseBytes(t, original))
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	if !bytes.Equal(out, original) {
		t.Errorf("unedited stage changed:\n%s", out)
	}
}
