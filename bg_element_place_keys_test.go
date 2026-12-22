package stage

import (
	"bytes"
	"reflect"
	"testing"
)

func TestParse_ZoomDelta_ReadsBothValuesAndRepeatsAMissingSecondOne(t *testing.T) {
	// Ikemen GO copies the first value to the second when none is written
	// (stage.go:373-378 @ 54d4148a).
	both := firstElement(t, "[BG a]\ntype = normal\nzoomdelta = 0.25, 0.75\n")
	if both.ZoomDelta == nil || *both.ZoomDelta != [2]float64{0.25, 0.75} {
		t.Errorf("ZoomDelta = %v, want [0.25 0.75]", both.ZoomDelta)
	}
	single := firstElement(t, "[BG a]\ntype = normal\nzoomdelta = 0.5\n")
	if single.ZoomDelta == nil || *single.ZoomDelta != [2]float64{0.5, 0.5} {
		t.Errorf("ZoomDelta = %v, want [0.5 0.5]", single.ZoomDelta)
	}
	none := firstElement(t, "[BG a]\ntype = normal\n")
	if none.ZoomDelta != nil {
		t.Errorf("ZoomDelta = %v, want nil when the key is absent (Ikemen GO's 1,1)", none.ZoomDelta)
	}
}

func TestParse_Width_ReadsTheTopAndBottomWidthsOfAParallaxElement(t *testing.T) {
	el := firstElement(t, "[BG a]\ntype = parallax\nwidth = 200, 100\n")
	if el.WidthTop != 200 || el.WidthBottom != 100 {
		t.Errorf("Width = %d,%d, want 200,100", el.WidthTop, el.WidthBottom)
	}
	other := firstElement(t, "[BG a]\ntype = normal\nwidth = 200, 100\n")
	if other.WidthTop != 0 || other.WidthBottom != 0 {
		t.Errorf("Width = %d,%d, want 0,0: Ikemen GO reads it for a parallax element only (stage.go:442)", other.WidthTop, other.WidthBottom)
	}
}

func TestSerialize_ZoomDeltaAndWidth_SurviveARoundTrip(t *testing.T) {
	src := "[BG a]\ntype = parallax\nspriteno = 0,0\nwidth = 200,100\nzoomdelta = 0.25,0.75\n"
	var out bytes.Buffer
	if err := Serialize(&out, mustParseString(t, src)); err != nil {
		t.Fatal(err)
	}
	back := mustParseString(t, out.String())
	want := mustParseString(t, src)
	if !reflect.DeepEqual(back.Elements, want.Elements) {
		t.Errorf("round trip changed the element:\n got %+v\nwant %+v", back.Elements, want.Elements)
	}
}
