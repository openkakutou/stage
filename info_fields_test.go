package stage

import (
	"strings"
	"testing"
)

func TestParse_DisplayNameAndVersions_AreGivenAsWritten(t *testing.T) {
	s := mustParseString(t, "[Info]\nname = \"a\"\ndisplayname = \"Shown\"\nmugenversion = 1.0\nikemenversion = 0.99.2\n")
	if s.DisplayName != "Shown" || s.MugenVersion != "1.0" || s.IkemenVersion != "0.99.2" {
		t.Errorf("got %q, %q, %q", s.DisplayName, s.MugenVersion, s.IkemenVersion)
	}
}

func TestStage_Versions_AreReadAsIkemenGOReadsThem(t *testing.T) {
	cases := []struct {
		mugen, ikemen string
		wantMugen     [2]int
		wantIkemen    [3]int
	}{
		{"", "", [2]int{0, 5}, [3]int{}},
		{"1.0", "", [2]int{1, 0}, [3]int{}},
		{" 1 . 1 ", "1.0.5.7", [2]int{1, 1}, [3]int{1, 0, 5}},
		{"1", "1", [2]int{1, 0}, [3]int{1, 0, 0}},
		{"1.2", "0.99rc", [2]int{0, 5}, [3]int{}},
		{"1.1.x", "1.x.3", [2]int{1, 1}, [3]int{1, 0, 0}},
		{"04,14,2001", "-1", [2]int{0, 5}, [3]int{}},
		// Quotes are not taken out of a version.
		{`"1.1"`, `"1.0"`, [2]int{0, 5}, [3]int{}},
	}
	for _, c := range cases {
		s := mustParseString(t, "[Info]\nmugenversion = "+c.mugen+"\nikemenversion = "+c.ikemen+"\n")
		mugen, ikemen := s.Versions()
		if mugen != c.wantMugen || ikemen != c.wantIkemen {
			t.Errorf("%q, %q: %v, %v; want %v, %v", c.mugen, c.ikemen, mugen, ikemen, c.wantMugen, c.wantIkemen)
		}
	}
}

func TestResolveScaling_IsTheDefaultOnAMugen1Stage(t *testing.T) {
	const scaling = "[Scaling]\ntopz = 1\nbotz = 50\ntopscale = 1\nbotscale = 1.2\n"
	written := Scaling{DepthToScreen: 1, TopZ: 1, BottomZ: 50, TopScale: 1, BottomScale: 1.2}
	for versions, want := range map[string]Scaling{
		"":                                      written,
		"mugenversion = 1.0\n":                  DefaultScaling(),
		"mugenversion = 1.1\nikemenversion = 1": written,
		"mugenversion = 1.1\nikemenversion = 0.99": DefaultScaling(),
	} {
		s := mustParseString(t, "[Info]\n"+versions+"\n"+scaling)
		if s.Scaling != written {
			t.Errorf("%q: Scaling = %+v; want it as written", versions, s.Scaling)
		}
		if got := ResolveScaling(s); got != want {
			t.Errorf("%q: ResolveScaling = %+v; want %+v", versions, got, want)
		}
	}
}

func TestParse_ClearColor_IsReadAsIkemenGODrawsIt(t *testing.T) {
	cases := map[string]RGB{
		"":                               {},
		"bgclearcolor =\n":               {},
		"bgclearcolor = 255, 255, 255\n": {255, 255, 255},
		"bgclearcolor = 200\n":           {200, 0, 0},
		"bgclearcolor = 1 ,2,3\n":        {1, 0, 0},
		"bgclearcolor = 256,-1,511\n":    {0, 255, 255},
	}
	for line, want := range cases {
		s := mustParseString(t, "[BGdef]\n"+line)
		if s.BGdef.ClearColor != want {
			t.Errorf("%q: %+v; want %+v", line, s.BGdef.ClearColor, want)
		}
	}
	s := mustParseString(t, "[StageInfo]\nbgclearcolor = 1,2,3\n[BGdef]\ndebugbg = 1\n")
	if s.BGdef.ClearColor != (RGB{}) || !s.BGdef.DebugBG {
		t.Errorf("BGdef = %+v; want no colour and DebugBG", s.BGdef)
	}
}

func TestSerializeDef_ClearColorOfAStageWithout_AddsItsLine(t *testing.T) {
	original := "[BGdef]\nspr = a.sff\n\n[BG a]\ntype = normal\n"
	s := mustParseString(t, original)
	s.BGdef.ClearColor = RGB{204, 197, 153}
	got, err := SerializeDef([]byte(original), s)
	want := "[BGdef]\nspr = a.sff\nbgclearcolor = 204,197,153\n\n[BG a]\ntype = normal\n"
	if err != nil || string(got) != want {
		t.Errorf("save = %q, %v; want %q", got, err, want)
	}
}

func TestSerialize_NewStage_WritesVersionsClearColorAndDisplayName(t *testing.T) {
	s := Stage{Name: "a", DisplayName: "b", MugenVersion: "1.0", IkemenVersion: "1.0"}
	s.BGdef.ClearColor = RGB{1, 2, 3}
	var out strings.Builder
	err := Serialize(&out, s)
	if err != nil {
		t.Fatal(err)
	}
	again := mustParseString(t, out.String())
	if again.DisplayName != "b" || again.MugenVersion != "1.0" || again.IkemenVersion != "1.0" || again.BGdef.ClearColor != s.BGdef.ClearColor || again.BGdef.RoundPos {
		t.Errorf("read back %+v from\n%s", again, out.String())
	}
}

func TestSerializeDef_RoundPosOfAStageWithoutVersion_IsWrittenAsItsKey(t *testing.T) {
	original := "[Info]\nname = \"a\"\n[BGdef]\nspr = a.sff\n"
	s := mustParseString(t, original)
	s.BGdef.RoundPos = false
	got, err := SerializeDef([]byte(original), s)
	want := original + "roundpos = 0\n"
	if err != nil || string(got) != want {
		t.Errorf("save = %q, %v; want %q", got, err, want)
	}
}

// Ikemen GO works the rounding out inside its [Info] branch (src/stage.go:
// 1218-1237 @ 54d4148a), so a file without one does not floor.
func TestParse_StageWithoutInfo_DoesNotFloorTheCamera(t *testing.T) {
	const original = "[BGdef]\nspr = a.sff\n\n[Camera]\nboundleft = -7\n"
	s := mustParseString(t, original)
	if s.BGdef.RoundPos {
		t.Fatal("RoundPos = true; want false")
	}
	s.CameraBounds.Left = -8
	got, err := SerializeDef([]byte(original), s)
	want := strings.Replace(original, "-7", "-8", 1)
	if err != nil || string(got) != want {
		t.Errorf("camera edited: %q, %v; want %q", got, err, want)
	}
	// An [Info] without a version would floor it: the save says it does not.
	s = mustParseString(t, original)
	s.Name = "a"
	got, err = SerializeDef([]byte(original), s)
	want = "[Info]\nname = \"a\"\n\n[BGdef]\nspr = a.sff\nroundpos = 0\n\n[Camera]\nboundleft = -7\n"
	if err != nil || string(got) != want {
		t.Errorf("name given: %q, %v; want %q", got, err, want)
	}
}

func TestParse_PlayerStartZ_PartnersStartAtTheDepthOfTheirSide(t *testing.T) {
	s := mustParseString(t, "[PlayerInfo]\np1startz = 15\np2startz = 7\np5startz = 3\n")
	want := PlayerStartZ{P1: 15, P2: 7, P3: 15, P4: 7, P5: 3, P6: 7, P7: 15, P8: 7}
	if s.PlayerStartZ != want {
		t.Errorf("PlayerStartZ = %+v; want %+v", s.PlayerStartZ, want)
	}
}

func TestHasBGDef_TellsAStageAsParseFindsItsSection(t *testing.T) {
	cases := map[string]bool{
		"[Info]\n[BGdef] ; c\n":       true,
		byteOrderMark + "[BGDEF]\n":   true,
		"; [BGdef]\n[Info]\n":         false,
		"[Info]\nname = [bgdef]\n":    false,
		"[BGdef\n":                    false,
		"[Files]\ncns = a.cns\n":      false,
		"":                            false,
		"[TitleBGdef]\nspr = a.sff\n": false,
	}
	for text, want := range cases {
		if got := HasBGDef([]byte(text)); got != want {
			t.Errorf("HasBGDef(%q) = %v; want %v", text, got, want)
		}
	}
}
