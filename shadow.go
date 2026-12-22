package stage

import (
	"fmt"
	"strconv"
	"strings"
)

// Projection is how a shadow or a reflection is projected when it is rotated
// (.def "projection", Ikemen GO's Projection, src/char.go:160-166 @ 54d4148a).
// Ikemen GO takes the stage's value only when it is not orthographic (src/
// anim.go:1841-1844 @ 54d4148a), so "orthographic" also means the stage sets
// nothing and the fighter's own projection applies.
type Projection string

const (
	ProjectionOrthographic Projection = "orthographic"
	ProjectionPerspective  Projection = "perspective"
	ProjectionPerspective2 Projection = "perspective2"
)

// RGB is a colour, each channel 0 to 255.
type RGB struct {
	R int `json:"r"`
	G int `json:"g"`
	B int `json:"b"`
}

// ShaderTexture is a texture a shader reads (.def "shader.tex1.anim" and
// "shader.tex1.spr", or tex2): an animation, a sprite, or both left at -1
// when the key is absent (src/stage.go:164-170 @ 54d4148a).
type ShaderTexture struct {
	Anim   int       `json:"anim"`
	Sprite SpriteRef `json:"sprite"`
}

// StageShader is the custom shader a stage applies to its shadows or its
// reflections for the whole stage (.def "shader.name", "shader.param0" to
// "shader.param15", "shader.tex1.*" and "shader.tex2.*"; src/stage.go:197-209
// @ 54d4148a). Name is empty when the stage sets none, and is lower case as
// Ikemen GO keeps it.
type StageShader struct {
	Name     string           `json:"name"`
	Params   [16]float64      `json:"params"`
	Textures [2]ShaderTexture `json:"textures"`
}

// FighterImage is what a stage's "[Shadow]" or "[Reflection]" section says of
// the image drawn for each fighter, with Ikemen GO's default for every key
// the file leaves out (src/stage.go:1166-1172, 1568-1651 @ 54d4148a), so a
// consumer reads the value in effect. A fighter can override most of them from
// its own code; the values here are the stage's.
//
// Lengths (OffsetX, OffsetY, FadeEnd, FadeBegin, Window) are in the stage's
// localcoord units: Ikemen GO multiplies them by its local scale to draw (src/
// anim.go:1733-1734, 1881-1883 @ 54d4148a). Angles are degrees.
type FighterImage struct {
	// Intensity is how strong the image is, 0 to 255 (.def "intensity"): the
	// shadow's opacity, the reflection's brightness. Out of range is
	// clamped. The shadow's is 128 by default and the reflection's 0, which
	// turns every reflection off (src/anim.go:1944-1947 @ 54d4148a).
	Intensity int `json:"intensity"`
	// Color tints the image (.def "color", "r,g,b"; each channel is clamped
	// to 0 to 255). Black by default for a shadow and white for a
	// reflection. A value missing from the list is 0, not the default.
	// Ikemen GO draws the shadow black whatever is written when the stage is
	// a MUGEN 1.1 one (src/stage.go:1578-1581 @ 54d4148a); that needs [Info]
	// "mugenversion", "ikemenversion" and the sprite sheet's version, and is
	// not applied here: Color is as written.
	Color RGB `json:"color"`
	// XScale and YScale scale the image (.def "xscale", "yscale"); the
	// defaults are 1 and 0.4 for a shadow, 1 and 1 for a reflection. A
	// negative YScale flips it.
	XScale float64 `json:"xScale"`
	YScale float64 `json:"yScale"`
	// FadeEnd and FadeBegin are the heights of the fighter above the ground
	// between which the image fades out (.def "fade.range", "end,begin": the
	// first value is the end). The height is the fighter's y, which is
	// negative above the ground, so a real range reads "-400,-100". The image
	// is at full strength from FadeBegin up to the ground, fades out between
	// FadeBegin and FadeEnd and is not drawn at FadeEnd or higher up; there
	// is no fade unless FadeBegin is greater than FadeEnd (src/anim.go:
	// 1735-1746 @ 54d4148a). 0,0 by default.
	FadeEnd   int `json:"fadeEnd"`
	FadeBegin int `json:"fadeBegin"`
	// XShear is the horizontal shear of the image (.def "xshear"), 0 by
	// default.
	XShear float64 `json:"xShear"`
	// Angle, XAngle and YAngle rotate the image about the screen's, the
	// horizontal and the vertical axis (.def "angle", "xangle", "yangle"), 0
	// by default.
	Angle  float64 `json:"angle"`
	XAngle float64 `json:"xAngle"`
	YAngle float64 `json:"yAngle"`
	// FocalLength is the focal length of the perspective projection (.def
	// "focallength"); 0 means the fighter's own applies.
	FocalLength float64 `json:"focalLength"`
	// Projection is read from ".def" "projection" (case-insensitive); an
	// unknown word is ignored.
	Projection Projection `json:"projection"`
	// OffsetX and OffsetY move the image (.def "offset", "x,y"), 0,0 by
	// default.
	OffsetX float64 `json:"offsetX"`
	OffsetY float64 `json:"offsetY"`
	// Window clips the image to the box x1, y1, x2, y2 (.def "window"),
	// measured from the fighter's place with y up. All zero, the default,
	// means no clipping (src/anim.go:1868-1900 @ 54d4148a).
	Window [4]float64 `json:"window"`
	// YDelta is the vertical movement of the image per unit of the fighter's
	// height above the ground (.def "ydelta"): 1, the default, keeps the image
	// at the fighter's height, 0 pins it to the ground.
	YDelta float64 `json:"yDelta"`
	// Shader is the custom shader applied to the image.
	Shader StageShader `json:"shader"`
}

// Reflection is a stage's "[Reflection]" section: a FighterImage and the layer
// it is drawn in.
type Reflection struct {
	FighterImage
	// LayerNo is -1 to draw the reflections before the fighters and the layer
	// 0 background, 0 to draw them after the layer 0 background and with the
	// shadows (.def "layerno", clamped to -1 to 0, 0 by default; src/
	// system.go:3737-3769 @ 54d4148a).
	LayerNo int `json:"layerNo"`
}

// defaultShadow is the shadow of a stage that has no "[Shadow]" section
// (src/stage.go:1166-1169 @ 54d4148a).
func defaultShadow() FighterImage {
	return FighterImage{
		Intensity: 128, XScale: 1, YScale: 0.4, YDelta: 1,
		Projection: ProjectionOrthographic, Shader: defaultShader(),
	}
}

// defaultReflection is the reflection of a stage that has no "[Reflection]"
// section (src/stage.go:1169-1172 @ 54d4148a).
func defaultReflection() Reflection {
	return Reflection{FighterImage: FighterImage{
		Color: RGB{255, 255, 255}, XScale: 1, YScale: 1, YDelta: 1,
		Projection: ProjectionOrthographic, Shader: defaultShader(),
	}}
}

// defaultShader is newStageShaderDef (src/stage.go:164-170 @ 54d4148a).
func defaultShader() StageShader {
	absent := ShaderTexture{Anim: -1, Sprite: SpriteRef{Group: -1, Image: -1}}
	return StageShader{Textures: [2]ShaderTexture{absent, absent}}
}

func clampInt(n, low, high int) int {
	if n < low {
		return low
	}
	if n > high {
		return high
	}
	return n
}

// parseReflectionKey applies a "[Reflection]" key=value pair.
func parseReflectionKey(r *Reflection, key, value string) {
	if strings.EqualFold(key, "layerno") {
		readInts(value, &r.LayerNo)
		r.LayerNo = clampInt(r.LayerNo, -1, 0)
		return
	}
	parseFighterImageKey(&r.FighterImage, key, value)
}

// parseFighterImageKey applies a key=value pair of "[Shadow]" or
// "[Reflection]" as Ikemen GO reads it (src/stage.go:1568-1651 @ 54d4148a). A
// key it does not read, such as MUGEN's "reflect", is ignored.
func parseFighterImageKey(img *FighterImage, key, value string) {
	lower := strings.ToLower(key)
	switch lower {
	case "intensity":
		readInts(value, &img.Intensity)
		img.Intensity = clampInt(img.Intensity, 0, 255)
	case "color":
		parseImageColor(img, value)
	case "xscale":
		readFloats(value, &img.XScale)
	case "yscale":
		readFloats(value, &img.YScale)
	case "fade.range":
		readIntsForStage(value, &img.FadeEnd, &img.FadeBegin)
	case "xshear":
		readFloats(value, &img.XShear)
	case "angle":
		readFloats(value, &img.Angle)
	case "xangle":
		readFloats(value, &img.XAngle)
	case "yangle":
		readFloats(value, &img.YAngle)
	case "focallength":
		readFloats(value, &img.FocalLength)
	case "projection":
		parseProjection(img, value)
	case "offset":
		readFloatsForStage(value, &img.OffsetX, &img.OffsetY)
	case "window":
		readFloatsForStage(value, &img.Window[0], &img.Window[1], &img.Window[2], &img.Window[3])
	case "ydelta":
		readFloats(value, &img.YDelta)
	default:
		parseShaderKey(&img.Shader, lower, value)
	}
}

// parseImageColor reads "color": a non-empty value replaces the colour with
// r, g and b read from 0 (readI32ForStage into fresh variables), each clamped.
func parseImageColor(img *FighterImage, value string) {
	if value == "" {
		return
	}
	var r, g, b int
	readIntsForStage(value, &r, &g, &b)
	img.Color = RGB{clampInt(r, 0, 255), clampInt(g, 0, 255), clampInt(b, 0, 255)}
}

func parseProjection(img *FighterImage, value string) {
	switch Projection(strings.ToLower(strings.TrimSpace(value))) {
	case ProjectionOrthographic:
		img.Projection = ProjectionOrthographic
	case ProjectionPerspective:
		img.Projection = ProjectionPerspective
	case ProjectionPerspective2:
		img.Projection = ProjectionPerspective2
	}
}

// parseShaderKey reads a "shader.*" key, given lower case (readShader,
// src/stage.go:197-209 @ 54d4148a); any other key is ignored.
func parseShaderKey(sh *StageShader, lower, value string) {
	rest, isShader := strings.CutPrefix(lower, "shader.")
	if !isShader {
		return
	}
	if rest == "name" {
		sh.Name = strings.ToLower(value)
		return
	}
	if number, isParam := strings.CutPrefix(rest, "param"); isParam {
		n, ok := canonicalIndex(number, len(sh.Params))
		if ok {
			readFloats(value, &sh.Params[n])
		}
		return
	}
	for i := range sh.Textures {
		prefix := "tex" + strconv.Itoa(i+1) + "."
		field, isTexture := strings.CutPrefix(rest, prefix)
		if !isTexture {
			continue
		}
		switch field {
		case "anim":
			readInts(value, &sh.Textures[i].Anim)
		case "spr":
			readIntsForStage(value, &sh.Textures[i].Sprite.Group, &sh.Textures[i].Sprite.Image)
		}
	}
}

// canonicalIndex reads text as an index from 0 below limit, written the way
// Ikemen GO builds the key (fmt.Sprintf("%d"), so "01" is not "1").
func canonicalIndex(text string, limit int) (int, bool) {
	n, err := strconv.Atoi(text)
	if err != nil || strconv.Itoa(n) != text || n < 0 || n >= limit {
		return 0, false
	}
	return n, true
}

// keyText is a key of a "[Shadow]" or "[Reflection]" section as it is written
// in the file, value included.
type keyText struct{ key, value string }

func listText[T int | float64](format func(T) string, values ...T) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = format(v)
	}
	return strings.Join(parts, ",")
}

func formatStageInt(n int) string { return strconv.Itoa(n) }

// fighterImageKeys lists every key of img in the order Serialize writes them.
func fighterImageKeys(img FighterImage) []keyText {
	projection := string(img.Projection)
	if projection == "" {
		projection = string(ProjectionOrthographic)
	}
	keys := []keyText{
		{"intensity", strconv.Itoa(img.Intensity)},
		{"color", listText(formatStageInt, img.Color.R, img.Color.G, img.Color.B)},
		{"xscale", formatStageFloat(img.XScale)},
		{"yscale", formatStageFloat(img.YScale)},
		{"fade.range", listText(formatStageInt, img.FadeEnd, img.FadeBegin)},
		{"xshear", formatStageFloat(img.XShear)},
		{"angle", formatStageFloat(img.Angle)},
		{"xangle", formatStageFloat(img.XAngle)},
		{"yangle", formatStageFloat(img.YAngle)},
		{"focallength", formatStageFloat(img.FocalLength)},
		{"projection", projection},
		{"offset", listText(formatStageFloat, img.OffsetX, img.OffsetY)},
		{"window", listText(formatStageFloat, img.Window[:]...)},
		{"ydelta", formatStageFloat(img.YDelta)},
		{"shader.name", `"` + img.Shader.Name + `"`},
	}
	for i, param := range img.Shader.Params {
		keys = append(keys, keyText{fmt.Sprintf("shader.param%d", i), formatStageFloat(param)})
	}
	for i, tex := range img.Shader.Textures {
		prefix := fmt.Sprintf("shader.tex%d.", i+1)
		keys = append(keys,
			keyText{prefix + "anim", strconv.Itoa(tex.Anim)},
			keyText{prefix + "spr", listText(formatStageInt, tex.Sprite.Group, tex.Sprite.Image)},
		)
	}
	return keys
}

func reflectionKeys(r Reflection) []keyText {
	return append(fighterImageKeys(r.FighterImage), keyText{"layerno", strconv.Itoa(r.LayerNo)})
}

// imageSection is one of the two sections as Serialize and the in-place patch
// see it: its header, and the keys of the stage and of the defaults.
type imageSection struct {
	header   string
	keys     []keyText
	defaults []keyText
}

// imageSections lists the "[Shadow]" and "[Reflection]" sections of s that
// have something to say. A zero value is a stage built without them, which
// keeps Ikemen GO's defaults.
func imageSections(s Stage) []imageSection {
	var sections []imageSection
	if s.Shadow != (FighterImage{}) {
		sections = append(sections, imageSection{"Shadow", fighterImageKeys(s.Shadow), fighterImageKeys(defaultShadow())})
	}
	if s.Reflection != (Reflection{}) {
		sections = append(sections, imageSection{"Reflection", reflectionKeys(s.Reflection), reflectionKeys(defaultReflection())})
	}
	return sections
}

// differing returns the keys of the section whose value is not the default's.
func (sec imageSection) differing() []keyText {
	var out []keyText
	for i, k := range sec.keys {
		if k.value != sec.defaults[i].value {
			out = append(out, k)
		}
	}
	return out
}
