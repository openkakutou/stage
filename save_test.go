package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestSerializeDef_NoEdits_ProducesByteIdenticalOutput(t *testing.T) {
	original := []byte(`[BGDef]
spr = stage0.sff

[StageInfo]
localcoord = 320,240
zoffset = 220

[Camera]
boundleft = -180
boundright = 180
boundhigh = -240
boundlow = 0

[PlayerInfo]
leftbound = -1000
rightbound = 1000

[BG sky]
type = normal
spriteno = 0,0
`)

	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}

	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}

	if string(out) != string(original) {
		t.Fatalf("expected byte-identical output on no edits\n--- got ---\n%s\n--- want ---\n%s", out, original)
	}
}

func TestSerializeDef_WithEdits_ReflectsEditedValues(t *testing.T) {
	original := []byte(`[BGDef]
spr = stage0.sff

[StageInfo]
localcoord = 320,240
zoffset = 220

[Camera]
boundleft = -180
boundright = 180
boundhigh = -240
boundlow = 0

[PlayerInfo]
leftbound = -1000
rightbound = 1000

[BG sky]
type = normal
spriteno = 0,0
`)

	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	s.BGdef.ZOffset = 999

	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}

	if string(out) == string(original) {
		t.Fatalf("expected output to differ from original once edited, got identical bytes")
	}

	roundTripped, err := Parse(strings.NewReader(string(out)))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v", err)
	}
	if roundTripped.BGdef.ZOffset != 999 {
		t.Fatalf("expected edited ZOffset to survive round trip, got %d", roundTripped.BGdef.ZOffset)
	}
	if roundTripped.BGdef.SpriteFile != "stage0.sff" {
		t.Fatalf("expected untouched SpriteFile to survive round trip, got %q", roundTripped.BGdef.SpriteFile)
	}
}

func TestSerializeDef_EmptyOriginal_SerializesFreshForNewStage(t *testing.T) {
	s := Stage{
		BGdef: BGdef{SpriteFile: "new.sff", LocalCoordWidth: 320, LocalCoordHeight: 240},
		Elements: []BGElement{
			{Name: "sky", Type: BGElementNormal, Sprite: SpriteRef{Group: 0, Image: 0}},
		},
	}

	out, err := SerializeDef(nil, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	if len(out) == 0 {
		t.Fatalf("expected non-empty output for a brand new stage")
	}

	roundTripped, err := Parse(strings.NewReader(string(out)))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v", err)
	}
	if roundTripped.BGdef.SpriteFile != s.BGdef.SpriteFile {
		t.Fatalf("expected SpriteFile %q, got %q", s.BGdef.SpriteFile, roundTripped.BGdef.SpriteFile)
	}
}

func TestSerializeDef_MalformedOriginal_ReturnsDescriptiveError(t *testing.T) {
	malformed := []byte("[BGDef\nspr = stage0.sff\n")

	_, err := SerializeDef(malformed, Stage{})
	if err == nil {
		t.Fatalf("expected an error for a malformed original .def, got nil")
	}
	if !strings.Contains(err.Error(), "stage:") {
		t.Fatalf("expected error to mention the stage package's own diagnostic, got: %v", err)
	}
}

// TestSerializeDef_NoEdits_NilVsEmptySlicesDoNotCountAsEdited verifies that a
// caller round-tripping the baseline through JSON — where an absent/empty
// Elements slice becomes a non-nil empty slice instead of staying nil — is
// still treated as "no edits", the same normalization character's own
// SerializeDef already applies for its JSON contract.
func TestSerializeDef_NoEdits_NilVsEmptySlicesDoNotCountAsEdited(t *testing.T) {
	original := []byte(`[BGDef]
spr = stage0.sff

[StageInfo]
localcoord = 320,240
`)

	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	// s.Elements is nil here (no [BG ...] sections in the source); simulate
	// what a JSON round trip through a JS caller would produce.
	s.Elements = []BGElement{}

	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	if string(out) != string(original) {
		t.Fatalf("expected byte-identical output when only nil-vs-empty-slice differs\n--- got ---\n%s\n--- want ---\n%s", out, original)
	}
}

// TestSerializeDef_ShiftJISStageThroughJSON_ReturnsOriginalBytes covers
// backlog item 024: a WASM host hands SerializeDef a Stage that went
// through JSON, which turns invalid UTF-8 into U+FFFD. An unchanged
// Shift-JIS stage must still be written back byte for byte.
func TestSerializeDef_ShiftJISStageThroughJSON_ReturnsOriginalBytes(t *testing.T) {
	original := []byte("[Info]\r\nname = \"\x93\xfa\x96\x7b\"\r\nauthor = \x82\xa0\r\n\r\n[BGDef]\r\nspr = stage.sff ; \x83R\x83\x81\r\n\r\n[BG \x8b\xf3]\r\ntype = normal\r\nspriteno = 0,0\r\n")

	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("test setup: json.Marshal failed: %v", err)
	}
	var fromJSON Stage
	if err := json.Unmarshal(raw, &fromJSON); err != nil {
		t.Fatalf("test setup: json.Unmarshal failed: %v", err)
	}

	out, err := SerializeDef(original, fromJSON)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	if !bytes.Equal(out, original) {
		t.Fatalf("expected the original bytes back\n--- got ---\n%q\n--- want ---\n%q", out, original)
	}
}

// TestSerializeDef_ShiftJISStageRenamed_IsStillAnEdit checks the
// comparison did not become blind: a real edit to such a stage still
// reaches the output.
func TestSerializeDef_ShiftJISStageRenamed_IsStillAnEdit(t *testing.T) {
	original := []byte("[Info]\nname = \"\x93\xfa\x96\x7b\"\n\n[BG sky]\ntype = normal\nspriteno = 0,0\n")

	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	s.Name = "Renamed"

	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	if !strings.Contains(string(out), "Renamed") {
		t.Fatalf("expected the edited name in the output, got:\n%s", out)
	}
}

// TestSerializeDef_ShiftJISStageEditedInGo_KeepsUntouchedBytes covers a Go
// caller (the desktop editor) that never goes through JSON: an edit
// elsewhere must not turn the stage's other Shift-JIS bytes into U+FFFD.
func TestSerializeDef_ShiftJISStageEditedInGo_KeepsUntouchedBytes(t *testing.T) {
	original := []byte("[Info]\nname = \"\x93\xfa\x96\x7b\"\n\n[BGDef]\nspr = \x94\x77\x8c\x69.sff\n\n[BG \x8b\xf3]\ntype = normal\nspriteno = 0,0\n")

	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	s.Name = "Renamed"

	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	if !bytes.Contains(out, []byte("spr = \x94\x77\x8c\x69.sff")) || !bytes.Contains(out, []byte("[BG \x8b\xf3]")) {
		t.Fatalf("expected the untouched Shift-JIS bytes in the output, got:\n%q", out)
	}
}

func TestSerializeDef_UnmodifiedUnusualTypes_ProduceByteIdenticalOutput(t *testing.T) {
	cases := map[string]string{
		"type anime": "[BG fire]\ntype = anime\nactionno = 3\n",
		"no type":    "[BG ghost]\nid = 2\nspriteno = 1,0\n",
	}
	for name, src := range cases {
		original := []byte("[BGDef]\nspr = stage0.sff\n\n" + src)
		s, err := Parse(strings.NewReader(string(original)))
		if err != nil {
			t.Fatalf("%s: test setup: Parse failed: %v", name, err)
		}
		out, err := SerializeDef(original, s)
		if err != nil {
			t.Fatalf("%s: SerializeDef returned an error: %v", name, err)
		}
		if string(out) != string(original) {
			t.Errorf("%s: expected byte-identical output\n--- got ---\n%s\n--- want ---\n%s", name, out, original)
		}
	}
}

func TestSerializeDef_RepeatedBGKeysNoEdits_ProducesByteIdenticalOutput(t *testing.T) {
	original := []byte("[BG x]\ntype = normal\nlayerno = 0\nlayerno = 1\nstart =\nstart = 5,6\n")
	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	if string(out) != string(original) {
		t.Fatalf("expected byte-identical output\n--- got ---\n%s", out)
	}
}

func TestSerializeDef_RepeatedBGKeysEdited_ParsesBackWithEditedValue(t *testing.T) {
	original := []byte("[BG x]\ntype = normal\nspriteno = 0,0\nlayerno = 0\nlayerno = 1\n")
	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	s.Elements[0].LayerNo = 4
	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	back, err := Parse(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("saved text does not parse: %v\n%s", err, out)
	}
	if got := back.Elements[0].LayerNo; got != 4 {
		t.Errorf("expected LayerNo 4 after save, got %d\n%s", got, out)
	}
}
