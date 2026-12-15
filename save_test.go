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

// bgSaveBase has a changeable BGdef so SerializeDef takes the fresh-write path.
const bgSaveBase = `[BGDef]
spr = stage0.sff

[StageInfo]
localcoord = 320,240

`

func saveEditedBG(t *testing.T, bgSections string, edit func(*Stage)) (string, Stage) {
	t.Helper()
	original := []byte(bgSaveBase + bgSections)
	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	edit(&s)
	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	got, err := Parse(strings.NewReader(string(out)))
	if err != nil {
		t.Fatalf("re-Parse failed: %v\n%s", err, out)
	}
	return string(out), got
}

func bgSection(t *testing.T, out, name string) string {
	t.Helper()
	start := strings.Index(out, "[BG "+name+"]")
	if start < 0 {
		t.Fatalf("section %s not found in:\n%s", name, out)
	}
	rest := out[start+1:]
	end := strings.Index(rest, "\n[")
	if end < 0 {
		return rest
	}
	return rest[:end]
}

func TestSerializeDef_ElementWithNeitherSpriteNorAction_WritesNeither(t *testing.T) {
	out, got := saveEditedBG(t, "[BG n]\ntype = normal\n\n[BG p]\ntype = parallax\n\n[BG a]\ntype = anim\n", func(s *Stage) { s.BGdef.LocalCoordWidth = 640 })
	for _, name := range []string{"n", "p", "a"} {
		sec := strings.ToLower(bgSection(t, out, name))
		if strings.Contains(sec, "spriteno") || strings.Contains(sec, "actionno") {
			t.Errorf("section %s must write neither spriteno nor actionno, got:\n%s", name, sec)
		}
	}
	for _, el := range got.Elements {
		if !el.NoSprite || !el.NoAction {
			t.Errorf("element %s: expected NoSprite and NoAction after re-Parse, got %+v", el.Name, el)
		}
	}
}

func TestSerializeDef_AnimWithSpritenoOnly_WritesSpritenoNotActionno(t *testing.T) {
	out, got := saveEditedBG(t, "[BG a]\ntype = anim\nspriteno = 5,2\n", func(s *Stage) { s.BGdef.LocalCoordWidth = 640 })
	sec := bgSection(t, out, "a")
	if !strings.Contains(sec, "spriteno = 5,2\n") {
		t.Errorf("expected spriteno = 5,2, got:\n%s", sec)
	}
	if strings.Contains(strings.ToLower(sec), "actionno") {
		t.Errorf("expected no actionno, got:\n%s", sec)
	}
	if got.Elements[0].Sprite != (SpriteRef{Group: 5, Image: 2}) {
		t.Errorf("expected sprite 5,2 after re-Parse, got %+v", got.Elements[0])
	}
}

func TestSerializeDef_AnimWithExplicitActionZero_KeepsActionno(t *testing.T) {
	out, _ := saveEditedBG(t, "[BG a]\ntype = anim\nactionno = 0\n", func(s *Stage) { s.BGdef.LocalCoordWidth = 640 })
	sec := bgSection(t, out, "a")
	if !strings.Contains(sec, "actionno = 0\n") {
		t.Errorf("expected actionno = 0, got:\n%s", sec)
	}
	if strings.Contains(strings.ToLower(sec), "spriteno") {
		t.Errorf("expected no spriteno, got:\n%s", sec)
	}
}

func TestSerializeDef_ChoosingSpriteOnElementReadWithout_WritesSpriteno(t *testing.T) {
	t.Run("NoSprite cleared with sprite 0,0", func(t *testing.T) {
		out, _ := saveEditedBG(t, "[BG n]\ntype = normal\n", func(s *Stage) { s.Elements[0].NoSprite = false })
		if sec := bgSection(t, out, "n"); !strings.Contains(sec, "spriteno = 0,0\n") {
			t.Errorf("expected spriteno = 0,0, got:\n%s", sec)
		}
	})
	t.Run("non-zero sprite with NoSprite still true", func(t *testing.T) {
		out, _ := saveEditedBG(t, "[BG n]\ntype = normal\n", func(s *Stage) { s.Elements[0].Sprite = SpriteRef{Group: 7, Image: 1} })
		if sec := bgSection(t, out, "n"); !strings.Contains(sec, "spriteno = 7,1\n") {
			t.Errorf("expected spriteno = 7,1, got:\n%s", sec)
		}
	})
}

func TestSerializeDef_UnmodifiedSpritelessAndAnimSpriteElements_ByteIdentical(t *testing.T) {
	original := []byte(bgSaveBase + "[BG n]\ntype = normal\n\n[BG p]\ntype = parallax\n\n[BG a]\ntype = anim\nspriteno = 5,2\n")
	s, err := Parse(strings.NewReader(string(original)))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}
	out, err := SerializeDef(original, s)
	if err != nil {
		t.Fatalf("SerializeDef returned an error: %v", err)
	}
	if string(out) != string(original) {
		t.Errorf("expected byte-identical output, got:\n%s", out)
	}
}

func TestSerializeDef_AnimReadWithSpriteAndAction_KeepsActionDropsSprite(t *testing.T) {
	src := "[BG a]\ntype = anim\nspriteno = 5, 2\nactionno = 3\n\n[Begin Action 3]\n0,0, 0,0, 5\n"
	out, _ := saveEditedBG(t, src, func(s *Stage) { s.BGdef.LocalCoordWidth = 640 })
	sec := strings.ToLower(bgSection(t, out, "a"))
	if !strings.Contains(sec, "actionno = 3") {
		t.Errorf("section must write actionno = 3, got:\n%s", sec)
	}
	if strings.Contains(sec, "spriteno") {
		t.Errorf("section must not write spriteno next to an action, got:\n%s", sec)
	}
	if !strings.Contains(out, "[Begin Action 3]") {
		t.Errorf("action block 3 must be kept, got:\n%s", out)
	}
}

func TestSerializeDef_AnimReadWithSpriteThenGivenAction_WritesActionNotSprite(t *testing.T) {
	cases := map[string]bool{"NoAction cleared": false, "NoAction left true": true}
	for name, noAction := range cases {
		t.Run(name, func(t *testing.T) {
			src := "[BG a]\ntype = anim\nspriteno = 5, 2\n"
			out, _ := saveEditedBG(t, src, func(s *Stage) {
				s.Elements[0].ActionNumber = 3
				s.Elements[0].NoAction = noAction
			})
			sec := strings.ToLower(bgSection(t, out, "a"))
			if !strings.Contains(sec, "actionno = 3") {
				t.Errorf("section must write actionno = 3, got:\n%s", sec)
			}
			if strings.Contains(sec, "spriteno") {
				t.Errorf("section must not write spriteno next to an action, got:\n%s", sec)
			}
		})
	}
}
