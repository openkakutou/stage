package stage

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestSerialize_FullStage_RoundTripsThroughParseWithEquivalentStructure(t *testing.T) {
	s := Stage{
		Name:      "Training Room",
		Author:    "Elecbyte",
		MusicFile: "training.mp3",
		BGdef: BGdef{
			SpriteFile:       "stage0.sff",
			LocalCoordWidth:  320,
			LocalCoordHeight: 240,
			ZOffset:          220,
			ResolvedZOffset:  220,
			RoundPos:         true,
			XScale:           1,
			YScale:           1,
			ZoomOut:          0.75,
			ZoomIn:           1.5,
		},
		Elements: []BGElement{
			{
				RoundPos: true, Name: "sky",
				Type:     BGElementNormal,
				NoAction: true,
				Sprite:   SpriteRef{Group: 0, Image: 0},
				LayerNo:  0,
				StartX:   0, StartY: 0,
			},
			{
				RoundPos: true, Name: "cloud",
				Type:     BGElementParallax,
				NoAction: true,
				Sprite:   SpriteRef{Group: 1, Image: 0},
				LayerNo:  0,
				StartX:   10, StartY: 20,
				DeltaX: 0.5, DeltaY: 0.8,
				TileX: 1, TileY: 0,
				TileSpacingX: 50, TileSpacingY: 0,
			},
			{
				RoundPos: true, Name: "torch",
				Type:         BGElementAnim,
				NoSprite:     true,
				ActionNumber: 10,
				LayerNo:      1,
			},
		},
		CameraBounds:    CameraBounds{Left: -180, Right: 180, High: -240, Low: 0},
		StageBoundaries: StageBoundaries{Left: -1000, Right: 1000},
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, err := Parse(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, buf.String())
	}

	if got.Name != s.Name || got.Author != s.Author {
		t.Errorf("Name/Author: expected %q/%q, got %q/%q", s.Name, s.Author, got.Name, got.Author)
	}
	if got.MusicFile != s.MusicFile {
		t.Errorf("MusicFile: expected %q, got %q", s.MusicFile, got.MusicFile)
	}
	if got.BGdef != s.BGdef {
		t.Errorf("BGdef: expected %+v, got %+v", s.BGdef, got.BGdef)
	}
	if got.CameraBounds != s.CameraBounds {
		t.Errorf("CameraBounds: expected %+v, got %+v", s.CameraBounds, got.CameraBounds)
	}
	if got.StageBoundaries != s.StageBoundaries {
		t.Errorf("StageBoundaries: expected %+v, got %+v", s.StageBoundaries, got.StageBoundaries)
	}
	if len(got.Elements) != len(s.Elements) {
		t.Fatalf("Elements: expected %d entries, got %d: %+v", len(s.Elements), len(got.Elements), got.Elements)
	}
	for i, want := range s.Elements {
		if got.Elements[i] != want {
			t.Errorf("Elements[%d]: expected %+v, got %+v", i, want, got.Elements[i])
		}
	}
}

func TestSerialize_MinimalStage_OmitsEmptySpriteFileAndRoundTrips(t *testing.T) {
	s := Stage{
		BGdef: BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240},
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if strings.Contains(strings.ToLower(output), "spr =") {
		t.Errorf("expected output to omit unset SpriteFile, got:\n%s", output)
	}

	got, err := Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, output)
	}
	if got.BGdef.SpriteFile != "" {
		t.Errorf("expected empty SpriteFile, got %q", got.BGdef.SpriteFile)
	}
	if got.BGdef.LocalCoordWidth != 320 || got.BGdef.LocalCoordHeight != 240 {
		t.Errorf("expected LocalCoordWidth/Height 320/240, got %d/%d", got.BGdef.LocalCoordWidth, got.BGdef.LocalCoordHeight)
	}
	if len(got.Elements) != 0 {
		t.Errorf("expected no Elements, got %+v", got.Elements)
	}
}

func TestSerialize_EmptyNameAndAuthor_OmitsInfoLinesButStillWritesSection(t *testing.T) {
	s := Stage{BGdef: BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if !strings.Contains(output, "[Info]") {
		t.Errorf("expected the [Info] header to still be written, got:\n%s", output)
	}
	if strings.Contains(strings.ToLower(output), "name =") || strings.Contains(strings.ToLower(output), "author =") {
		t.Errorf("expected no name/author lines when both are empty, got:\n%s", output)
	}

	got, err := Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, output)
	}
	if got.Name != "" || got.Author != "" {
		t.Errorf("expected empty Name/Author, got %q/%q", got.Name, got.Author)
	}
}

func TestSerialize_ZeroValueStage_ProducesValidReparseableOutput(t *testing.T) {
	var buf strings.Builder
	if err := Serialize(&buf, Stage{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, err := Parse(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, buf.String())
	}

	var zero Stage
	zero.BGdef.XScale, zero.BGdef.YScale = 1, 1 // a scale not written is 1
	if got.BGdef != zero.BGdef {
		t.Errorf("BGdef: expected zero value, got %+v", got.BGdef)
	}
	if got.CameraBounds != zero.CameraBounds {
		t.Errorf("CameraBounds: expected zero value, got %+v", got.CameraBounds)
	}
	if got.StageBoundaries != zero.StageBoundaries {
		t.Errorf("StageBoundaries: expected zero value, got %+v", got.StageBoundaries)
	}
	if len(got.Elements) != 0 {
		t.Errorf("expected no Elements, got %+v", got.Elements)
	}
}

func TestSerialize_AnimElement_OmitsSpriteNoWritesActionNo(t *testing.T) {
	s := Stage{Elements: []BGElement{
		{Name: "torch", Type: BGElementAnim, ActionNumber: 42},
	}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if strings.Contains(strings.ToLower(output), "spriteno") {
		t.Errorf("expected an anim element to omit spriteno, got:\n%s", output)
	}
	if !strings.Contains(output, "actionno = 42") {
		t.Errorf("expected actionno = 42 in output, got:\n%s", output)
	}

	got, err := Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, output)
	}
	if len(got.Elements) != 1 || got.Elements[0].ActionNumber != 42 || got.Elements[0].Type != BGElementAnim {
		t.Errorf("expected one anim element with ActionNumber 42, got %+v", got.Elements)
	}
}

// TestSerialize_NonDefaultXScaleYScale_WritesAndRoundTrips covers backlog
// item 012: BGdef.XScale/YScale must actually reach "[StageInfo]"'s output,
// not just BGdef's data model, and survive a re-parse.
func TestSerialize_NonDefaultXScaleYScale_WritesAndRoundTrips(t *testing.T) {
	s := Stage{BGdef: BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240, XScale: 0.35, YScale: 0.35}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if !strings.Contains(strings.ToLower(output), "xscale = 0.35") || !strings.Contains(strings.ToLower(output), "yscale = 0.35") {
		t.Errorf("expected xscale/yscale 0.35 in output, got:\n%s", output)
	}

	got, err := Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, output)
	}
	if got.BGdef.XScale != 0.35 || got.BGdef.YScale != 0.35 {
		t.Errorf("expected XScale/YScale 0.35/0.35 after round trip, got %v/%v", got.BGdef.XScale, got.BGdef.YScale)
	}
}

func TestSerialize_NormalElement_OmitsActionNoWritesSpriteNo(t *testing.T) {
	s := Stage{Elements: []BGElement{
		{Name: "sky", Type: BGElementNormal, Sprite: SpriteRef{Group: 3, Image: 1}},
	}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if strings.Contains(strings.ToLower(output), "actionno") {
		t.Errorf("expected a normal element to omit actionno, got:\n%s", output)
	}
	if !strings.Contains(output, "spriteno = 3,1") {
		t.Errorf("expected spriteno = 3,1 in output, got:\n%s", output)
	}
}

func TestSerialize_ModelStage_WritesThreeDSectionsAndRoundTrips(t *testing.T) {
	s := Stage{
		BGdef: BGdef{
			SpriteFile: "stage0.sff",
			XScale:     1,
			YScale:     1,
			ModelFile:  "stage3d.glb",
			Near:       1, Far: 10000, FOV: 40, YShift: 0.5,
			RoundPos: true,
		},
		Model: Model{
			OffsetX: 0, OffsetY: -0.25, OffsetZ: -1,
			ScaleX: 0.5, ScaleY: 0.5, ScaleZ: 0.5,
			Environment:          "stage.hdr",
			EnvironmentIntensity: 1.2,
		},
		Scaling:         Scaling{DepthToScreen: 0.5, TopZ: 0, BottomZ: 50, TopScale: 1, BottomScale: 1.2},
		StageBoundaries: StageBoundaries{Left: -1000, Right: 1000, TopBound: -50, BottomBound: 50},
		PlayerStartZ:    PlayerStartZ{P1: -10, P2: 10},
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()
	if !strings.Contains(output, "[Model]") {
		t.Errorf("expected a [Model] section in output, got:\n%s", output)
	}
	if !strings.Contains(output, "[Scaling]") {
		t.Errorf("expected a [Scaling] section in output, got:\n%s", output)
	}

	got, err := Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, output)
	}
	if got.BGdef != s.BGdef {
		t.Errorf("BGdef: expected %+v, got %+v", s.BGdef, got.BGdef)
	}
	if got.Model != s.Model {
		t.Errorf("Model: expected %+v, got %+v", s.Model, got.Model)
	}
	if got.Scaling != s.Scaling {
		t.Errorf("Scaling: expected %+v, got %+v", s.Scaling, got.Scaling)
	}
	if got.StageBoundaries != s.StageBoundaries {
		t.Errorf("StageBoundaries: expected %+v, got %+v", s.StageBoundaries, got.StageBoundaries)
	}
	if got.PlayerStartZ != s.PlayerStartZ {
		t.Errorf("PlayerStartZ: expected %+v, got %+v", s.PlayerStartZ, got.PlayerStartZ)
	}
}

func TestSerialize_NonModelStage_OmitsAllThreeDOutput(t *testing.T) {
	// A stage with no model file is a 2D stage: its output must stay
	// byte-for-byte what item 008 found before this feature existed, so an
	// existing 2D stage-editor save never gains an unrequested [Model]/
	// [Scaling] section or new Camera/PlayerInfo keys.
	s := Stage{
		BGdef:           BGdef{SpriteFile: "stage0.sff", LocalCoordWidth: 320, LocalCoordHeight: 240},
		CameraBounds:    CameraBounds{Left: -180, Right: 180},
		StageBoundaries: StageBoundaries{Left: -1000, Right: 1000},
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	for _, unwanted := range []string{"[Model]", "[Scaling]", "model =", "near =", "far =", "fov =", "yshift =", "topbound", "botbound", "startz"} {
		if strings.Contains(strings.ToLower(output), strings.ToLower(unwanted)) {
			t.Errorf("expected a non-model stage to omit %q from output, got:\n%s", unwanted, output)
		}
	}
}

// TestSerialize_MusicFile_WritesMusicSection covers backlog item 013's
// fresh-write path: a non-empty MusicFile must reach a "[Music]" section
// and survive a re-parse.
func TestSerialize_MusicFile_WritesMusicSection(t *testing.T) {
	s := Stage{MusicFile: "stage.ogg", BGdef: BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if !strings.Contains(output, "[Music]") || !strings.Contains(output, "bgmusic = stage.ogg") {
		t.Errorf("expected a [Music] section with bgmusic = stage.ogg in output, got:\n%s", output)
	}

	got, err := Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, output)
	}
	if got.MusicFile != "stage.ogg" {
		t.Errorf("expected MusicFile %q after round trip, got %q", "stage.ogg", got.MusicFile)
	}
}

// TestSerialize_EmptyMusicFile_OmitsMusicSection covers this item's own
// acceptance criterion: an empty MusicFile must not fabricate a "[Music]"
// section that was never authored, unlike "[Info]" (always emitted) --
// "[Music]" is a genuinely optional real-world section.
func TestSerialize_EmptyMusicFile_OmitsMusicSection(t *testing.T) {
	s := Stage{BGdef: BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if strings.Contains(output, "[Music]") {
		t.Errorf("expected no [Music] section for an empty MusicFile, got:\n%s", output)
	}

	got, err := Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, output)
	}
	if got.MusicFile != "" {
		t.Errorf("expected empty MusicFile, got %q", got.MusicFile)
	}
}

func TestSerialize_WriterError_ReturnsError(t *testing.T) {
	s := Stage{BGdef: BGdef{SpriteFile: "stage0.sff"}}

	err := Serialize(errorWriter{}, s)
	if err == nil {
		t.Fatal("expected an error from a failing writer, got nil")
	}
}

// errorWriter is an io.Writer that always fails, used to exercise
// Serialize's write-error path.
type errorWriter struct{}

func (errorWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("boom")
}

// TestSerialize_ParallaxElementWithAction_KeepsActionNoAndBlock covers
// backlog item 024: Ikemen GO plays the action of a parallax element
// (src/stage.go:312-316 @ 54d4148a), so its actionno and its [Begin Action]
// block must survive a save.
func TestSerialize_ParallaxElementWithAction_KeepsActionNoAndBlock(t *testing.T) {
	anim := BGAnimation{Frames: []BGAnimFrame{{Sprite: SpriteRef{Group: 7, Image: 0}, Time: 5}}}
	s := Stage{
		Elements: []BGElement{
			{Name: "floor", Type: BGElementParallax, Sprite: SpriteRef{Group: 2, Image: 0}, ActionNumber: 30},
		},
		Animations: map[int]BGAnimation{30: anim},
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	got, err := Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, output)
	}
	if len(got.Elements) != 1 || got.Elements[0].ActionNumber != 30 || got.Elements[0].Sprite != (SpriteRef{Group: 2, Image: 0}) {
		t.Errorf("expected the parallax element to keep spriteno 2,0 and actionno 30, got %+v\noutput:\n%s", got.Elements, output)
	}
	if _, ok := got.Animations[30]; !ok {
		t.Errorf("expected the [Begin Action 30] block to be written, got:\n%s", output)
	}
}

// TestSerialize_NormalElementWithAction_KeepsActionNo covers a real
// corpus shape (a "normal" element carrying both spriteno and actionno):
// the actionno line is kept, even though Ikemen GO only reads it when
// spriteno is absent.
func TestSerialize_NormalElementWithAction_KeepsActionNo(t *testing.T) {
	s := Stage{Elements: []BGElement{
		{Name: "sky", Type: BGElementNormal, Sprite: SpriteRef{Group: 2, Image: 0}, ActionNumber: 1},
	}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if !strings.Contains(output, "actionno = 1") || !strings.Contains(output, "spriteno = 2,0") {
		t.Errorf("expected both actionno = 1 and spriteno = 2,0, got:\n%s", output)
	}
}

// TestSerialize_NormalElementWithActionOnly_OmitsSpriteNo covers a normal
// element read from a section with actionno and no spriteno: Ikemen GO
// plays its action (src/stage.go:312-323 @ 54d4148a), which a written
// "spriteno = 0,0" would replace with a still sprite.
func TestSerialize_NormalElementWithActionOnly_OmitsSpriteNo(t *testing.T) {
	source := "[BG torch]\ntype = normal\nactionno = 10\n\n[Begin Action 10]\n4,0,0,0,5\n"
	s, err := Parse(strings.NewReader(source))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if strings.Contains(output, "spriteno") {
		t.Errorf("expected no spriteno line, got:\n%s", output)
	}
	if !strings.Contains(output, "actionno = 10") || !strings.Contains(output, "[Begin Action 10]") {
		t.Errorf("expected actionno = 10 and its action block, got:\n%s", output)
	}
}

// TestSerialize_NormalElementWithSpriteZeroAndAction_KeepsSpriteNo checks
// an explicit "spriteno = 0,0" is not taken for an absent one: Ikemen GO
// draws that sprite and ignores actionno (src/stage.go:312-313 @ 54d4148a).
func TestSerialize_NormalElementWithSpriteZeroAndAction_KeepsSpriteNo(t *testing.T) {
	source := "[BG sky]\ntype = normal\nspriteno = 0,0\nactionno = 5\n\n[Begin Action 5]\n4,0,0,0,5\n"
	s, err := Parse(strings.NewReader(source))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buf.String()

	if !strings.Contains(output, "spriteno = 0,0") || !strings.Contains(output, "actionno = 5") {
		t.Errorf("expected spriteno = 0,0 and actionno = 5, got:\n%s", output)
	}
}

// TestSerialize_NormalElementGivenASprite_WritesSpriteNo checks a sprite
// set after load (an anim element turned normal in an editor) is written,
// even though the section it was read from had no spriteno.
func TestSerialize_NormalElementGivenASprite_WritesSpriteNo(t *testing.T) {
	s := Stage{Elements: []BGElement{
		{Name: "torch", Type: BGElementNormal, NoSprite: true, ActionNumber: 10, Sprite: SpriteRef{Group: 3, Image: 1}},
	}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(buf.String(), "spriteno = 3,1") {
		t.Errorf("expected spriteno = 3,1, got:\n%s", buf.String())
	}
}

func TestSerialize_UntypedElement_WritesNoTypeLineAndRoundTrips(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG ghost]\nid = 3\n"))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	for _, line := range []string{"type =", "spriteno", "actionno"} {
		if strings.Contains(out, line) {
			t.Errorf("expected no %q line for an untyped element, got:\n%s", line, out)
		}
	}

	back, err := Parse(strings.NewReader(out))
	if err != nil {
		t.Fatalf("re-parse failed: %v", err)
	}
	want := BGElement{RoundPos: true, Name: "ghost", NoSprite: true, NoAction: true, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1}
	if len(s.Elements) != 1 || s.Elements[0] != want {
		t.Errorf("expected the parsed element at defaults with ID 0 despite id = 3, got %+v", s.Elements)
	}
	if len(back.Elements) != 1 || back.Elements[0] != want {
		t.Errorf("expected the untyped element back unchanged, got %+v", back.Elements)
	}
}

func TestSerialize_UntypedElement_WritesOnlyItsHeader(t *testing.T) {
	s := Stage{Elements: []BGElement{{
		Name: "ghost", ID: 3, Sprite: SpriteRef{Group: 1, Image: 2}, ActionNumber: 4,
		LayerNo: 1, StartX: 5, StartY: 6, DeltaX: 0.5, DeltaY: 0.5, TileX: 1,
	}}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(buf.String(), "[BG ghost]\n\n") {
		t.Errorf("expected the output to end with the bare [BG ghost] header, got:\n%s", buf.String())
	}
}

func TestSerialize_DummyVideoUntyped_WriteNoSpriteActionNorBlock(t *testing.T) {
	anim := BGAnimation{Frames: []BGAnimFrame{{Sprite: SpriteRef{Group: 7, Image: 0}, Time: 5}}}
	for _, typ := range []BGElementType{BGElementDummy, BGElementVideo, BGElementUntyped} {
		s := Stage{
			Elements:   []BGElement{{Name: "e", Type: typ, Sprite: SpriteRef{Group: 2, Image: 1}, ActionNumber: 30}},
			Animations: map[int]BGAnimation{30: anim},
		}
		var buf strings.Builder
		if err := Serialize(&buf, s); err != nil {
			t.Fatalf("%q: unexpected error: %v", typ, err)
		}
		for _, banned := range []string{"spriteno", "actionno", "[Begin Action"} {
			if strings.Contains(buf.String(), banned) {
				t.Errorf("%q: expected no %q, got:\n%s", typ, banned, buf.String())
			}
		}
	}
}

func TestSerialize_VideoElement_WritesVideoType(t *testing.T) {
	s := Stage{Elements: []BGElement{{Name: "v", Type: BGElementVideo, NoSprite: true}}}
	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "type = video\n") {
		t.Errorf("expected type = video, got:\n%s", buf.String())
	}
}

func TestSerialize_DummyElement_WritesTypeButNoSpriteOrAction(t *testing.T) {
	s := Stage{Elements: []BGElement{{Name: "d", Type: BGElementDummy, NoSprite: true, DeltaX: 1, DeltaY: 1}}}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "type = dummy\n") {
		t.Errorf("expected type = dummy, got:\n%s", out)
	}
	if strings.Contains(out, "spriteno") || strings.Contains(out, "actionno") {
		t.Errorf("expected no spriteno/actionno for a dummy element, got:\n%s", out)
	}
}

func TestSerialize_AnimeElement_WritesAnimAndKeepsActionNo(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG fire]\ntype = anime\nactionno = 12\n"))
	if err != nil {
		t.Fatalf("test setup: Parse failed: %v", err)
	}

	var buf strings.Builder
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "type = anim\n") || !strings.Contains(out, "actionno = 12\n") {
		t.Errorf("expected type = anim and actionno = 12, got:\n%s", out)
	}
}

func TestSerialize_ConstructedZeroValueElements_KeepSpritenoAndActionno(t *testing.T) {
	var buf strings.Builder
	s := Stage{Elements: []BGElement{{Name: "n", Type: BGElementNormal}, {Name: "a", Type: BGElementAnim}}}
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "spriteno = 0,0\n") || !strings.Contains(out, "actionno = 0\n") {
		t.Errorf("expected spriteno = 0,0 (normal) and actionno = 0 (anim), got:\n%s", out)
	}
	if strings.Count(out, "spriteno") != 1 || strings.Count(out, "actionno") != 1 {
		t.Errorf("expected exactly one spriteno and one actionno, got:\n%s", out)
	}
}

func TestSerialize_SmallAndLargeFloats_WrittenWithoutExponent(t *testing.T) {
	s := Stage{Elements: []BGElement{{Name: "a", Type: BGElementParallax, DeltaX: -0.00005, DeltaY: 1e21}}}
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatal(err)
	}
	want := "delta = -0.00005,1000000000000000000000\n"
	if !strings.Contains(buf.String(), want) {
		t.Errorf("output lacks %q:\n%s", want, buf.String())
	}
}

func TestSerialize_NameAndAuthorWithAQuoteOrANonUTF8Byte_ReadBackAsWritten(t *testing.T) {
	s := Stage{Name: "The \"Dojo\"", Author: "\x93\xfa\x96\x7b"}
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatal(err)
	}
	got := mustParseString(t, buf.String())
	if got.Name != s.Name || got.Author != s.Author {
		t.Errorf("read back name %q, author %q; written as\n%q", got.Name, got.Author, buf.String())
	}
}
