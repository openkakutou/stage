package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// fullShadowSection writes every key Ikemen GO reads in "[Shadow]"
// (src/stage.go:1568-1610 @ 54d4148a), each with a value no default holds.
const fullShadowSection = "[Shadow]\nintensity = 90\ncolor = 10,20,30\nxscale = 0.8\nyscale = -0.5\n" +
	"fade.range = -400,-100\nxshear = 0.3\nangle = 15\nxangle = 20\nyangle = 25\nfocallength = 1500\n" +
	"projection = Perspective2\noffset = 4,-6\nwindow = -50,-60,70,80\nydelta = 0.5\n" +
	"shader.name = \"Blur\"\nshader.param0 = 1.5\nshader.param15 = -2\n" +
	"shader.tex1.anim = 7\nshader.tex1.spr = 3,4\nshader.tex2.spr = 5,6\n"

// fullReflectionSection writes every key Ikemen GO reads in "[Reflection]"
// (src/stage.go:1613-1651 @ 54d4148a).
const fullReflectionSection = "[Reflection]\nintensity = 70\ncolor = 40,50,60\nlayerno = -1\nxscale = 1.2\nyscale = 0.9\n" +
	"fade.range = -300,-40\nxshear = -0.2\nangle = 5\nxangle = 6\nyangle = 7\nfocallength = 900\n" +
	"projection = perspective\noffset = 1,2\nwindow = 1,2,3,4\nydelta = 1.5\n" +
	"shader.name = wave\nshader.param3 = 9\nshader.tex2.anim = 2\nshader.tex1.spr = 8,9\n"

func TestParse_NoShadowNorReflectionSection_GivesIkemenGOsDefaults(t *testing.T) {
	s := mustParseString(t, "[Info]\nname = x\n")

	wantShader := StageShader{Textures: [2]ShaderTexture{
		{Anim: -1, Sprite: SpriteRef{Group: -1, Image: -1}},
		{Anim: -1, Sprite: SpriteRef{Group: -1, Image: -1}},
	}}
	wantShadow := FighterImage{Intensity: 128, XScale: 1, YScale: 0.4, YDelta: 1, Projection: ProjectionOrthographic, Shader: wantShader}
	if s.Shadow != wantShadow {
		t.Errorf("Shadow = %+v, want %+v (stage.go:1166-1169)", s.Shadow, wantShadow)
	}
	wantReflection := Reflection{FighterImage: FighterImage{
		Color: RGB{255, 255, 255}, XScale: 1, YScale: 1, YDelta: 1, Projection: ProjectionOrthographic, Shader: wantShader,
	}}
	if s.Reflection != wantReflection {
		t.Errorf("Reflection = %+v, want %+v (stage.go:1169-1172)", s.Reflection, wantReflection)
	}
}

func TestParse_EmptySectionsKeepTheDefaults(t *testing.T) {
	bare := mustParseString(t, "[Info]\nname = x\n")
	empty := mustParseString(t, "[Info]\nname = x\n[Shadow]\n[Reflection]\n")
	if empty.Shadow != bare.Shadow || empty.Reflection != bare.Reflection {
		t.Errorf("empty sections changed the defaults: %+v / %+v", empty.Shadow, empty.Reflection)
	}
}

func TestParse_ShadowKeys_AreRead(t *testing.T) {
	got := mustParseString(t, fullShadowSection).Shadow
	want := FighterImage{
		Intensity: 90, Color: RGB{10, 20, 30}, XScale: 0.8, YScale: -0.5,
		FadeEnd: -400, FadeBegin: -100, XShear: 0.3, Angle: 15, XAngle: 20, YAngle: 25, FocalLength: 1500,
		Projection: ProjectionPerspective2, OffsetX: 4, OffsetY: -6, Window: [4]float64{-50, -60, 70, 80}, YDelta: 0.5,
		Shader: StageShader{
			Name:   "blur",
			Params: [16]float64{0: 1.5, 15: -2},
			Textures: [2]ShaderTexture{
				{Anim: 7, Sprite: SpriteRef{Group: 3, Image: 4}},
				{Anim: -1, Sprite: SpriteRef{Group: 5, Image: 6}},
			},
		},
	}
	if got != want {
		t.Errorf("Shadow = %+v\nwant     %+v", got, want)
	}
}

func TestParse_ReflectionKeys_AreRead(t *testing.T) {
	got := mustParseString(t, fullReflectionSection).Reflection
	want := Reflection{LayerNo: -1, FighterImage: FighterImage{
		Intensity: 70, Color: RGB{40, 50, 60}, XScale: 1.2, YScale: 0.9,
		FadeEnd: -300, FadeBegin: -40, XShear: -0.2, Angle: 5, XAngle: 6, YAngle: 7, FocalLength: 900,
		Projection: ProjectionPerspective, OffsetX: 1, OffsetY: 2, Window: [4]float64{1, 2, 3, 4}, YDelta: 1.5,
		Shader: StageShader{
			Name:   "wave",
			Params: [16]float64{3: 9},
			Textures: [2]ShaderTexture{
				{Anim: -1, Sprite: SpriteRef{Group: 8, Image: 9}},
				{Anim: 2, Sprite: SpriteRef{Group: -1, Image: -1}},
			},
		},
	}}
	if got != want {
		t.Errorf("Reflection = %+v\nwant       %+v", got, want)
	}
}

func TestParse_ShadowAndReflectionNumbersAreClamped(t *testing.T) {
	s := mustParseString(t, "[Shadow]\nintensity = 300\ncolor = 256,-3,300\n[Reflection]\nintensity = -5\ncolor = 256,256,256\nlayerno = 5\n")
	if s.Shadow.Intensity != 255 || s.Shadow.Color != (RGB{255, 0, 255}) {
		t.Errorf("Shadow intensity/color = %d/%+v, want 255/{255 0 255} (stage.go:1570, 1574)", s.Shadow.Intensity, s.Shadow.Color)
	}
	if s.Reflection.Intensity != 0 || s.Reflection.Color != (RGB{255, 255, 255}) || s.Reflection.LayerNo != 0 {
		t.Errorf("Reflection = %d/%+v/%d, want 0/{255 255 255}/0 (stage.go:1617-1625)", s.Reflection.Intensity, s.Reflection.Color, s.Reflection.LayerNo)
	}
	if got := mustParseString(t, "[Reflection]\nlayerno = -7\n").Reflection.LayerNo; got != -1 {
		t.Errorf("Reflection layerno -7 = %d, want -1", got)
	}
}

func TestParse_ColorWithFewerValuesTakesZeroForTheOthers(t *testing.T) {
	// Ikemen GO reads the colour into r, g and b that start at 0, so the
	// default colour of the reflection (white) is not kept for a missing value.
	s := mustParseString(t, "[Reflection]\ncolor = 10\n[Shadow]\ncolor = 5,,30\n")
	if s.Reflection.Color != (RGB{10, 0, 0}) {
		t.Errorf("Reflection color = %+v, want {10 0 0}", s.Reflection.Color)
	}
	if s.Shadow.Color != (RGB{5, 0, 30}) {
		t.Errorf("Shadow color = %+v, want {5 0 30}", s.Shadow.Color)
	}
}

func TestParse_BlankColorKeepsTheDefault(t *testing.T) {
	s := mustParseString(t, "[Reflection]\ncolor =\nintensity =\n")
	if s.Reflection.Color != (RGB{255, 255, 255}) || s.Reflection.Intensity != 0 {
		t.Errorf("Reflection = %+v, want the defaults", s.Reflection)
	}
}

func TestParse_ListWithAMissingValueKeepsTheDefaultOfThatValue(t *testing.T) {
	s := mustParseString(t, "[Shadow]\nfade.range = ,-80\noffset = ,7\nwindow = 1,,3\n")
	if s.Shadow.FadeEnd != 0 || s.Shadow.FadeBegin != -80 {
		t.Errorf("fade range = %d,%d, want 0,-80", s.Shadow.FadeEnd, s.Shadow.FadeBegin)
	}
	if s.Shadow.OffsetX != 0 || s.Shadow.OffsetY != 7 {
		t.Errorf("offset = %v,%v, want 0,7", s.Shadow.OffsetX, s.Shadow.OffsetY)
	}
	if s.Shadow.Window != [4]float64{1, 0, 3, 0} {
		t.Errorf("window = %v, want [1 0 3 0]", s.Shadow.Window)
	}
}

func TestParse_ProjectionWord_IsReadInAnyCaseAndAnUnknownOneIsIgnored(t *testing.T) {
	cases := map[string]Projection{
		"orthographic":  ProjectionOrthographic,
		" PERSPECTIVE ": ProjectionPerspective,
		"Perspective2":  ProjectionPerspective2,
		"perspective3":  ProjectionOrthographic,
		"":              ProjectionOrthographic,
	}
	for word, want := range cases {
		got := mustParseString(t, "[Shadow]\nprojection = "+word+"\n").Shadow.Projection
		if got != want {
			t.Errorf("projection = %q read as %q, want %q", word, got, want)
		}
	}
}

func TestParse_ShadowSection_ReadsTheFirstSectionAndTheFirstKey(t *testing.T) {
	s := mustParseString(t, "[Shadow]\nintensity = 10\nintensity = 20\n[Shadow]\nintensity = 30\nyscale = 9\n")
	if s.Shadow.Intensity != 10 {
		t.Errorf("intensity = %d, want 10, the first key of the first section", s.Shadow.Intensity)
	}
	if s.Shadow.YScale != 0.4 {
		t.Errorf("yscale = %v, want the default 0.4: the second section is not read", s.Shadow.YScale)
	}
}

func TestParse_ShadowAndReflectionKeysAreCaseInsensitiveAndSectionsAreNotMixed(t *testing.T) {
	s := mustParseString(t, "[REFLECTION]\nIntensity = 60\n[shadow]\nYScale = 0.7\nreflect = 1\nlayerno = -1\n")
	if s.Reflection.Intensity != 60 || s.Shadow.YScale != 0.7 {
		t.Errorf("got reflection intensity %d, shadow yscale %v, want 60 and 0.7", s.Reflection.Intensity, s.Shadow.YScale)
	}
	if s.Shadow.Intensity != 128 || s.Reflection.YScale != 1 || s.Reflection.LayerNo != 0 {
		t.Errorf("a key leaked across sections: %+v / %+v", s.Shadow, s.Reflection)
	}
}

func TestParse_ListsStopAfterAPieceWithTrailingWhitespace(t *testing.T) {
	// readF32ForStage stops after the first piece that holds whitespace once
	// its leading whitespace is dropped (src/common.go:1192-1209).
	s := mustParseString(t, "[Shadow]\noffset = 3 ,9\n")
	if s.Shadow.OffsetX != 3 || s.Shadow.OffsetY != 0 {
		t.Errorf("offset = %v,%v, want 3,0", s.Shadow.OffsetX, s.Shadow.OffsetY)
	}
}

func TestSerialize_DefaultShadowAndReflection_WriteNoSection(t *testing.T) {
	s := mustParseString(t, "[Info]\nname = x\n")
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(buf.String()), "shadow") || strings.Contains(strings.ToLower(buf.String()), "reflection") {
		t.Errorf("a stage with the defaults wrote a section:\n%s", buf.String())
	}
}

func TestSerialize_ShadowAndReflection_AreReadBackEqual(t *testing.T) {
	s := mustParseString(t, fullShadowSection+fullReflectionSection)
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatal(err)
	}
	again := mustParseString(t, buf.String())
	if again.Shadow != s.Shadow || again.Reflection != s.Reflection {
		t.Errorf("read back %+v / %+v\nwant      %+v / %+v\ntext:\n%s", again.Shadow, again.Reflection, s.Shadow, s.Reflection, buf.String())
	}
}

func TestSerialize_Shadow_WritesOnlyTheKeysThatDifferFromTheDefault(t *testing.T) {
	s := mustParseString(t, "[Shadow]\nintensity = 60\ncolor = 0,0,0\nfade.range = 0,0\n")
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "[Shadow]\nintensity = 60\n\n") {
		t.Errorf("want a [Shadow] section holding only intensity = 60, got:\n%s", buf.String())
	}
}

func TestSerialize_ShaderName_IsWrittenQuoted(t *testing.T) {
	s := mustParseString(t, "[Reflection]\nshader.name = wave\n")
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "shader.name = \"wave\"\n") {
		t.Errorf("shader name not written quoted:\n%s", buf.String())
	}
}

func TestStageJSON_CarriesShadowAndReflection(t *testing.T) {
	s := mustParseString(t, "[Shadow]\nintensity = 90\ncolor = 1,2,3\nfade.range = -9,-3\nprojection = perspective\n[Reflection]\nlayerno = -1\n")
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	shadow, _ := out["shadow"].(map[string]any)
	reflection, _ := out["reflection"].(map[string]any)
	if shadow["intensity"] != 90.0 || shadow["fadeEnd"] != -9.0 || shadow["fadeBegin"] != -3.0 || shadow["projection"] != "perspective" || shadow["yScale"] != 0.4 {
		t.Errorf("shadow JSON = %v", shadow)
	}
	color, _ := shadow["color"].(map[string]any)
	if color["r"] != 1.0 || color["g"] != 2.0 || color["b"] != 3.0 {
		t.Errorf("shadow color JSON = %v", shadow["color"])
	}
	if reflection["layerNo"] != -1.0 || reflection["xScale"] != 1.0 {
		t.Errorf("reflection JSON = %v", reflection)
	}
}
