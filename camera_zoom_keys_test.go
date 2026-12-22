package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const zoomKeys = "[Camera]\nstartzoom = 0.8\nzoomanchor = bottom\nzoomindelay = 12\nzoominspeed = 0.5\n" +
	"zoomoutspeed = 0.25\nboundhighzoomdelta = 0.75\nverticalfollowzoomdelta = 0.3\ntensionvel = 2.5\nautocenter = 1\n"

func TestParse_ZoomKeys_ReadTheWrittenValues(t *testing.T) {
	b := mustParseString(t, zoomKeys).BGdef
	floats := map[string]struct {
		got  *float64
		want float64
	}{
		"StartZoom":          {b.StartZoom, 0.8},
		"ZoomInDelay":        {b.ZoomInDelay, 12},
		"ZoomInSpeed":        {b.ZoomInSpeed, 0.5},
		"ZoomOutSpeed":       {b.ZoomOutSpeed, 0.25},
		"BoundHighZoomDelta": {b.BoundHighZoomDelta, 0.75},
		"TensionVel":         {b.TensionVel, 2.5},
	}
	for name, f := range floats {
		if f.got == nil || *f.got != f.want {
			t.Errorf("%s = %v, want %v", name, f.got, f.want)
		}
	}
	if b.ZoomAnchorBottom == nil || !*b.ZoomAnchorBottom {
		t.Errorf("ZoomAnchorBottom = %v, want true", b.ZoomAnchorBottom)
	}
	if b.VerticalFollowZoomDelta != 0.3 || !b.AutoCenter {
		t.Errorf("VerticalFollowZoomDelta/AutoCenter = %v/%v, want 0.3/true", b.VerticalFollowZoomDelta, b.AutoCenter)
	}
}

func TestParse_ZoomKeysAbsent_StayAbsentWithOrWithoutCameraSection(t *testing.T) {
	for name, src := range map[string]string{
		"camera section": "[Camera]\nboundleft = -10\n",
		"no camera":      "[StageInfo]\nzoffset = 200\n",
	} {
		b := mustParseString(t, src).BGdef
		if b.StartZoom != nil || b.ZoomAnchorBottom != nil || b.ZoomInDelay != nil || b.ZoomInSpeed != nil ||
			b.ZoomOutSpeed != nil || b.BoundHighZoomDelta != nil || b.TensionVel != nil {
			t.Errorf("%s: a zoom key is not nil: %+v", name, b)
		}
		if b.VerticalFollowZoomDelta != 0 || b.AutoCenter {
			t.Errorf("%s: VerticalFollowZoomDelta/AutoCenter = %v/%v, want 0/false", name, b.VerticalFollowZoomDelta, b.AutoCenter)
		}
	}
}

func TestParse_ZoomAnchor_OnlyBottomIsBottomAndAnEmptyValueIsWritten(t *testing.T) {
	for value, want := range map[string]bool{"bottom": true, "\"Bottom\"": true, "top": false, "": false} {
		b := mustParseString(t, "[Camera]\nzoomanchor = "+value+"\n").BGdef
		if b.ZoomAnchorBottom == nil || *b.ZoomAnchorBottom != want {
			t.Errorf("zoomanchor = %q: ZoomAnchorBottom = %v, want written %v", value, b.ZoomAnchorBottom, want)
		}
	}
}

func TestParse_ExplicitZeroZoomSpeedAndTensionVel_AreKeptDistinctFromAbsent(t *testing.T) {
	b := mustParseString(t, "[Camera]\nzoominspeed = 0\ntensionvel = 0\nstartzoom = 0\n").BGdef
	if b.ZoomInSpeed == nil || b.TensionVel == nil || b.StartZoom == nil {
		t.Errorf("a written 0 must be non-nil: %v %v %v", b.ZoomInSpeed, b.TensionVel, b.StartZoom)
	}
}

func TestParse_Tension_AWrittenZeroIsToldFromAnAbsentOne(t *testing.T) {
	// Ikemen GO's tension default is 50 whether or not there is a [Camera]
	// section (camera.go:85) and a written 0 means no tension (camera.go:361).
	cases := map[string]int{
		"[Camera]\ntension = 0\n":              0,
		"[Camera]\nboundleft = -1\n":           50,
		"[StageInfo]\nzoffset = 200\n":         50,
		"[Camera]\ntension = -5\n":             -5,
		"[Camera]\ntension = 0\ntension = 9\n": 0,
	}
	for src, want := range cases {
		if got := mustParseString(t, src).BGdef.Tension; got != want {
			t.Errorf("%q: Tension = %d, want %d", src, got, want)
		}
	}
}

func TestSerialize_StageWithoutACameraSection_KeepsIkemenTension(t *testing.T) {
	out := serializeToString(t, mustParseString(t, "[StageInfo]\nzoffset = 200\n"))
	if back := mustParseString(t, out).BGdef.Tension; back != 50 {
		t.Errorf("Tension after a save = %d, want 50 (a written tension = 0 would change the camera):\n%s", back, out)
	}
}

func TestSerialize_ZoomKeys_RoundTripAndAbsentStaysAbsent(t *testing.T) {
	out := serializeToString(t, mustParseString(t, zoomKeys))
	for _, want := range []string{
		"startzoom = 0.8\n", "zoomanchor = bottom\n", "zoomindelay = 12\n", "zoominspeed = 0.5\n",
		"zoomoutspeed = 0.25\n", "boundhighzoomdelta = 0.75\n", "verticalfollowzoomdelta = 0.3\n",
		"tensionvel = 2.5\n", "autocenter = 1\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	gotJSON, _ := json.Marshal(mustParseString(t, out).BGdef)
	wantJSON, _ := json.Marshal(mustParseString(t, zoomKeys).BGdef)
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Errorf("after round trip:\n%s\nwant\n%s", gotJSON, wantJSON)
	}
	plain := serializeToString(t, mustParseString(t, "[Camera]\nboundleft = -10\n"))
	for _, key := range []string{"startzoom", "zoomanchor", "zoomindelay", "zoominspeed", "zoomoutspeed", "boundhighzoomdelta", "verticalfollowzoomdelta", "tensionvel", "autocenter"} {
		if strings.Contains(plain, key) {
			t.Errorf("an absent key gained %q (under autozoom its absence selects another value):\n%s", key, plain)
		}
	}
}

func TestSerialize_ZoomAnchorWrittenAsTop_StaysWritten(t *testing.T) {
	out := serializeToString(t, mustParseString(t, "[Camera]\nautozoom = 1\nzoomanchor = top\n"))
	back := mustParseString(t, out).BGdef
	if back.ZoomAnchorBottom == nil || *back.ZoomAnchorBottom {
		t.Errorf("ZoomAnchorBottom = %v, want a written false (autozoom would otherwise anchor at the bottom)\n%s", back.ZoomAnchorBottom, out)
	}
}

func TestSerializeDef_UneditedStageWithZoomKeys_IsByteIdentical(t *testing.T) {
	src := []byte("[Camera]\r\n; keep\r\nStartZoom=0.8\r\nZoomAnchor = \"bottom\"\r\nautocenter = 1\r\n")
	out, err := SerializeDef(src, mustParseBytes(t, src))
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	if !bytes.Equal(out, src) {
		t.Errorf("unedited stage changed:\n%q", out)
	}
}

func TestJSON_ZoomKeys_ShapeForWASMConsumers(t *testing.T) {
	present, _ := json.Marshal(mustParseString(t, zoomKeys))
	for _, want := range []string{`"startZoom":0.8`, `"zoomAnchorBottom":true`, `"zoomInDelay":12`, `"zoomInSpeed":0.5`,
		`"zoomOutSpeed":0.25`, `"boundHighZoomDelta":0.75`, `"verticalFollowZoomDelta":0.3`, `"tensionVel":2.5`, `"autoCenter":true`} {
		if !bytes.Contains(present, []byte(want)) {
			t.Errorf("JSON lacks %s", want)
		}
	}
	absent, _ := json.Marshal(mustParseString(t, "[Camera]\nboundleft = -10\n"))
	for _, want := range []string{`"startZoom":null`, `"zoomAnchorBottom":null`, `"tensionVel":null`, `"autoCenter":false`} {
		if !bytes.Contains(absent, []byte(want)) {
			t.Errorf("absent-key JSON lacks %s", want)
		}
	}
}

func TestResolveCameraZoom_WithoutAutoZoom_UsesIkemenDefaultsAndTheWrittenValues(t *testing.T) {
	plain := ResolveCameraZoom(mustParseString(t, "[Camera]\nboundleft = -10\n").BGdef)
	want := CameraZoom{StartZoom: 1, ZoomIn: 1, ZoomOut: 1, InSpeed: 1, OutSpeed: 1}
	if plain != want {
		t.Errorf("defaults = %+v, want %+v (camera.go:78-93)", plain, want)
	}
	written := ResolveCameraZoom(mustParseString(t, zoomKeys+"zoomin = 1.5\nzoomout = 0.5\n").BGdef)
	want = CameraZoom{StartZoom: 0.8, ZoomIn: 1.5, ZoomOut: 0.5, AnchorBottom: true, InDelay: 12, InSpeed: 0.5, OutSpeed: 0.25, BoundHighZoomDelta: 0.75}
	if written != want {
		t.Errorf("written = %+v, want %+v", written, want)
	}
}

func TestResolveCameraZoom_AutoZoomAlone_AppliesTheLegacyRangeAndSpeeds(t *testing.T) {
	// stage.go:1423-1436: zoomin 1 stays 1 (LegacyZoomMax), zoomout 1 becomes
	// 5/8 (LegacyZoomMin, camera.go:124-125), the anchor is the bottom, delay
	// 25, both speeds 0.4 and boundhighzoomdelta 1.
	got := ResolveCameraZoom(mustParseString(t, "[Camera]\nautozoom = 1\n").BGdef)
	want := CameraZoom{StartZoom: 1, ZoomIn: 1, ZoomOut: 0.625, AnchorBottom: true, InDelay: 25, InSpeed: 0.4, OutSpeed: 0.4, BoundHighZoomDelta: 1}
	if got != want {
		t.Errorf("autozoom alone = %+v, want %+v", got, want)
	}
}

func TestResolveCameraZoom_AutoZoomWithSomeKeysWritten_KeepsTheWrittenOnes(t *testing.T) {
	// The written keys are read after the autozoom defaults (stage.go:1432-1435):
	// they win, and only the absent ones take the autozoom value.
	src := "[Camera]\nautozoom = 1\nzoomin = 1.5\nzoomanchor = top\nzoomindelay = 10\nzoomoutspeed = 0\n"
	got := ResolveCameraZoom(mustParseString(t, src).BGdef)
	want := CameraZoom{StartZoom: 1, ZoomIn: 1.5, ZoomOut: 0.625, AnchorBottom: false, InDelay: 10, InSpeed: 0.4, OutSpeed: 0, BoundHighZoomDelta: 1}
	if got != want {
		t.Errorf("autozoom with keys = %+v, want %+v", got, want)
	}
}

func TestResolveCameraZoom_AutoZoomWithAZoomOutOfOne_StillTakesTheLegacyRange(t *testing.T) {
	// The test is on the value 1, not on the key being absent (stage.go:1424-1429).
	got := ResolveCameraZoom(mustParseString(t, "[Camera]\nautozoom = 1\nzoomout = 1\nzoomin = 1\n").BGdef)
	if got.ZoomOut != 0.625 || got.ZoomIn != 1 {
		t.Errorf("ZoomIn/ZoomOut = %v/%v, want 1/0.625", got.ZoomIn, got.ZoomOut)
	}
}
