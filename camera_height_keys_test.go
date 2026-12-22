package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const allHeightKeys = "[Camera]\n" +
	"tensionlow = 120\ntensionhigh = 420\n" +
	"overdrawhigh = 100\noverdrawlow = 90\n" +
	"cuthigh = 35\ncutlow = 25\n" +
	"yscrollspeed = 0.5\nlowestcap = 1\n" +
	"zboundtop = -30\nzboundbot = 40\nautozoom = 1\n"

func TestParse_HeightKeys_ReadTheWrittenValues(t *testing.T) {
	b := mustParseString(t, allHeightKeys).BGdef
	if b.TensionLow == nil || *b.TensionLow != 120 {
		t.Errorf("TensionLow = %v, want 120", b.TensionLow)
	}
	if b.TensionHigh != 420 {
		t.Errorf("TensionHigh = %d, want 420", b.TensionHigh)
	}
	if b.OverdrawHigh != 100 || b.OverdrawLow != 90 {
		t.Errorf("OverdrawHigh/Low = %d/%d, want 100/90", b.OverdrawHigh, b.OverdrawLow)
	}
	if b.CutHigh != 35 {
		t.Errorf("CutHigh = %d, want 35", b.CutHigh)
	}
	if b.CutLow == nil || *b.CutLow != 25 {
		t.Errorf("CutLow = %v, want 25", b.CutLow)
	}
	if b.YScrollSpeed == nil || *b.YScrollSpeed != 0.5 {
		t.Errorf("YScrollSpeed = %v, want 0.5", b.YScrollSpeed)
	}
	if !b.LowestCap || !b.AutoZoom {
		t.Errorf("LowestCap/AutoZoom = %v/%v, want true/true", b.LowestCap, b.AutoZoom)
	}
	if b.ZBoundTop != -30 || b.ZBoundBot != 40 {
		t.Errorf("ZBoundTop/Bot = %d/%d, want -30/40", b.ZBoundTop, b.ZBoundBot)
	}
}

func TestParse_HeightKeysAbsent_StayAbsentWithOrWithoutCameraSection(t *testing.T) {
	for name, src := range map[string]string{
		"camera section": "[Camera]\nboundleft = -10\n",
		"no camera":      "[StageInfo]\nzoffset = 200\n",
	} {
		b := mustParseString(t, src).BGdef
		if b.TensionLow != nil || b.CutLow != nil || b.YScrollSpeed != nil {
			t.Errorf("%s: TensionLow/CutLow/YScrollSpeed = %v/%v/%v, want nil (absent: Ikemen GO's own mode or default applies)", name, b.TensionLow, b.CutLow, b.YScrollSpeed)
		}
		if b.TensionHigh != 0 || b.OverdrawHigh != 0 || b.OverdrawLow != 0 || b.CutHigh != 0 ||
			b.ZBoundTop != 0 || b.ZBoundBot != 0 || b.LowestCap || b.AutoZoom {
			t.Errorf("%s: a height key is not at its zero value: %+v", name, b)
		}
	}
	if DefaultYScrollSpeed != 1 {
		t.Errorf("DefaultYScrollSpeed = %v, want 1 (camera.go:92)", DefaultYScrollSpeed)
	}
}

func TestParse_ExplicitZeroTensionLowAndCutLow_AreKeptDistinctFromAbsent(t *testing.T) {
	b := mustParseString(t, "[Camera]\ntensionlow = 0\ncutlow = 0\nyscrollspeed = 0\n").BGdef
	if b.TensionLow == nil || *b.TensionLow != 0 {
		t.Errorf("TensionLow = %v, want a written 0 (writing the key switches the follow mode)", b.TensionLow)
	}
	if b.CutLow == nil || *b.CutLow != 0 {
		t.Errorf("CutLow = %v, want a written 0", b.CutLow)
	}
	if b.YScrollSpeed == nil || *b.YScrollSpeed != 0 {
		t.Errorf("YScrollSpeed = %v, want a written 0", b.YScrollSpeed)
	}
}

func TestParse_TensionHighBeforeTensionLow_ReadsBoth(t *testing.T) {
	b := mustParseString(t, "[Camera]\ntensionhigh = 90\ntensionlow = 20\n").BGdef
	if b.TensionLow == nil || *b.TensionLow != 20 || b.TensionHigh != 90 {
		t.Errorf("TensionLow/High = %v/%d, want 20/90", b.TensionLow, b.TensionHigh)
	}
}

func TestParse_BlankPartsOfHeightKeys_FollowReadI32Presence(t *testing.T) {
	// ReadI32 reports the key present for any non-empty value, "," included,
	// and then leaves the field at 0 (stage.go:1442, common.go:1102-1116).
	b := mustParseString(t, "[Camera]\ntensionlow = ,\ncutlow = ,\nyscrollspeed =\n").BGdef
	if b.TensionLow == nil || *b.TensionLow != 0 {
		t.Errorf("TensionLow = %v, want a present 0 for the value \",\"", b.TensionLow)
	}
	if b.CutLow != nil {
		t.Errorf("CutLow = %v, want nil: \",\" writes nothing, so cutlow keeps Ikemen GO's computed default", b.CutLow)
	}
	if b.YScrollSpeed != nil {
		t.Errorf("YScrollSpeed = %v, want nil for an empty value", b.YScrollSpeed)
	}
	empty := mustParseString(t, "[Camera]\ntensionlow =\n").BGdef
	if empty.TensionLow != nil {
		t.Errorf("TensionLow = %v, want nil for an empty value (the mode does not switch)", empty.TensionLow)
	}
}

func TestParse_HeightKeysReadLikeEveryNumber_KeyCaseTrailingTextAndBools(t *testing.T) {
	b := mustParseString(t, "[Camera]\nOverdrawHigh = 12px\nCutHigh = 3.9\nLowestCap = 2\nAutoZoom = abc\nZBoundTop = x\n").BGdef
	if b.OverdrawHigh != 12 {
		t.Errorf("OverdrawHigh = %d, want 12", b.OverdrawHigh)
	}
	if b.CutHigh != 3 {
		t.Errorf("CutHigh = %d, want 3 (atoi keeps the whole part)", b.CutHigh)
	}
	if !b.LowestCap {
		t.Errorf("LowestCap = false, want true (ReadBool is Atoi != 0)")
	}
	if b.AutoZoom {
		t.Errorf("AutoZoom = true, want false (a non-number reads 0)")
	}
	if b.ZBoundTop != 0 {
		t.Errorf("ZBoundTop = %d, want 0", b.ZBoundTop)
	}
}

func TestSerialize_HeightKeys_RoundTrip(t *testing.T) {
	out := serializeToString(t, mustParseString(t, allHeightKeys))
	for _, want := range []string{
		"tensionlow = 120\n", "tensionhigh = 420\n", "overdrawhigh = 100\n", "overdrawlow = 90\n",
		"cuthigh = 35\n", "cutlow = 25\n", "yscrollspeed = 0.5\n", "lowestcap = 1\n",
		"zboundtop = -30\n", "zboundbot = 40\n", "autozoom = 1\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	back := mustParseString(t, out).BGdef
	want := mustParseString(t, allHeightKeys).BGdef
	gotJSON, _ := json.Marshal(back)
	wantJSON, _ := json.Marshal(want)
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Errorf("after round trip:\n%s\nwant\n%s", gotJSON, wantJSON)
	}
}

func TestSerialize_ExplicitZeroTensionLowAndCutLow_AreWritten(t *testing.T) {
	out := serializeToString(t, mustParseString(t, "[Camera]\ntensionlow = 0\ncutlow = 0\nyscrollspeed = 0\n"))
	for _, want := range []string{"tensionlow = 0\n", "cutlow = 0\n", "yscrollspeed = 0\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("an explicit value must be written, output lacks %q:\n%s", want, out)
		}
	}
}

func TestSerialize_StageWithoutHeightKeys_WritesNoneOfThem(t *testing.T) {
	keys := []string{"tensionlow", "tensionhigh", "overdraw", "cuthigh", "cutlow", "yscrollspeed", "lowestcap", "zbound", "autozoom"}
	for name, s := range map[string]Stage{
		"camera section": mustParseString(t, "[Camera]\nboundleft = -10\n"),
		"no camera":      mustParseString(t, "[StageInfo]\nzoffset = 200\n"),
		"built in code":  {},
	} {
		out := serializeToString(t, s)
		for _, key := range keys {
			if strings.Contains(out, key) {
				t.Errorf("%s: output gained %q, which would change how Ikemen GO moves the camera:\n%s", name, key, out)
			}
		}
	}
}

func TestSerializeDef_UneditedStageWithHeightKeys_IsByteIdentical(t *testing.T) {
	src := []byte("[Camera]\r\n; keep\r\nTensionHigh\t= 90\r\nTensionLow=20\r\nOverdrawHigh = 0\r\nCutLow = 25\r\nautozoom=1\r\n")
	out, err := SerializeDef(src, mustParseBytes(t, src))
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	if !bytes.Equal(out, src) {
		t.Errorf("unedited stage changed:\n%q", out)
	}
}

func TestJSON_HeightKeys_ShapeForWASMConsumers(t *testing.T) {
	present, err := json.Marshal(mustParseString(t, allHeightKeys))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{
		`"tensionLow":120`, `"tensionHigh":420`, `"overdrawHigh":100`, `"overdrawLow":90`,
		`"cutHigh":35`, `"cutLow":25`, `"yScrollSpeed":0.5`, `"lowestCap":true`,
		`"zBoundTop":-30`, `"zBoundBot":40`, `"autoZoom":true`,
	} {
		if !bytes.Contains(present, []byte(want)) {
			t.Errorf("JSON lacks %s", want)
		}
	}
	absent, err := json.Marshal(mustParseString(t, "[Camera]\nboundleft = -10\n"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{`"tensionLow":null`, `"cutLow":null`, `"yScrollSpeed":null`, `"lowestCap":false`} {
		if !bytes.Contains(absent, []byte(want)) {
			t.Errorf("absent-key JSON lacks %s", want)
		}
	}
	var back Stage
	if err := json.Unmarshal(present, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.BGdef.TensionLow == nil || *back.BGdef.TensionLow != 120 || back.BGdef.CutLow == nil || *back.BGdef.CutLow != 25 {
		t.Errorf("after JSON round trip: %+v", back.BGdef)
	}
}
