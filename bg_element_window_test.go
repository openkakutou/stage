package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func firstElement(t *testing.T, src string) BGElement {
	t.Helper()
	s := mustParseString(t, src)
	if len(s.Elements) != 1 {
		t.Fatalf("got %d elements, want 1", len(s.Elements))
	}
	return s.Elements[0]
}

func TestParse_ParallaxYScaleDelta_ReadsTheValue(t *testing.T) {
	el := firstElement(t, "[BG far]\ntype = parallax\nyscaledelta = 1.1\n")
	if el.YScaleDelta != 1.1 {
		t.Errorf("YScaleDelta = %v, want 1.1", el.YScaleDelta)
	}
}

func TestParse_YScaleDeltaOnANonParallaxElement_IsNotRead(t *testing.T) {
	// Ikemen GO reads it only inside the parallax branch (stage.go:444-449).
	el := firstElement(t, "[BG near]\ntype = normal\nyscaledelta = 1.1\n")
	if el.YScaleDelta != 0 {
		t.Errorf("YScaleDelta = %v, want 0 for a normal element", el.YScaleDelta)
	}
}

func TestParse_Window_ReadsFourValuesAndKeepsAnAbsentOneNil(t *testing.T) {
	el := firstElement(t, "[BG a]\ntype = normal\nwindow = 0,0, 639, 479\n")
	if el.Window == nil || *el.Window != [4]int{0, 0, 639, 479} {
		t.Errorf("Window = %v, want [0 0 639 479]", el.Window)
	}
	none := firstElement(t, "[BG a]\ntype = normal\n")
	if none.Window != nil {
		t.Errorf("Window = %v, want nil when the key is absent (Ikemen GO's full-screen rectangle)", none.Window)
	}
}

func TestParse_WindowWithFewerThanFourValues_IsIgnored(t *testing.T) {
	// "Mugen only accepts these when they do have at least 4 values"
	// (stage.go:471-472, common.go:1170-1190).
	for _, value := range []string{"1,2,3", "1,,3,4", "5"} {
		el := firstElement(t, "[BG a]\ntype = normal\nwindow = "+value+"\n")
		if el.Window != nil {
			t.Errorf("window = %q: Window = %v, want nil", value, *el.Window)
		}
	}
}

func TestParse_WindowWithMoreThanFourValues_ReadsTheFirstFour(t *testing.T) {
	el := firstElement(t, "[BG a]\ntype = normal\nwindow = 1,2,3,4,5\n")
	if el.Window == nil || *el.Window != [4]int{1, 2, 3, 4} {
		t.Errorf("Window = %v, want [1 2 3 4]", el.Window)
	}
}

func TestParse_WindowListStopsAtAPieceWithWhitespace_KeepsTheRectangleDefault(t *testing.T) {
	// readI32ForStage ends the list after a piece that still holds whitespace
	// (common.go:1150-1166), so the last two keep the default rectangle
	// -32768,-32768,65535,65535 (stage.go:192).
	el := firstElement(t, "[BG a]\ntype = normal\nwindow = 1,2 x,3,4\n")
	if el.Window == nil || *el.Window != [4]int{1, 2, 65535, 65535} {
		t.Errorf("Window = %v, want [1 2 65535 65535]", el.Window)
	}
}

func TestParse_WindowDelta_ReadsOneOrTwoValues(t *testing.T) {
	two := firstElement(t, "[BG a]\ntype = normal\nwindowdelta = 0.5,0.25\n")
	if two.WindowDeltaX != 0.5 || two.WindowDeltaY != 0.25 {
		t.Errorf("WindowDelta = %v,%v, want 0.5,0.25", two.WindowDeltaX, two.WindowDeltaY)
	}
	one := firstElement(t, "[BG a]\ntype = normal\nwindowdelta = 0.5\n")
	if one.WindowDeltaX != 0.5 || one.WindowDeltaY != 0 {
		t.Errorf("WindowDelta = %v,%v, want 0.5,0 (the second part keeps its default)", one.WindowDeltaX, one.WindowDeltaY)
	}
}

func TestParse_WindowOnADummyElement_IsRead(t *testing.T) {
	el := firstElement(t, "[BG a]\ntype = dummy\nwindow = 1,2,3,4\nwindowdelta = 1,1\n")
	if el.Window == nil || *el.Window != [4]int{1, 2, 3, 4} || el.WindowDeltaX != 1 {
		t.Errorf("dummy element: Window/WindowDelta = %v/%v", el.Window, el.WindowDeltaX)
	}
}

func TestParse_WindowOnAnUntypedElement_IsNotRead(t *testing.T) {
	el := firstElement(t, "[BG a]\nwindow = 1,2,3,4\n")
	if el.Window != nil {
		t.Errorf("Window = %v, want nil for an untyped element", *el.Window)
	}
}

const windowedElements = "[BG far]\ntype = parallax\nspriteno = 1,0\nyscaledelta = 1.1\nwindow = 0,0,639,479\nwindowdelta = 0.5,0.25\n"

func TestSerialize_LayerKeys_RoundTrip(t *testing.T) {
	out := serializeToString(t, mustParseString(t, windowedElements))
	for _, want := range []string{"yscaledelta = 1.1\n", "window = 0,0,639,479\n", "windowdelta = 0.5,0.25\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	back := firstElement(t, out)
	want := firstElement(t, windowedElements)
	gotJSON, _ := json.Marshal(back)
	wantJSON, _ := json.Marshal(want)
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Errorf("after round trip:\n%s\nwant\n%s", gotJSON, wantJSON)
	}
}

func TestSerialize_ElementWithoutLayerKeys_WritesNoneOfThem(t *testing.T) {
	out := serializeToString(t, mustParseString(t, "[BG far]\ntype = parallax\nspriteno = 1,0\n"))
	for _, key := range []string{"yscaledelta", "window"} {
		if strings.Contains(out, key) {
			t.Errorf("output gained %q (an absent window is the full-screen default, not a written rectangle):\n%s", key, out)
		}
	}
}

func TestSerializeDef_UneditedElementWithLayerKeys_IsByteIdentical(t *testing.T) {
	src := []byte("[BG far]\r\ntype=parallax\r\nYScaleDelta = 1.1\r\nWindow = 0,0, 639, 479\r\nwindowdelta = 0.5\r\n")
	out, err := SerializeDef(src, mustParseBytes(t, src))
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	if !bytes.Equal(out, src) {
		t.Errorf("unedited stage changed:\n%q", out)
	}
}

func TestJSON_LayerKeys_ShapeForWASMConsumers(t *testing.T) {
	present, err := json.Marshal(firstElement(t, windowedElements))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{`"yScaleDelta":1.1`, `"window":[0,0,639,479]`, `"windowDeltaX":0.5`, `"windowDeltaY":0.25`} {
		if !bytes.Contains(present, []byte(want)) {
			t.Errorf("JSON lacks %s in %s", want, present)
		}
	}
	absent, err := json.Marshal(firstElement(t, "[BG far]\ntype = parallax\n"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !bytes.Contains(absent, []byte(`"window":null`)) {
		t.Errorf("absent window JSON lacks \"window\":null in %s", absent)
	}
}

func TestParse_ParallaxYScaleStart_ReadsTheValueAndKeepsAbsentNil(t *testing.T) {
	// yscalestart is read for a parallax element, default 100 (stage.go:181, 447).
	el := firstElement(t, "[BG far]\ntype = parallax\nyscalestart = 450\nyscaledelta = 1.1\n")
	if el.YScaleStart == nil || *el.YScaleStart != 450 {
		t.Errorf("YScaleStart = %v, want 450", el.YScaleStart)
	}
	none := firstElement(t, "[BG far]\ntype = parallax\n")
	if none.YScaleStart != nil {
		t.Errorf("YScaleStart = %v, want nil (absent: Ikemen GO's 100 applies)", *none.YScaleStart)
	}
	if DefaultYScaleStart != 100 {
		t.Errorf("DefaultYScaleStart = %v, want 100", DefaultYScaleStart)
	}
}

func TestParse_YScaleStartOnANonParallaxElement_IsNotRead(t *testing.T) {
	el := firstElement(t, "[BG near]\ntype = normal\nyscalestart = 450\n")
	if el.YScaleStart != nil {
		t.Errorf("YScaleStart = %v, want nil for a normal element", *el.YScaleStart)
	}
}

func TestSerialize_YScaleStart_WrittenOnlyWhenPresent(t *testing.T) {
	out := serializeToString(t, mustParseString(t, "[BG far]\ntype = parallax\nspriteno = 1,0\nyscalestart = 450\n"))
	if !strings.Contains(out, "yscalestart = 450\n") {
		t.Errorf("output lacks yscalestart = 450:\n%s", out)
	}
	if got := firstElement(t, out).YScaleStart; got == nil || *got != 450 {
		t.Errorf("after round trip YScaleStart = %v, want 450", got)
	}
	plain := serializeToString(t, mustParseString(t, "[BG far]\ntype = parallax\nspriteno = 1,0\n"))
	if strings.Contains(plain, "yscalestart") {
		t.Errorf("an absent yscalestart must stay absent:\n%s", plain)
	}
}
