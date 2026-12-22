package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// verticalFollowOf returns the value Ikemen GO would use: the key's value, or
// its 0.2 default (camera.go:81) when the key is absent.
func verticalFollowOf(t *testing.T, s Stage) (value float64, written bool) {
	t.Helper()
	if s.BGdef.VerticalFollow == nil {
		return DefaultVerticalFollow, false
	}
	return *s.BGdef.VerticalFollow, true
}

func TestParse_VerticalFollowAndFloorTension_ReadTheWrittenValues(t *testing.T) {
	s := mustParseString(t, "[Camera]\nverticalfollow = 0.35\nfloortension = 24\n")
	got, written := verticalFollowOf(t, s)
	if !written || got != 0.35 {
		t.Errorf("VerticalFollow = %v (written %v), want 0.35 written", got, written)
	}
	if s.BGdef.FloorTension != 24 {
		t.Errorf("FloorTension = %d, want 24", s.BGdef.FloorTension)
	}
}

func TestParse_VerticalFollowKeyIsCaseInsensitiveAndAcceptsAnInteger(t *testing.T) {
	s := mustParseString(t, "[Camera]\nVerticalFollow = 1\nFloorTension = -8\n")
	got, _ := verticalFollowOf(t, s)
	if got != 1 || s.BGdef.FloorTension != -8 {
		t.Errorf("VerticalFollow/FloorTension = %v/%d, want 1/-8", got, s.BGdef.FloorTension)
	}
}

func TestParse_CameraSectionWithoutTheKeys_LeavesIkemenDefaults(t *testing.T) {
	s := mustParseString(t, "[Camera]\nboundleft = -10\n")
	if s.BGdef.VerticalFollow != nil {
		t.Errorf("VerticalFollow = %v, want nil (absent key: Ikemen GO's 0.2 applies)", *s.BGdef.VerticalFollow)
	}
	if s.BGdef.FloorTension != 0 {
		t.Errorf("FloorTension = %d, want 0", s.BGdef.FloorTension)
	}
}

func TestParse_NoCameraSection_VerticalFollowStillMeansIkemenDefault(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nzoffset = 200\n")
	if s.BGdef.VerticalFollow != nil {
		t.Errorf("VerticalFollow = %v, want nil: Ikemen GO uses 0.2 with no [Camera] section too (camera.go:81)", *s.BGdef.VerticalFollow)
	}
	if DefaultVerticalFollow != 0.2 {
		t.Errorf("DefaultVerticalFollow = %v, want 0.2", DefaultVerticalFollow)
	}
	if s.BGdef.FloorTension != 0 {
		t.Errorf("FloorTension = %d, want 0", s.BGdef.FloorTension)
	}
}

func TestParse_ExplicitZeroVerticalFollow_IsKeptDistinctFromAbsent(t *testing.T) {
	s := mustParseString(t, "[Camera]\nverticalfollow = 0\n")
	got, written := verticalFollowOf(t, s)
	if !written || got != 0 {
		t.Errorf("VerticalFollow = %v (written %v), want a written 0", got, written)
	}
}

func TestParse_MalformedVerticalFollowAndFloorTension_ReadZeroLikeEveryNumber(t *testing.T) {
	s := mustParseString(t, "[Camera]\nverticalfollow = abc\nfloortension = x9\n")
	got, written := verticalFollowOf(t, s)
	if !written || got != 0 {
		t.Errorf("VerticalFollow = %v (written %v), want a written 0 (ReadF32 reads a non-number as 0)", got, written)
	}
	if s.BGdef.FloorTension != 0 {
		t.Errorf("FloorTension = %d, want 0", s.BGdef.FloorTension)
	}
}

func TestParse_BlankVerticalFollowAndFloorTension_KeepTheDefaults(t *testing.T) {
	s := mustParseString(t, "[Camera]\nverticalfollow =\nfloortension = ,\n")
	if s.BGdef.VerticalFollow != nil || s.BGdef.FloorTension != 0 {
		t.Errorf("blank values: got %v/%d, want nil/0 (a blank part writes nothing)", s.BGdef.VerticalFollow, s.BGdef.FloorTension)
	}
}

func TestParse_VerticalFollowWithTrailingTextAndList_ReadsTheLeadingNumber(t *testing.T) {
	s := mustParseString(t, "[Camera]\nverticalfollow = 0.5abc, 9\nfloortension = 7.9\n")
	got, _ := verticalFollowOf(t, s)
	if got != 0.5 {
		t.Errorf("VerticalFollow = %v, want 0.5", got)
	}
	if s.BGdef.FloorTension != 7 {
		t.Errorf("FloorTension = %d, want 7 (atoi keeps the whole part)", s.BGdef.FloorTension)
	}
}

func serializeToString(t *testing.T, s Stage) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	return buf.String()
}

func TestSerialize_VerticalFollowAndFloorTension_RoundTrip(t *testing.T) {
	s := mustParseString(t, "[Camera]\nverticalfollow = 0.35\nfloortension = 24\n")
	out := serializeToString(t, s)
	if !strings.Contains(out, "verticalfollow = 0.35\n") || !strings.Contains(out, "floortension = 24\n") {
		t.Fatalf("output lacks the keys:\n%s", out)
	}
	back := mustParseString(t, out)
	got, written := verticalFollowOf(t, back)
	if !written || got != 0.35 || back.BGdef.FloorTension != 24 {
		t.Errorf("after round trip: %v (written %v) / %d, want 0.35 / 24", got, written, back.BGdef.FloorTension)
	}
}

func TestSerialize_ExplicitZeroVerticalFollow_IsKept(t *testing.T) {
	out := serializeToString(t, mustParseString(t, "[Camera]\nverticalfollow = 0\n"))
	if !strings.Contains(out, "verticalfollow = 0\n") {
		t.Errorf("an explicit 0 turns the follow off and must be written:\n%s", out)
	}
}

func TestSerialize_StageWithoutTheKeys_WritesNeitherKey(t *testing.T) {
	for name, src := range map[string]string{
		"camera section": "[Camera]\nboundleft = -10\n",
		"no camera":      "[StageInfo]\nzoffset = 200\n",
	} {
		out := serializeToString(t, mustParseString(t, src))
		if strings.Contains(out, "verticalfollow") || strings.Contains(out, "floortension") {
			t.Errorf("%s: output gained a key (a written verticalfollow = 0 would stop the follow Ikemen GO gives at 0.2):\n%s", name, out)
		}
	}
	zero := serializeToString(t, Stage{})
	if strings.Contains(zero, "verticalfollow") || strings.Contains(zero, "floortension") {
		t.Errorf("a Stage built in code gained a key:\n%s", zero)
	}
}

func TestSerializeDef_UneditedStageWithTheKeys_IsByteIdentical(t *testing.T) {
	src := []byte("[Camera]\r\n; keep\r\nFloorTension = 24\r\nVerticalFollow=0.35\r\n")
	out, err := SerializeDef(src, mustParseBytes(t, src))
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	if !bytes.Equal(out, src) {
		t.Errorf("unedited stage changed:\n%q", out)
	}
}

func TestSerializeDef_StageEditedAfterAJSONRoundTrip_KeepsAnAbsentKeyAbsent(t *testing.T) {
	src := []byte("[Camera]\nboundleft = -10\n")
	s := mustParseBytes(t, src)
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var viaJSON Stage
	if err := json.Unmarshal(data, &viaJSON); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	viaJSON.BGdef.ZOffset = 5
	out, err := SerializeDef(src, viaJSON)
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	if strings.Contains(string(out), "verticalfollow") {
		t.Errorf("edited save gained verticalfollow:\n%s", out)
	}
}

func TestJSON_VerticalFollowAndFloorTension_ShapeForWASMConsumers(t *testing.T) {
	present, err := json.Marshal(mustParseString(t, "[Camera]\nverticalfollow = 0.35\nfloortension = 24\n"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{`"verticalFollow":0.35`, `"floorTension":24`} {
		if !bytes.Contains(present, []byte(want)) {
			t.Errorf("JSON lacks %s", want)
		}
	}
	absent, err := json.Marshal(mustParseString(t, "[Camera]\nboundleft = -10\n"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{`"verticalFollow":null`, `"floorTension":0`} {
		if !bytes.Contains(absent, []byte(want)) {
			t.Errorf("absent-key JSON lacks %s", want)
		}
	}
	var back Stage
	if err := json.Unmarshal(present, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.BGdef.VerticalFollow == nil || *back.BGdef.VerticalFollow != 0.35 || back.BGdef.FloorTension != 24 {
		t.Errorf("after JSON round trip: %+v", back.BGdef)
	}
}
