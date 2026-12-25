package stage

import (
	"strings"
	"testing"
)

const byteOrderMark = "\xef\xbb\xbf"

func parseText(t *testing.T, text string) Stage {
	t.Helper()
	s, err := Parse(strings.NewReader(text))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return s
}

func TestParse_ByteOrderMark_IsNotPartOfTheFirstHeader(t *testing.T) {
	s := parseText(t, byteOrderMark+"[Info]\nname = \"Castle\"\nauthor = \"Us\"\nmugenversion = 1.0\n[BGdef]\nspr = a.sff\n")
	if s.Name != "Castle" || s.Author != "Us" || s.BGdef.RoundPos {
		t.Errorf("name %q, author %q, roundPos %v; want Castle, Us, false", s.Name, s.Author, s.BGdef.RoundPos)
	}
}

func TestSerializeDef_ByteOrderMark_IsKeptAndTheFirstSectionEdited(t *testing.T) {
	original := byteOrderMark + "[Info]\r\nname = \"Castle\" ; c\r\n[BGdef]\r\nspr = a.sff\r\n"
	s := parseText(t, original)
	same, err := SerializeDef([]byte(original), s)
	if err != nil || string(same) != original {
		t.Fatalf("unedited save = %q, %v; want the original", same, err)
	}
	s.Name = "Tower"
	got, err := SerializeDef([]byte(original), s)
	want := byteOrderMark + "[Info]\r\nname = \"Tower\" ; c\r\n[BGdef]\r\nspr = a.sff\r\n"
	if err != nil || string(got) != want {
		t.Errorf("edited save = %q, %v; want %q", got, err, want)
	}
}

func TestParse_LineOver64KiB_IsReadLikeAnyOther(t *testing.T) {
	long := strings.Repeat("x", 70<<10)
	text := "[Info]\nname = \"A\"\nnotes = " + long + "\n;" + long + "\n[Camera]\nboundleft = -7\n[BG a]\ntype = normal\nspriteno = 1,2\n"
	s := parseText(t, text)
	if s.CameraBounds.Left != -7 || len(s.Elements) != 1 {
		t.Fatalf("boundleft %d, %d elements; want -7, 1", s.CameraBounds.Left, len(s.Elements))
	}
	s.CameraBounds.Left = -8
	got, err := SerializeDef([]byte(text), s)
	want := strings.Replace(text, "boundleft = -7", "boundleft = -8", 1)
	if err != nil || string(got) != want {
		t.Errorf("a save after a long line is not the one-line edit (error %v)", err)
	}
}

func TestParse_BrokenHeader_IsSkippedWithItsLines(t *testing.T) {
	for _, header := range []string{"[Camera", "[Camera ; ]", "[Begin Action 5", "[]", "[BG b"} {
		text := "[StageInfo]\nzoffset = 3\n" + header + "\nzoffset = 9\nboundleft = -5\n[Camera]\nboundleft = -7\n"
		s := parseText(t, text)
		if s.BGdef.ZOffset != 3 || s.CameraBounds.Left != -7 || len(s.Elements) != 0 {
			t.Errorf("%q: zoffset %d, boundleft %d, %d elements; want 3, -7, 0", header, s.BGdef.ZOffset, s.CameraBounds.Left, len(s.Elements))
		}
	}
}

func TestParse_BrokenHeaderAfterAnElement_EndsTheElement(t *testing.T) {
	s := parseText(t, "[BG a]\ntype = normal\n[BG b\nspriteno = 1,2\n")
	if len(s.Elements) != 1 || !s.Elements[0].NoSprite {
		t.Errorf("elements = %+v; want one element with no sprite", s.Elements)
	}
}

func TestSerializeDef_BrokenHeader_ItsLinesStayWhenTheSectionBeforeGoes(t *testing.T) {
	text := "[Info]\nname = \"A\"\n[BG a]\ntype = normal\nspriteno = 1,2\n[Oops\nkey = 1\n[BG b]\ntype = normal\nspriteno = 3,4\n"
	s := parseText(t, text)
	s.Elements = s.Elements[1:]
	got, err := SerializeDef([]byte(text), s)
	want := "[Info]\nname = \"A\"\n[Oops\nkey = 1\n[BG b]\ntype = normal\nspriteno = 3,4\n"
	if err != nil || string(got) != want {
		t.Errorf("save = %q, %v; want %q", got, err, want)
	}
}

func TestSerializeDef_BrokenHeader_AnEditedKeyIsWrittenInItsOwnSection(t *testing.T) {
	text := "[Camera\nboundleft = 1\n[Camera]\nboundleft = -7\n"
	s := parseText(t, text)
	s.CameraBounds.Left = -8
	got, err := SerializeDef([]byte(text), s)
	want := "[Camera\nboundleft = 1\n[Camera]\nboundleft = -8\n"
	if err != nil || string(got) != want {
		t.Errorf("save = %q, %v; want %q", got, err, want)
	}
}

// The names below are what Ikemen GO's SectionName gives and its stage loader
// asks for.
func TestParse_SectionNames_AreIkemenGOs(t *testing.T) {
	cases := []struct {
		header           string
		camera, elements bool
	}{
		{"[Camera]", true, false},
		{"  [CAMERA]  ; x]", true, false},
		{"[Camera] x]", true, false},
		{"[Camera ]", false, false},
		{"[ Camera]", false, false},
		{"[Camera] x", false, false},
		{"[Camera x]", false, false},
		{"[BG]", false, true},
		{"[BG a]", false, true},
		{"[bg\ta]", false, true},
		{"[BG a] b]", false, true},
		{"[ BG a]", false, false},
		{"[BGa]", false, false},
	}
	for _, c := range cases {
		s := parseText(t, c.header+"\ntype = normal\nboundleft = -7\n")
		if (s.CameraBounds.Left == -7) != c.camera || (len(s.Elements) == 1) != c.elements {
			t.Errorf("%q: boundleft %d, %d elements", c.header, s.CameraBounds.Left, len(s.Elements))
		}
	}
}

func TestSerializeDef_HeaderWithTextAfterItsFirstBracket_IsRenamedInPlace(t *testing.T) {
	text := "[BG a] b] ; c\ntype = normal\nspriteno = 1,2\n"
	s := parseText(t, text)
	if s.Elements[0].Name != "a" {
		t.Fatalf("name %q; want a", s.Elements[0].Name)
	}
	s.Elements[0].Name = "sky"
	got, err := SerializeDef([]byte(text), s)
	want := "[BG sky] b] ; c\ntype = normal\nspriteno = 1,2\n"
	if err != nil || string(got) != want {
		t.Errorf("save = %q, %v; want %q", got, err, want)
	}
}

func TestParse_ActionHeaders_AreIkemenGOs(t *testing.T) {
	cases := []struct {
		header string
		number int
		read   bool
	}{
		{"[Begin Action 5]", 5, true},
		{"[begin action -1]", -1, true},
		{"[Begin Action 5 sky]", 5, true},
		{"[Begin Action  5]", 5, true},
		{"[Begin Action x]", 0, true},
		{"[Begin  Action 5]", 5, false},
		{"[Begin Action5]", 5, false},
		{"[Begin Action]", 0, false},
	}
	for _, c := range cases {
		s := parseText(t, c.header+"\n1,2, 0,0, 3\n")
		_, read := s.Animations[c.number]
		if read != c.read || (!c.read && len(s.Animations) != 0) {
			t.Errorf("%q: animations %v; want action %d read: %v", c.header, s.Animations, c.number, c.read)
		}
	}
}

func TestParse_ActionWrittenTwice_TheFirstIsRead(t *testing.T) {
	text := "[Begin Action 14]\n1,0, 0,0, 7 ; one\n[Begin Action 14]\n2,0, 0,0, 9\n"
	s := parseText(t, text)
	if got := s.Animations[14].Frames[0].Time; got != 7 {
		t.Fatalf("time %d; want 7", got)
	}
	s.Animations[14].Frames[0].Time = 8
	got, err := SerializeDef([]byte(text), s)
	want := "[Begin Action 14]\n1,0, 0,0, 8 ; one\n[Begin Action 14]\n2,0, 0,0, 9\n"
	if err != nil || string(got) != want {
		t.Errorf("save = %q, %v; want %q", got, err, want)
	}
}

func TestParse_FrameLineWithTooFewFields_IsSkipped(t *testing.T) {
	s := parseText(t, "[Begin Action 1]\n1,0, 0,0\n2,0, 0,0, 9\n")
	frames := s.Animations[1].Frames
	if len(frames) != 1 || frames[0].Sprite.Group != 2 {
		t.Errorf("frames = %+v; want the second line only", frames)
	}
}

func TestParse_ModelOffsetAndScale_StopAtTheFirstPartThatIsNoNumber(t *testing.T) {
	s := parseText(t, "[BGdef]\nmodel = a.glb\n[Model]\noffset = 1,2\nscale = 2,x,4\n")
	m := s.Model
	if m.OffsetX != 1 || m.OffsetY != 2 || m.OffsetZ != 0 || m.ScaleX != 2 || m.ScaleY != 1 || m.ScaleZ != 1 {
		t.Errorf("model = %+v; want offset 1,2,0 and scale 2,1,1", m)
	}
}
