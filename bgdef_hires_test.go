package stage

import (
	"bytes"
	"strings"
	"testing"
)

func TestParse_HiresStage_ReadsTheFlagAndWhetherEachScaleWasWritten(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nhires = 1\nyscale = .4\n")
	if !s.BGdef.Hires {
		t.Error("Hires = false, want true")
	}
	if s.BGdef.XScaleWritten || !s.BGdef.YScaleWritten {
		t.Errorf("written flags x,y = %v,%v, want false,true", s.BGdef.XScaleWritten, s.BGdef.YScaleWritten)
	}
	plain := mustParseString(t, "[StageInfo]\nzoffset = 200\n")
	if plain.BGdef.Hires {
		t.Error("Hires = true, want false when the key is absent")
	}
}

func TestDrawScale_HiresDoublesOnlyAWrittenScale(t *testing.T) {
	// stage.go:1296-1307: an absent xscale is 1 whatever hires says; a written
	// one counts twice for a hires stage.
	s := mustParseString(t, "[StageInfo]\nhires = 1\nyscale = .4\n")
	x, y := s.BGdef.DrawScale()
	if x != 1 || y != 0.8 {
		t.Errorf("DrawScale = %v,%v, want 1,0.8", x, y)
	}
	flat := mustParseString(t, "[StageInfo]\nyscale = .4\n")
	x, y = flat.BGdef.DrawScale()
	if x != 1 || y != 0.4 {
		t.Errorf("DrawScale without hires = %v,%v, want 1,0.4", x, y)
	}
}

func TestSerialize_HiresStage_KeepsAnAbsentScaleAbsent(t *testing.T) {
	// Writing "xscale = 1" would make Ikemen GO draw the stage twice as large.
	src := "[StageInfo]\nhires = 1\nyscale = .4\n"
	var out bytes.Buffer
	if err := Serialize(&out, mustParseString(t, src)); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, "hires = 1") || !strings.Contains(text, "yscale = 0.4") || strings.Contains(text, "xscale") {
		t.Errorf("serialized stage info wrong:\n%s", text)
	}
	back := mustParseString(t, text)
	x, y := back.BGdef.DrawScale()
	if x != 1 || y != 0.8 {
		t.Errorf("DrawScale after a round trip = %v,%v, want 1,0.8", x, y)
	}
}

func TestResolveZOffset_HiresDoublesTheWrittenYScaleOfTheLinkedElement(t *testing.T) {
	src := "[StageInfo]\nzoffset = 100\nzoffsetlink = 7\nhires = 1\nyscale = .5\n[BGdef]\n[BG a]\ntype = normal\nid = 7\nstart = 0,40\n"
	s := mustParseString(t, src)
	// int(40 * (0.5*2)) = 40 on top of 100 (stage.go:1760).
	if s.BGdef.ResolvedZOffset != 140 {
		t.Errorf("ResolvedZOffset = %d, want 140", s.BGdef.ResolvedZOffset)
	}
}

// A scale written as 0 in [StageInfo] is 0 for Ikemen GO (src/stage.go:
// 1296-1307: only an absent key is 1): a stage made with `xscale = 0` and
// `yscale = 0` showed black with no fighter in the real program (stage-editor,
// Ikemen GO @ 54d4148a). Parse keeps that, and the layers are not drawn.
func TestParse_AStageScaleWrittenAsZero_IsZeroAndDrawsNothing(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nxscale = 0\nyscale = 0\n[BG a]\ntype = normal\nspriteno = 0,0\n")

	x, y := s.BGdef.DrawScale()
	if x != 0 || y != 0 {
		t.Fatalf("DrawScale = %v, %v, want 0, 0", x, y)
	}
	placed := PlaceBGElements(&s, []BGLayerState{{Visible: true, Enabled: true}}, []BGSprite{{Width: 8, Height: 8}}, BGCamera{Zoom: 1}, BGView{Width: 320, Height: 240}, nil)
	if placed[0].Drawn {
		t.Errorf("a layer of a stage drawn at scale 0 is drawn: %+v", placed[0])
	}
}

// A scale that is not written is 1, with a [StageInfo] section, without one,
// or built in code; a save of a stage built in code writes 1, not the 0 that
// drew nothing.
func TestAStageScaleNotWritten_IsOne_AndASaveWritesOne(t *testing.T) {
	for _, text := range []string{"", "[Info]\nname = \"x\"\n", "[StageInfo]\nzoffset = 1\n"} {
		x, y := mustParseString(t, text).BGdef.DrawScale()
		if x != 1 || y != 1 {
			t.Errorf("%q: DrawScale = %v, %v, want 1, 1", text, x, y)
		}
	}
	var out strings.Builder
	if err := Serialize(&out, Stage{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "xscale = 1\n") || !strings.Contains(out.String(), "yscale = 1\n") {
		t.Errorf("a stage built in code is saved with a scale that draws nothing:\n%s", out.String())
	}
	if strings.Contains(out.String(), "xscale = 0") {
		t.Errorf("xscale = 0 written:\n%s", out.String())
	}
}

func TestSerialize_AScaleWrittenAsZero_StaysZero(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nxscale = 0\nyscale = 0\n")
	var out strings.Builder
	if err := Serialize(&out, s); err != nil {
		t.Fatal(err)
	}
	back := mustParseString(t, out.String())
	if !back.BGdef.XScaleZero || !back.BGdef.YScaleZero {
		t.Errorf("a written 0 did not stay:\n%s", out.String())
	}
}
