package stage

import "strings"

// BGBlendMode is how a layer's sprite is combined with what is behind it.
type BGBlendMode string

const (
	// BGBlendNone draws the sprite opaque (Src 255, Dst 0).
	BGBlendNone BGBlendMode = "none"
	// BGBlendAdd adds the sprite to what is behind it.
	BGBlendAdd BGBlendMode = "add"
	// BGBlendSub subtracts the sprite from what is behind it.
	BGBlendSub BGBlendMode = "sub"
	// BGBlendSubAdd is Ikemen GO's subadd: a subtraction then an addition.
	BGBlendSubAdd BGBlendMode = "subadd"
)

// BGBlend is the transparency a layer is drawn with, as Ikemen GO resolves it
// (src/anim.go:971-1000 @ 54d4148a).
type BGBlend struct {
	Mode BGBlendMode `json:"mode"`
	// Src weighs the sprite and Dst what is behind it, both 0 to 255. When
	// they add up to 256, Dst is lowered by one, as in Ikemen GO.
	Src int `json:"src"`
	Dst int `json:"dst"`
	// Masked is true when the sprite's palette index 0 is transparent. It is
	// meaningful for a layer that draws a sprite, not for a dummy or video one.
	Masked bool `json:"masked"`
}

// layerBlend is what a "trans" word sets in Ikemen GO (src/stage.go:380-421
// @ 54d4148a).
type layerBlend struct {
	mode     BGBlendMode
	src, dst int
	// overrides is false for "none" and "default": Ikemen GO then draws each
	// frame with the frame's own transparency.
	overrides bool
	// readsAlpha is true for the words whose factors the "alpha" key replaces
	// (src/stage.go:425).
	readsAlpha bool
}

// layerBlendOf reads a "trans" word as Ikemen GO does: the exact words, in any
// case. An unknown word is an error in Ikemen GO (src/stage.go:422-423);
// shortcut: it is read as "default" here, so a stage Ikemen GO refuses still
// opens.
func layerBlendOf(word string) layerBlend {
	switch strings.ToLower(word) {
	case "add":
		return layerBlend{BGBlendAdd, 255, 255, true, true}
	case "add1":
		return layerBlend{BGBlendAdd, 255, 128, true, true}
	case "addalpha":
		return layerBlend{BGBlendAdd, 255, 0, true, true}
	case "sub":
		return layerBlend{BGBlendSub, 255, 255, true, true}
	case "subadd":
		return layerBlend{BGBlendSubAdd, 255, 255, true, false}
	}
	return layerBlend{BGBlendNone, 255, 0, false, false}
}

// frameBlendOf reads the transparency field of an action frame as Ikemen GO's
// ReadAnimFrame does (src/anim.go:127-175 @ 54d4148a): text before the first
// A or S is dropped, then "A1", "SAS", "SA", "AS", "SS", "A" and "S" are tried
// in that order. Anything else is no transparency.
func frameBlendOf(field string) (BGBlendMode, int, int) {
	word := strings.TrimSpace(field)
	if first := strings.IndexAny(word, "ASas"); first >= 0 {
		word = word[first:]
	}
	word = strings.ToLower(word)
	switch {
	case word == "a1":
		return BGBlendAdd, 255, 128
	case strings.HasPrefix(word, "sas"):
		src, dst := frameAlphaNumbers(word, 3, 255, 255)
		return BGBlendSubAdd, src, dst
	case strings.HasPrefix(word, "sa"):
		return BGBlendSubAdd, 255, 255
	case strings.HasPrefix(word, "as"):
		src, dst := frameAlphaNumbers(word, 2, 255, 0)
		return BGBlendAdd, src, dst
	case strings.HasPrefix(word, "ss"):
		src, dst := frameAlphaNumbers(word, 2, 255, 255)
		return BGBlendSub, src, dst
	case strings.HasPrefix(word, "a"):
		return BGBlendAdd, 255, 255
	case strings.HasPrefix(word, "s"):
		return BGBlendSub, 255, 255
	}
	return BGBlendNone, 255, 0
}

// frameAlphaNumbers reads the digits of a frame's alpha word from start (the
// source, 0 when there are none) and, after a "d", the destination, which
// keeps defDst when no digit follows (anim.go:104-125 @ 54d4148a). Both stop
// at 255.
func frameAlphaNumbers(word string, start, defSrc, defDst int) (src, dst int) {
	dst = defDst
	src, next := frameDigits(word, start)
	if next < len(word) && word[next] == 'd' {
		next++
		if next < len(word) && word[next] >= '0' && word[next] <= '9' {
			dst, _ = frameDigits(word, next)
		}
	}
	return src, dst
}

// frameDigits reads the decimal digits of word from start, masked by 0x3fff
// and capped at 255 as Ikemen GO does, and returns the index after them.
func frameDigits(word string, start int) (value, next int) {
	next = start
	for next < len(word) && word[next] >= '0' && word[next] <= '9' {
		value = value*10 + int(word[next]-'0')
		next++
	}
	value &= 0x3fff
	if value > 255 {
		value = 255
	}
	return value, next
}

// playsAction reports whether Ikemen GO draws el from an action rather than a
// single sprite: a parallax or anim element with an actionno, or a normal one
// with an actionno and no spriteno (src/stage.go:312-323 @ 54d4148a).
func (el BGElement) playsAction() bool {
	if el.NoAction {
		return false
	}
	switch el.Type {
	case BGElementParallax, BGElementAnim:
		return true
	case BGElementNormal:
		return el.NoSprite
	}
	return false
}

// ResolveBGBlend gives the transparency Ikemen GO draws el with, elapsedTicks
// into anim (the element's action; pass the zero BGAnimation for a layer that
// shows a single sprite).
//
// A "trans" of add, add1, addalpha, sub or subadd decides the blend and masks
// palette index 0; the frame's own transparency is then ignored. With "none",
// "default" or no "trans", the current frame's own transparency is drawn
// (src/anim.go:971-990 @ 54d4148a), on its way to the next frame's where the
// action has an "Interpolate Blend" line.
func ResolveBGBlend(el BGElement, anim BGAnimation, elapsedTicks int) BGBlend {
	blend := BGBlend{Mode: BGBlendNone, Src: 255, Dst: 0, Masked: el.baseMasked()}
	layer := layerBlendOf(el.transWord())
	if el.givenBlend != nil {
		blend = *el.givenBlend
	} else if layer.overrides {
		blend.Mode, blend.Src, blend.Dst = layer.mode, layer.src, layer.dst
		blend.Masked = true
		if layer.readsAlpha && el.Alpha != nil {
			blend.Src = clampAlpha(el.Alpha[0])
			blend.Dst = clampAlpha(el.Alpha[1])
		}
	} else {
		blend.Mode, blend.Src, blend.Dst = interpolatedBlend(anim, elapsedTicks)
	}
	if blend.Src+blend.Dst == 256 {
		blend.Dst = 255 - blend.Src
	}
	return blend
}

// GiveBlend gives el a blend that holds for the rest of the match, as a character's ModifyStageBG does (v1.0.0,
// bytecode.go:15131). The rules of a file's "trans" and "alpha" are not applied: every mode has the factors it is given,
// "none" hides the frame's own blend, and palette index 0 is always transparent.
func (el *BGElement) GiveBlend(mode BGBlendMode, src, dst int) {
	if mode == BGBlendNone {
		dst = 0 // render.go:795
	}
	el.givenBlend = &BGBlend{Mode: mode, Src: clampAlpha(src), Dst: clampAlpha(dst), Masked: true}
}

// baseMasked is whether palette index 0 is transparent before any "trans"
// word: always for an action's frames (src/anim.go:346), for a single sprite
// when "mask" is non-zero and not otherwise (src/stage.go:331-337).
func (el BGElement) baseMasked() bool {
	if el.playsAction() {
		return true
	}
	return el.Mask != nil && *el.Mask != 0
}

func (el BGElement) transWord() string {
	if el.Trans == nil {
		return ""
	}
	return *el.Trans
}

func clampAlpha(value int) int {
	if value < 0 {
		return 0
	}
	if value > 255 {
		return 255
	}
	return value
}
