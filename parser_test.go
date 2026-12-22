package stage

import (
	"errors"
	"strings"
	"testing"
)

func TestParse_MultiSectionSample_ProducesExpectedStage(t *testing.T) {
	src := `[Info]
name = "Training Room"
author = "Elecbyte"

[Camera]
boundleft = -180
boundright = 180
boundhigh = -240
boundlow = 0
zoomout = 0.75
zoomin = 1.5

[PlayerInfo]
leftbound = -1000
rightbound = 1000

[StageInfo]
localcoord = 320,240
zoffset = 220

[BGDef]
spr = stage0.sff

[BG sky]
type = normal
spriteno = 0,0
layerno = 0
start = 0,0

[BG cloud]
type = parallax
spriteno = 1,0
delta = 0.5,0.8
start = 10,20

[BG torch]
type = anim
actionno = 10
layerno = 1
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.Name != "Training Room" || s.Author != "Elecbyte" {
		t.Errorf("expected Name/Author %q/%q, got %q/%q", "Training Room", "Elecbyte", s.Name, s.Author)
	}
	if s.BGdef.SpriteFile != "stage0.sff" {
		t.Errorf("expected BGdef.SpriteFile %q, got %q", "stage0.sff", s.BGdef.SpriteFile)
	}
	if s.BGdef.LocalCoordWidth != 320 || s.BGdef.LocalCoordHeight != 240 {
		t.Errorf("expected LocalCoordWidth/Height 320/240, got %d/%d", s.BGdef.LocalCoordWidth, s.BGdef.LocalCoordHeight)
	}
	if s.BGdef.ZOffset != 220 {
		t.Errorf("expected ZOffset 220, got %d", s.BGdef.ZOffset)
	}
	if s.BGdef.ZoomOut != 0.75 || s.BGdef.ZoomIn != 1.5 {
		t.Errorf("expected ZoomOut/ZoomIn 0.75/1.5, got %v/%v", s.BGdef.ZoomOut, s.BGdef.ZoomIn)
	}

	wantCamera := CameraBounds{Left: -180, Right: 180, High: -240, Low: 0}
	if s.CameraBounds != wantCamera {
		t.Errorf("expected CameraBounds %+v, got %+v", wantCamera, s.CameraBounds)
	}

	wantBoundaries := StageBoundaries{Left: -1000, Right: 1000}
	if s.StageBoundaries != wantBoundaries {
		t.Errorf("expected StageBoundaries %+v, got %+v", wantBoundaries, s.StageBoundaries)
	}

	if len(s.Elements) != 3 {
		t.Fatalf("expected 3 Elements, got %d: %+v", len(s.Elements), s.Elements)
	}

	sky := s.Elements[0]
	if sky.Name != "sky" || sky.Type != BGElementNormal || sky.Sprite != (SpriteRef{Group: 0, Image: 0}) || sky.LayerNo != 0 {
		t.Errorf("expected sky element {normal, (0,0), layer 0}, got %+v", sky)
	}

	cloud := s.Elements[1]
	if cloud.Name != "cloud" || cloud.Type != BGElementParallax {
		t.Errorf("expected cloud element to be parallax, got %+v", cloud)
	}
	if cloud.DeltaX != 0.5 || cloud.DeltaY != 0.8 {
		t.Errorf("expected cloud DeltaX/DeltaY 0.5/0.8, got %v/%v", cloud.DeltaX, cloud.DeltaY)
	}
	if cloud.StartX != 10 || cloud.StartY != 20 {
		t.Errorf("expected cloud StartX/StartY 10/20, got %d/%d", cloud.StartX, cloud.StartY)
	}

	torch := s.Elements[2]
	if torch.Name != "torch" || torch.Type != BGElementAnim || torch.ActionNumber != 10 || torch.LayerNo != 1 {
		t.Errorf("expected torch element {anim, action 10, layer 1}, got %+v", torch)
	}
}

func TestParse_IkemenGoStyleWithTilingAndComments(t *testing.T) {
	// Ikemen GO stage .def commonly adds tile/tilespacing on BG elements and
	// tolerates trailing/whole-line comments the same way MUGEN itself does.
	src := `[Camera] ; scroll clamp
boundleft = -100 ; left edge
boundright = 100

[BG grid]
type = normal
spriteno = 2,3
tile = 1,0
tilespacing = 16,0
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.CameraBounds.Left != -100 || s.CameraBounds.Right != 100 {
		t.Errorf("expected CameraBounds.Left/Right -100/100, got %d/%d", s.CameraBounds.Left, s.CameraBounds.Right)
	}
	if len(s.Elements) != 1 {
		t.Fatalf("expected 1 Element, got %d", len(s.Elements))
	}
	grid := s.Elements[0]
	if grid.Sprite != (SpriteRef{Group: 2, Image: 3}) {
		t.Errorf("expected grid Sprite {2,3}, got %+v", grid.Sprite)
	}
	if grid.TileX != 1 || grid.TileY != 0 {
		t.Errorf("expected TileX/TileY 1/0, got %d/%d", grid.TileX, grid.TileY)
	}
	if grid.TileSpacingX != 16 || grid.TileSpacingY != 0 {
		t.Errorf("expected TileSpacingX/TileSpacingY 16/0, got %d/%d", grid.TileSpacingX, grid.TileSpacingY)
	}
}

// TestParse_TileSingleValue_AppliesToBothAxes covers a real-file shape found
// by backlog item 007's corpus scan ("Otherworldly Forest"'s cloud layer):
// `tile` given as a single bare value instead of the documented "a,b" pair —
// applied to both axes, the same shorthand-to-symmetric convention already
// established for `tile`'s own real-world authoring habits.
func TestParse_TileSingleValue_AppliesToBothAxes(t *testing.T) {
	src := `[BG cloud]
type = normal
spriteno = 0,0
tile = 1
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.Elements) != 1 {
		t.Fatalf("expected 1 Element, got %d", len(s.Elements))
	}
	el := s.Elements[0]
	if el.TileX != 1 || el.TileY != 1 {
		t.Errorf("expected TileX/TileY 1/1, got %d/%d", el.TileX, el.TileY)
	}
}

// TestParse_TileSpacingSingleValue_AppliesToBothAxes mirrors
// TestParse_TileSingleValue_AppliesToBothAxes for `tilespacing` — the same
// real file's corpus scan found the identical single-value shorthand on a
// second BG element's `tilespacing` key, confirming this isn't a `tile`-only
// quirk but the same authoring habit applied to a sibling key.
func TestParse_TileSpacingSingleValue_AppliesToBothAxes(t *testing.T) {
	src := `[BG grid]
type = normal
spriteno = 0,0
tilespacing = 10
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.Elements) != 1 {
		t.Fatalf("expected 1 Element, got %d", len(s.Elements))
	}
	el := s.Elements[0]
	if el.TileSpacingX != 10 || el.TileSpacingY != 10 {
		t.Errorf("expected TileSpacingX/TileSpacingY 10/10, got %d/%d", el.TileSpacingX, el.TileSpacingY)
	}
}

// TestParse_ZOffsetAsDecimal_ReadsWholePart covers a real-file shape found by
// backlog item 007's corpus scan ("The_Great_Cave_Offensive"): `zoffset`
// written with a redundant decimal point ("555.0") even though it's an
// integer field. Ikemen GO's Atoi stops at the '.', so the whole part is read
// (src/common.go:191-224 @ 54d4148a).
func TestParse_ZOffsetAsDecimal_ReadsWholePart(t *testing.T) {
	src := `[StageInfo]
zoffset = 555.0
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.BGdef.ZOffset != 555 {
		t.Errorf("expected ZOffset 555, got %d", s.BGdef.ZOffset)
	}
}

// TestParse_StageInfoXScaleYScale_ParsesNonDefaultValues covers backlog item
// 012: a real Ikemen GO stage (Dengeki_Subway.def) authors BG sprite art
// larger than localcoord and relies on "[StageInfo]"'s xscale/yscale to
// scale it down at draw time. The leading-dot decimal shape (".35", no
// leading zero) is exactly how that real file writes it, and atof reads it
// without any extra tolerance.
func TestParse_StageInfoXScaleYScale_ParsesNonDefaultValues(t *testing.T) {
	src := `[StageInfo]
localcoord = 320,240
xscale = .35
yscale = .35
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.BGdef.XScale != 0.35 || s.BGdef.YScale != 0.35 {
		t.Errorf("expected XScale/YScale 0.35/0.35, got %v/%v", s.BGdef.XScale, s.BGdef.YScale)
	}
}

// TestParse_StageInfoWithoutXScaleYScaleKeys_DefaultsToOne covers the
// "keys absent from [StageInfo]" case backlog item 012 requires: MUGEN/
// Ikemen GO themselves default an omitted xscale/yscale to 1 (no scaling).
func TestParse_StageInfoWithoutXScaleYScaleKeys_DefaultsToOne(t *testing.T) {
	src := `[StageInfo]
localcoord = 320,240
zoffset = 200
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.BGdef.XScale != 1 || s.BGdef.YScale != 1 {
		t.Errorf("expected XScale/YScale to default to 1/1, got %v/%v", s.BGdef.XScale, s.BGdef.YScale)
	}
}

// TestParse_NoStageInfoSection_LeavesXScaleYScaleAtZeroValue confirms the
// xscale/yscale default is scoped to a present-but-key-omitting
// "[StageInfo]" section, not applied speculatively whenever the section is
// missing entirely — consistent with TestParse_EmptyInput_ReturnsZeroValueStageAndNoError's
// existing zero-value guarantee for the rest of BGdef.
func TestParse_NoStageInfoSection_LeavesXScaleYScaleAtZeroValue(t *testing.T) {
	src := `[Info]
name = "No StageInfo Here"
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.BGdef.XScale != 0 || s.BGdef.YScale != 0 {
		t.Errorf("expected XScale/YScale to stay at the zero value 0/0 with no [StageInfo] section, got %v/%v", s.BGdef.XScale, s.BGdef.YScale)
	}
}

// Ikemen GO reads a BG element's type by the first letter of its value,
// case-insensitive (src/stage.go:211-232 @ 54d4148a).
func TestParse_ElementTypeValue_IsReadByFirstLetter(t *testing.T) {
	cases := []struct {
		value string
		want  BGElementType
	}{
		{"normal", BGElementNormal},
		{"N", BGElementNormal},
		{"anim", BGElementAnim},
		{"anime", BGElementAnim},
		{"anim0", BGElementAnim},
		{"Parallax", BGElementParallax},
		{"Anim", BGElementAnim},
		{"VIDEO", BGElementVideo},
		{"Dummy", BGElementDummy},
		{"p", BGElementParallax},
		{"video", BGElementVideo},
		{"d", BGElementDummy},
		{"dummy", BGElementDummy},
	}
	for _, c := range cases {
		s, err := Parse(strings.NewReader("[BG x]\nType = " + c.value + "\nlayerno = 1\n"))
		if err != nil {
			t.Fatalf("type = %q: unexpected error: %v", c.value, err)
		}
		if len(s.Elements) != 1 {
			t.Fatalf("type = %q: expected 1 element, got %+v", c.value, s.Elements)
		}
		if s.Elements[0].Type != c.want {
			t.Errorf("type = %q: expected %q, got %+v", c.value, c.want, s.Elements)
		}
		if s.Elements[0].LayerNo != 1 {
			t.Errorf("type = %q: expected layerno 1 to be read, got %d", c.value, s.Elements[0].LayerNo)
		}
	}
}

func TestParse_DummyAndVideoElements_KeepIDAndStartButNotSpriteOrAction(t *testing.T) {
	for _, typ := range []string{"dummy", "video"} {
		s, err := Parse(strings.NewReader("[BG x]\ntype = " + typ + "\nid = 7\nstart = 5,6\nspriteno = 3,4\nactionno = 9\n"))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", typ, err)
		}
		el := s.Elements[0]
		if el.ID != 7 || el.StartX != 5 || el.StartY != 6 {
			t.Errorf("%s: expected id 7 and start 5,6, got %+v", typ, el)
		}
		if el.Sprite != (SpriteRef{}) || !el.NoSprite || el.ActionNumber != 0 {
			t.Errorf("%s: expected spriteno and actionno ignored, got %+v", typ, el)
		}
	}
}

// An element whose type is absent, empty or starts with an unknown letter
// stays untyped: Ikemen GO keeps it at its defaults, reads none of its other
// keys and draws nothing (src/stage.go:215-217, 231-232 @ 54d4148a).
func TestParse_UntypedElement_StaysAtDefaults(t *testing.T) {
	body := "id = 5\nspriteno = 4,0\nstart = 3,4\nlayerno = 1\ndelta = 2,2\nactionno = 8\n"
	sources := map[string]string{
		"absent":         "[BG x]\n" + body,
		"keys around":    "[BG x]\nid = 5\nspriteno = 4,0\n" + "type = xyz\n" + "start = 3,4\nlayerno = 1\ndelta = 2,2\nactionno = 8\n",
		"unknown letter": "[BG x]\ntype = xyz\n" + body,
		"empty":          "[BG x]\ntype =\n" + body,
		"type last":      "[BG x]\n" + body + "type = \n",
	}
	want := BGElement{Name: "x", NoSprite: true, NoAction: true, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1}
	for name, src := range sources {
		s, err := Parse(strings.NewReader(src))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		if len(s.Elements) != 1 || s.Elements[0] != want {
			t.Errorf("%s: expected %+v, got %+v", name, want, s.Elements)
		}
	}
}

// Ikemen GO keeps the raw value of a type line, quotes included
// (src/stage.go:218, src/common.go:1083-1088 @ 54d4148a), so a value that does
// not start with a letter is untyped.
func TestParse_ElementTypeValue_NonLetterFirstCharacterIsUntyped(t *testing.T) {
	for _, value := range []string{`"normal"`, "1normal"} {
		s, err := Parse(strings.NewReader("[BG x]\ntype = " + value + "\nlayerno = 1\n"))
		if err != nil {
			t.Fatalf("type = %s: unexpected error: %v", value, err)
		}
		if s.Elements[0].Type != BGElementUntyped || s.Elements[0].LayerNo != 0 {
			t.Errorf("type = %s: expected an untyped element at defaults, got %+v", value, s.Elements[0])
		}
	}
}

// Only the first type line of a section counts.
func TestParse_ElementTypeValue_FirstTypeLineWins(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = anim\ntype = normal\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Elements[0].Type != BGElementAnim {
		t.Errorf("expected anim from the first type line, got %q", s.Elements[0].Type)
	}
}

func TestParse_UntypedFirstTypeLine_LaterTypeLineIgnored(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = xyz\ntype = normal\nlayerno = 1\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Elements[0].Type != BGElementUntyped || s.Elements[0].LayerNo != 0 {
		t.Errorf("expected an untyped element at defaults, got %+v", s.Elements[0])
	}
}

// Ikemen GO never reads the keys it ignores, so a malformed one does not stop
// the stage from loading.
func TestParse_IgnoredKeysMalformed_ParsesWithoutError(t *testing.T) {
	sources := map[string]string{
		"dummy spriteno": "[BG x]\ntype = dummy\nspriteno = 10\n",
		"video actionno": "[BG x]\ntype = video\nactionno = abc\n",
		"untyped start":  "[BG x]\nstart = abc\n",
		"untyped sprite": "[BG x]\nspriteno = 10\nactionno = z\n",
	}
	for name, src := range sources {
		if _, err := Parse(strings.NewReader(src)); err != nil {
			t.Errorf("%s: unexpected error: %v", name, err)
		}
	}
}

func TestParse_UnrecognizedSectionsAndKeys_AreSkipped(t *testing.T) {
	src := `[Info]
name = "Some Stage"
does-not-exist = 1

[Shadow]
intensity = 128

[Camera]
boundleft = -50
notarealkey = whatever
boundright = 50
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.CameraBounds.Left != -50 || s.CameraBounds.Right != 50 {
		t.Errorf("expected CameraBounds.Left/Right -50/50 despite surrounding unknown sections/keys, got %d/%d", s.CameraBounds.Left, s.CameraBounds.Right)
	}
}

// TestParse_MusicSection_DecodesBgmusicIntoMusicFile covers backlog item
// 013's nominal path: a "[Music]" section's "bgmusic" key becomes
// Stage.MusicFile.
func TestParse_MusicSection_DecodesBgmusicIntoMusicFile(t *testing.T) {
	src := `[Music]
bgmusic = stage.ogg
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.MusicFile != "stage.ogg" {
		t.Errorf("expected MusicFile %q, got %q", "stage.ogg", s.MusicFile)
	}
}

// TestParse_NoMusicSection_LeavesMusicFileEmpty covers this item's own
// acceptance criterion: a stage .def with no "[Music]" section at all still
// parses successfully, with MusicFile left at its zero value.
func TestParse_NoMusicSection_LeavesMusicFileEmpty(t *testing.T) {
	src := `[Info]
name = "Some Stage"
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.MusicFile != "" {
		t.Errorf("expected empty MusicFile when no [Music] section is present, got %q", s.MusicFile)
	}
}

// TestParse_MusicSectionWithoutBgmusicKey_LeavesMusicFileEmpty covers this
// item's own acceptance criterion for an empty path: a "[Music]" section
// present but with no usable "bgmusic" value (blank value, or only the
// unrelated "bgvolume" key real fixtures also carry) still parses
// successfully, with MusicFile left empty rather than erroring.
func TestParse_MusicSectionWithoutBgmusicKey_LeavesMusicFileEmpty(t *testing.T) {
	src := `[Music]
bgmusic =
bgvolume = 255
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.MusicFile != "" {
		t.Errorf("expected empty MusicFile for a blank bgmusic value, got %q", s.MusicFile)
	}
}

// TestParse_MusicSectionKeyIsCaseInsensitive_DecodesBgmusic mirrors this
// parser's existing case-insensitive key matching convention (every other
// recognized key is matched via strings.EqualFold).
func TestParse_MusicSectionKeyIsCaseInsensitive_DecodesBgmusic(t *testing.T) {
	src := `[Music]
BGMUSIC = stage.ogg
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.MusicFile != "stage.ogg" {
		t.Errorf("expected MusicFile %q from an uppercase key, got %q", "stage.ogg", s.MusicFile)
	}
}

// TestParse_MusicPathWithSpacesUnquoted_DecodesVerbatim covers a real-world
// authoring habit found in testdata/ikemen-go-3d-model-stage.def: an
// unquoted bgmusic path containing spaces, relying on the parser taking the
// rest of the line as the value rather than splitting on whitespace.
func TestParse_MusicPathWithSpacesUnquoted_DecodesVerbatim(t *testing.T) {
	src := `[Music]
bgmusic = ../../stages/Guilty Gear Xrd - Neo New York/theme.ogg
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "../../stages/Guilty Gear Xrd - Neo New York/theme.ogg"
	if s.MusicFile != want {
		t.Errorf("expected MusicFile %q, got %q", want, s.MusicFile)
	}
}

// An empty file still gets Ikemen GO's camera and bound defaults
// (camera.go:79, 85, 88; stage.go:1147-1148, 1161-1174), everything else stays zero.
func TestParse_EmptyInput_ReturnsIkemenGODefaultsAndNoError(t *testing.T) {
	s, err := Parse(strings.NewReader(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Elements != nil {
		t.Errorf("expected nil Elements, got %v", s.Elements)
	}
	wantBGdef := BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240, ZoomOut: 1, ZoomIn: 1, Tension: 50}
	wantStarts := PlayerStarts{PartnerSpacing: 25}
	wantStarts.Players[0].X, wantStarts.Players[1].X = -70, 70
	if s.BGdef != wantBGdef || s.CameraBounds != (CameraBounds{}) || s.StageBoundaries != (StageBoundaries{Left: -1000, Right: 1000}) || s.PlayerStarts != wantStarts {
		t.Errorf("expected Ikemen GO's defaults only, got %+v", s)
	}
}

func TestParse_IkemenGoThreeDStageSample_PopulatesModelCameraScalingAndZAxisFields(t *testing.T) {
	// Field/key names and shapes verified against Ikemen GO's own source
	// (github.com/ikemen-engine/Ikemen-GO src/stage.go, 2026-08): the model
	// file path lives in [BGdef]'s own "model" key (mirroring "spr"), never
	// inside [Model] itself; [Model] is read as a single stage-wide block,
	// not a repeatable "[Model name]" section; topbound/botbound and every
	// [Scaling] key are read as floats, not integers.
	src := `[BGDef]
spr = stage0.sff
model = stage3d.glb

[Model]
offset = 0,-0.25,-1
scale = 0.5,0.5,0.5
environment = stage.hdr
environmentintensity = 1.2

[StageInfo]
localcoord = 320,240
zoffset = 220

[Camera]
boundleft = -180
boundright = 180
boundhigh = -240
boundlow = 0
zoomout = 0.75
zoomin = 1.5
near = 1
far = 10000
fov = 40
yshift = 0.5

[Scaling]
depthtoscreen = 0.5
topz = 0
botz = 50
topscale = 1
botscale = 1.2

[PlayerInfo]
leftbound = -1000
rightbound = 1000
topbound = -50
botbound = 50
p1startz = -10
p2startz = 10
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.BGdef.ModelFile != "stage3d.glb" {
		t.Errorf("expected BGdef.ModelFile %q, got %q", "stage3d.glb", s.BGdef.ModelFile)
	}
	if s.BGdef.Near != 1 || s.BGdef.Far != 10000 || s.BGdef.FOV != 40 || s.BGdef.YShift != 0.5 {
		t.Errorf("expected BGdef Near/Far/FOV/YShift 1/10000/40/0.5, got %v/%v/%v/%v", s.BGdef.Near, s.BGdef.Far, s.BGdef.FOV, s.BGdef.YShift)
	}

	wantModel := Model{
		OffsetX: 0, OffsetY: -0.25, OffsetZ: -1,
		ScaleX: 0.5, ScaleY: 0.5, ScaleZ: 0.5,
		Environment:          "stage.hdr",
		EnvironmentIntensity: 1.2,
	}
	if s.Model != wantModel {
		t.Errorf("expected Model %+v, got %+v", wantModel, s.Model)
	}

	wantScaling := Scaling{DepthToScreen: 0.5, TopZ: 0, BottomZ: 50, TopScale: 1, BottomScale: 1.2}
	if s.Scaling != wantScaling {
		t.Errorf("expected Scaling %+v, got %+v", wantScaling, s.Scaling)
	}

	if s.StageBoundaries.TopBound != -50 || s.StageBoundaries.BottomBound != 50 {
		t.Errorf("expected StageBoundaries TopBound/BottomBound -50/50, got %v/%v", s.StageBoundaries.TopBound, s.StageBoundaries.BottomBound)
	}
	wantStartZ := PlayerStartZ{P1: -10, P2: 10}
	if s.PlayerStartZ != wantStartZ {
		t.Errorf("expected PlayerStartZ %+v, got %+v", wantStartZ, s.PlayerStartZ)
	}
}

func TestParse_TwoDOnlyStage_LeavesThreeDFieldsAtZeroValue(t *testing.T) {
	src := `[BGDef]
spr = stage0.sff

[Camera]
boundleft = -100
boundright = 100
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.BGdef.ModelFile != "" {
		t.Errorf("expected empty ModelFile for a 2D-only stage, got %q", s.BGdef.ModelFile)
	}
	if s.Model != (Model{}) || s.Scaling != (Scaling{}) || s.PlayerStartZ != (PlayerStartZ{}) {
		t.Errorf("expected zero-value Model/Scaling/PlayerStartZ for a 2D-only stage, got %+v / %+v / %+v", s.Model, s.Scaling, s.PlayerStartZ)
	}
	if s.StageBoundaries.TopBound != 0 || s.StageBoundaries.BottomBound != 0 {
		t.Errorf("expected zero-value TopBound/BottomBound for a 2D-only stage, got %v/%v", s.StageBoundaries.TopBound, s.StageBoundaries.BottomBound)
	}
}

func TestParse_AllEightPlayerStartZKeys_PopulateDistinctFields(t *testing.T) {
	src := `[PlayerInfo]
p1startz = 1
p2startz = 2
p3startz = 3
p4startz = 4
p5startz = 5
p6startz = 6
p7startz = 7
p8startz = 8
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := PlayerStartZ{P1: 1, P2: 2, P3: 3, P4: 4, P5: 5, P6: 6, P7: 7, P8: 8}
	if s.PlayerStartZ != want {
		t.Errorf("expected PlayerStartZ %+v, got %+v", want, s.PlayerStartZ)
	}
}

func TestParse_InvalidModelOffset_ReturnsLineNumberedError(t *testing.T) {
	src := `[Model]
offset = notatriple
`
	_, err := Parse(strings.NewReader(src))
	if err == nil {
		t.Fatal("expected an error for a malformed offset triple")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("expected the error to name line 2, got: %v", err)
	}
}

func TestParse_MalformedSectionHeader_ReturnsLineNumberedError(t *testing.T) {
	src := `[Camera]
boundleft = -10
[BG broken
type = normal
`

	_, err := Parse(strings.NewReader(src))
	if err == nil {
		t.Fatal("expected an error for a section header missing its closing bracket")
	}
	if !strings.Contains(err.Error(), "line 3") {
		t.Errorf("expected the error to name line 3, got: %v", err)
	}
}

func TestParse_NonKeyValueLineInsideKnownSection_IsIgnored(t *testing.T) {
	src := `[Camera]
; a decorative separator below, not a key=value pair
----------------------
boundleft = -20
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.CameraBounds.Left != -20 {
		t.Errorf("expected CameraBounds.Left -20, got %d", s.CameraBounds.Left)
	}
}

func TestParse_NoInfoSection_LeavesNameAndAuthorEmpty(t *testing.T) {
	src := `[BGDef]
spr = stage0.sff
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Name != "" || s.Author != "" {
		t.Errorf("expected empty Name/Author with no [Info] section, got %q/%q", s.Name, s.Author)
	}
}

func TestParse_InfoSectionMissingAuthorKey_LeavesAuthorEmpty(t *testing.T) {
	src := `[Info]
name = "Training Room"
`

	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Name != "Training Room" {
		t.Errorf("expected Name %q, got %q", "Training Room", s.Name)
	}
	if s.Author != "" {
		t.Errorf("expected empty Author when the key is absent, got %q", s.Author)
	}
}

func TestParse_ReaderFailure_ReturnsWrappedError(t *testing.T) {
	_, err := Parse(errorReader{})
	if err == nil {
		t.Fatal("expected an error when the reader itself fails")
	}
}

// errorReader is an io.Reader that always fails, used to exercise Parse's
// scanner-error path.
type errorReader struct{}

func (errorReader) Read(_ []byte) (int, error) {
	return 0, errors.New("boom")
}

func TestParse_RepeatedLayerNo_FirstValueWins(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = normal\nlayerno = 0\nlayerno = 1\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := s.Elements[0].LayerNo; got != 0 {
		t.Errorf("expected LayerNo 0 from the first line, got %d", got)
	}
}

func TestParse_RepeatedStartSpritenoAndID_FirstValueWins(t *testing.T) {
	src := "[BG x]\ntype = normal\nstart = 1,2\nspriteno = 3,4\nid = 7\nstart = 5,6\nspriteno = 8,9\nid = 10\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	el := s.Elements[0]
	if el.StartX != 1 || el.StartY != 2 {
		t.Errorf("expected start 1,2, got %v,%v", el.StartX, el.StartY)
	}
	if el.Sprite != (SpriteRef{Group: 3, Image: 4}) || el.NoSprite {
		t.Errorf("expected sprite 3,4, got %+v (NoSprite %v)", el.Sprite, el.NoSprite)
	}
	if el.ID != 7 {
		t.Errorf("expected ID 7, got %d", el.ID)
	}
}

func TestParse_RepeatedKeyWithOtherCase_FirstValueWins(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = normal\nLayerNo = 0\nlayerno = 1\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := s.Elements[0].LayerNo; got != 0 {
		t.Errorf("expected LayerNo 0, got %d", got)
	}
}

func TestParse_MalformedLaterDuplicate_LoadsWithFirstValue(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = normal\nlayerno = 2\nlayerno = x\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := s.Elements[0].LayerNo; got != 2 {
		t.Errorf("expected LayerNo 2, got %d", got)
	}
}

func TestParse_EmptyFirstStart_KeepsDefaultAndBlocksLaterLine(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = normal\nstart =\nstart = 5,6\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if el := s.Elements[0]; el.StartX != 0 || el.StartY != 0 {
		t.Errorf("expected start 0,0, got %v,%v", el.StartX, el.StartY)
	}
}

func TestParse_LoneEmptyStart_LoadsWithDefault(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = normal\nstart =\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if el := s.Elements[0]; el.StartX != 0 || el.StartY != 0 {
		t.Errorf("expected start 0,0, got %v,%v", el.StartX, el.StartY)
	}
}

func TestParse_EmptySpriteno_LeavesNoSprite(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = normal\nspriteno =\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !s.Elements[0].NoSprite {
		t.Errorf("expected NoSprite to stay true, got %+v", s.Elements[0])
	}
}

func TestParse_KeyLineWithoutEquals_BlocksLaterLine(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = normal\nlayerno 1\nlayerno = 2\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := s.Elements[0].LayerNo; got != 0 {
		t.Errorf("expected LayerNo 0, got %d", got)
	}
}

func TestParse_KeyNameEndsAtSpace_ReadsValueAfterEquals(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype = normal\nlayerno junk = 3\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := s.Elements[0].LayerNo; got != 3 {
		t.Errorf("expected LayerNo 3, got %d", got)
	}
}

func TestParse_TypeLineWithoutEquals_IsUntypedAndBlocksLaterType(t *testing.T) {
	s, err := Parse(strings.NewReader("[BG x]\ntype normal\ntype = normal\nlayerno = 1\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if el := s.Elements[0]; el.Type != BGElementUntyped || el.LayerNo != 0 {
		t.Errorf("expected untyped element at defaults, got %+v", el)
	}
}

func TestParse_Actionno_SetsNoActionFalseOnlyWhenReadByType(t *testing.T) {
	src := `[BG a]
type = anim
actionno = 0

[BG b]
type = anim
spriteno = 1,1

[BG c]
type = dummy
actionno = 5

[BG d]
type = video
actionno = 5
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	want := map[string]bool{"a": false, "b": true, "c": true, "d": true}
	for _, el := range s.Elements {
		if el.NoAction != want[el.Name] {
			t.Errorf("element %s: NoAction = %v, want %v", el.Name, el.NoAction, want[el.Name])
		}
	}
}

// Numbers are read as Ikemen GO's Atoi/Atof read them (src/common.go:191-270
// @ 54d4148a): the leading part counts and trailing text is ignored. The
// expected values below are derived by hand from that source.

func mustParseString(t *testing.T, src string) Stage {
	t.Helper()
	return mustParseBytes(t, []byte(src))
}

func TestParse_ZOffsetWithTrailingShiftJISSpaces_ReadsLeadingNumber(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nzoffset = 222\x81\x40\x81\x40\n")
	if s.BGdef.ZOffset != 222 {
		t.Errorf("ZOffset = %d, want 222", s.BGdef.ZOffset)
	}
}

func TestParse_ZOffsetWithDecimalPart_Truncates(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nzoffset = 555.7\n")
	if s.BGdef.ZOffset != 555 {
		t.Errorf("ZOffset = %d, want 555 (Atoi stops at the '.')", s.BGdef.ZOffset)
	}
}

func TestParse_SpriteNoWithEmptyPartAndExtraPart_ReadsFirstTwo(t *testing.T) {
	s := mustParseString(t, "[BG x]\ntype = normal\nspriteno = 0,8,,A1\n")
	if got := s.Elements[0].Sprite; got != (SpriteRef{Group: 0, Image: 8}) {
		t.Errorf("Sprite = %+v, want {0 8}", got)
	}
}

func TestParse_SpriteNoWithEmptyFirstPart_KeepsGroup(t *testing.T) {
	s := mustParseString(t, "[BG x]\ntype = normal\nspriteno = ,8\n")
	if got := s.Elements[0].Sprite; got != (SpriteRef{Group: 0, Image: 8}) {
		t.Errorf("Sprite = %+v, want {0 8}", got)
	}
}

func TestParse_DeltaWithWhitespaceInsideAPart_StopsTheList(t *testing.T) {
	s := mustParseString(t, "[BG x]\ntype = parallax\ndelta = 0.5 , 7\n")
	el := s.Elements[0]
	if el.DeltaX != 0.5 || el.DeltaY != 1 {
		t.Errorf("Delta = %v,%v, want 0.5,1 (readF32ForStage stops after \"0.5 \")", el.DeltaX, el.DeltaY)
	}
}

func TestParse_NumberWithoutLeadingDigit_ReadsZero(t *testing.T) {
	s := mustParseString(t, "[Camera]\ntension = abc\n")
	if s.BGdef.Tension != 0 {
		t.Errorf("Tension = %d, want 0 (the default 50 is overwritten)", s.BGdef.Tension)
	}
}

func TestParse_EmptyNumber_KeepsCurrentValue(t *testing.T) {
	s := mustParseString(t, "[Camera]\ntension =\n[StageInfo]\nxscale =\n")
	if s.BGdef.Tension != 50 || s.BGdef.XScale != 1 {
		t.Errorf("Tension/XScale = %d/%v, want the defaults 50/1", s.BGdef.Tension, s.BGdef.XScale)
	}
}

func TestParse_IntegerBeyondInt32_ClampsLikeAtoi(t *testing.T) {
	s := mustParseString(t, "[Camera]\nboundleft = -99999999999\nboundright = 99999999999\n")
	if s.CameraBounds.Left != -2147483648 || s.CameraBounds.Right != 2147483647 {
		t.Errorf("Left/Right = %d/%d, want -2147483648/2147483647", s.CameraBounds.Left, s.CameraBounds.Right)
	}
}

func TestParse_FloatWithExponent_ReadsExponent(t *testing.T) {
	s := mustParseString(t, "[Camera]\nzoomout = 1e2\nzoomin = 25e-1\n")
	if s.BGdef.ZoomOut != 100 || s.BGdef.ZoomIn != 2.5 {
		t.Errorf("ZoomOut/ZoomIn = %v/%v, want 100/2.5", s.BGdef.ZoomOut, s.BGdef.ZoomIn)
	}
}

func TestParse_LocalCoordWithOnePart_KeepsHeight(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nlocalcoord = 640\n")
	if s.BGdef.LocalCoordWidth != 640 || s.BGdef.LocalCoordHeight != 240 {
		t.Errorf("localcoord = %d,%d, want 640,240", s.BGdef.LocalCoordWidth, s.BGdef.LocalCoordHeight)
	}
}

func TestParse_BGCtrlTimesWithTrailingText_ReadLeadingNumber(t *testing.T) {
	s := mustParseString(t, "[BGCtrlDef x]\nlooptime = 4abc\n[BGCtrl 1]\ntype = Visible\ntime = 3\x81\x40\n")
	def := s.BGCtrlDefs[0]
	if def.LoopTime != 4 || def.Controllers[0].Time != 3 {
		t.Errorf("LoopTime/Time = %d/%d, want 4/3", def.LoopTime, def.Controllers[0].Time)
	}
}

func TestParse_FrameLineWithTrailingText_ReadsLeadingNumbers(t *testing.T) {
	s := mustParseString(t, "[Begin Action 1]\n5x, 6 7, 0,0, 8y\n")
	if got := s.Animations[1].Frames[0]; got.Sprite != (SpriteRef{Group: 5, Image: 6}) || got.Time != 8 {
		t.Errorf("frame = %+v, want sprite {5 6}, time 8", got)
	}
}

func TestParse_NumbersWithTrailingTextInEverySection_ReadLeadingNumber(t *testing.T) {
	src := "[StageInfo]\nzoffsetlink = 7x\nxscale = 0.5x\n" +
		"[PlayerInfo]\ntopbound = -7x\nleftbound = -300.9y\np1startz = 9x\n" +
		"[Camera]\nfov = 40x\n" +
		"[Bound]\nscreenleft = 20x\n" +
		"[Scaling]\ntopz = 5x\n" +
		"[BG a]\ntype = normal\nid = 3x\nlayerno = 2x\nstart = 4x,5.9y\nxscale = 2x,3y\n"
	s := mustParseString(t, src)
	if s.BGdef.ZOffsetLink == nil || *s.BGdef.ZOffsetLink != 7 {
		t.Errorf("ZOffsetLink = %v, want 7", s.BGdef.ZOffsetLink)
	}
	if s.BGdef.XScale != 0.5 || s.BGdef.FOV != 40 || s.Scaling.TopZ != 5 {
		t.Errorf("XScale/FOV/TopZ = %v/%v/%v, want 0.5/40/5", s.BGdef.XScale, s.BGdef.FOV, s.Scaling.TopZ)
	}
	if s.StageBoundaries.TopBound != -7 || s.StageBoundaries.Left != -300 || s.PlayerStartZ.P1 != 9 {
		t.Errorf("TopBound/Left/P1 = %v/%d/%d, want -7/-300/9", s.StageBoundaries.TopBound, s.StageBoundaries.Left, s.PlayerStartZ.P1)
	}
	if got := s.StageBoundaries.ScreenLeft; got == nil || *got != 20 {
		t.Errorf("ScreenLeft = %v, want 20", got)
	}
	el := s.Elements[0]
	if el.ID != 3 || el.LayerNo != 2 || el.StartX != 4 || el.StartY != 5 || el.XScaleTop != 2 || el.XScaleBottom != 3 {
		t.Errorf("element = %+v, want id 3, layerno 2, start 4,5, xscale 2,3", el)
	}
}

func TestParse_EmptyScreenLeft_StaysUnset(t *testing.T) {
	s := mustParseString(t, "[Bound]\nscreenleft =\n")
	if s.StageBoundaries.ScreenLeft != nil {
		t.Errorf("ScreenLeft = %d, want unset", *s.StageBoundaries.ScreenLeft)
	}
}

func TestParse_ZOffsetLinkAndScreenLeftWithoutAnyPart_StayUnset(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nzoffsetlink = ,\n[Bound]\nscreenleft = , \n")
	if s.BGdef.ZOffsetLink != nil || s.StageBoundaries.ScreenLeft != nil {
		t.Errorf("ZOffsetLink/ScreenLeft = %v/%v, want both unset (no part to read)", s.BGdef.ZOffsetLink, s.StageBoundaries.ScreenLeft)
	}
}

func TestParse_ScreenLeftWithoutDigits_ReadsZero(t *testing.T) {
	s := mustParseString(t, "[Bound]\nscreenleft = abc\n")
	if got := s.StageBoundaries.ScreenLeft; got == nil || *got != 0 {
		t.Errorf("ScreenLeft = %v, want 0", got)
	}
}

// leftbound and rightbound are floats in Ikemen GO (ReadF32); the model keeps
// their whole part.
func TestParse_PlayerBoundsReadAsFloats_KeepWholePart(t *testing.T) {
	s := mustParseString(t, "[PlayerInfo]\nleftbound = 1e2x\nrightbound = -12.7\n")
	if s.StageBoundaries.Left != 100 || s.StageBoundaries.Right != -12 {
		t.Errorf("Left/Right = %d/%d, want 100/-12", s.StageBoundaries.Left, s.StageBoundaries.Right)
	}
}

// Ikemen GO links the ground line only when zoffsetlink >= 0 (stage.go:1758
// @ 54d4148a), so a negative link does not match an element with that id.
func TestParse_NegativeZOffsetLink_DoesNotLink(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nzoffset = 10\nzoffsetlink = -1\n[BG a]\ntype = normal\nid = -1\nstart = 0,100\n")
	if s.BGdef.ResolvedZOffset != 10 {
		t.Errorf("ResolvedZOffset = %d, want 10 (no link)", s.BGdef.ResolvedZOffset)
	}
}
