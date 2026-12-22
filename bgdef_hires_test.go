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
