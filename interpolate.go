package stage

import (
	"slices"
	"strconv"
	"strings"
)

// BGFrame is what is drawn of an action's frame at a tick: its sprite, and its
// offset, scale and angle moved by the action's Interpolate lines.
type BGFrame struct {
	Sprite SpriteRef `json:"sprite"`
	// OffsetX and OffsetY are in the sprite's pixels and in the sense the frame
	// writes them, a fraction while they move.
	OffsetX float64 `json:"offsetX"`
	OffsetY float64 `json:"offsetY"`
	FlipH   bool    `json:"flipH"`
	FlipV   bool    `json:"flipV"`
	// ScaleX and ScaleY are 1 and Angle, in degrees counter-clockwise, 0 for a
	// frame that writes none.
	ScaleX float64 `json:"scaleX"`
	ScaleY float64 `json:"scaleY"`
	Angle  float64 `json:"angle"`
}

// ResolveBGFrame is the frame of ResolveBGAnimFrame as Ikemen GO draws it
// elapsedTicks into anim: the frame's own scale and angle, and what the
// action's Interpolate Offset, Scale and Angle lines add
// (Animation.UpdateInterpolation, src/anim.go:717-783 @ v1.0.0). A malformed
// or empty animation gives the blank sprite.
func ResolveBGFrame(anim BGAnimation, elapsedTicks int) BGFrame {
	index, ticks := frameAt(anim, elapsedTicks)
	if index < 0 {
		return BGFrame{Sprite: blankSpriteRef, ScaleX: 1, ScaleY: 1}
	}
	frame := anim.Frames[index]
	out := BGFrame{
		Sprite: frame.Sprite, OffsetX: float64(frame.OffsetX), OffsetY: float64(frame.OffsetY),
		FlipH: frame.FlipH, FlipV: frame.FlipV,
		ScaleX: numberOr(frame.ScaleX, 1), ScaleY: numberOr(frame.ScaleY, 1), Angle: numberOr(frame.Angle, 0),
	}
	next, progress := anim.interpolation(index, ticks)
	if progress <= 0 {
		return out
	}
	to := anim.Frames[next]
	if slices.Contains(anim.InterpolateOffset, next) {
		out.OffsetX += (to.offsetSeenFrom(frame.FlipH, to.FlipH, to.OffsetX) - out.OffsetX) * progress
		out.OffsetY += (to.offsetSeenFrom(frame.FlipV, to.FlipV, to.OffsetY) - out.OffsetY) * progress
	}
	if slices.Contains(anim.InterpolateScale, next) {
		out.ScaleX += (numberOr(to.ScaleX, 1) - out.ScaleX) * progress
		out.ScaleY += (numberOr(to.ScaleY, 1) - out.ScaleY) * progress
	}
	if slices.Contains(anim.InterpolateAngle, next) {
		out.Angle += (numberOr(to.Angle, 0) - out.Angle) * progress
	}
	return out
}

// offsetSeenFrom is the frame's offset on an axis in the sense of a frame
// flipped as from: Ikemen GO keeps a flipped frame's offset negated and works
// the difference on those (src/anim.go:64-74, 746-747 @ v1.0.0).
func (BGAnimFrame) offsetSeenFrom(from, own bool, offset int) float64 {
	if from != own {
		return -float64(offset)
	}
	return float64(offset)
}

// interpolation is the frame the one at index moves to and how far it is, 0
// when it does not move: the next one, or the loop's start after the last, over
// the time of the frame shown (src/anim.go:724-739 @ v1.0.0).
func (anim BGAnimation) interpolation(index, ticks int) (next int, progress float64) {
	next = index + 1
	if next >= len(anim.Frames) {
		next = anim.LoopStart
	}
	time := anim.Frames[index].Time
	if time <= 0 {
		return next, 0
	}
	return next, float64(ticks) / float64(time)
}

// interpolatedBlend is the blend of the frame shown elapsedTicks into anim,
// moved toward the next one's by an Interpolate Blend line; a frame that is not
// blended does not move (src/anim.go:770-781 @ v1.0.0).
func interpolatedBlend(anim BGAnimation, elapsedTicks int) (BGBlendMode, int, int) {
	index, ticks := frameAt(anim, elapsedTicks)
	if index < 0 {
		return frameBlendOf("")
	}
	mode, src, dst := frameBlendOf(anim.Frames[index].Blend)
	next, progress := anim.interpolation(index, ticks)
	if mode == BGBlendNone || progress <= 0 || !slices.Contains(anim.InterpolateBlend, next) {
		return mode, src, dst
	}
	_, toSrc, toDst := frameBlendOf(anim.Frames[next].Blend)
	return mode, moved(src, toSrc, progress), moved(dst, toDst, progress)
}

// moved is a weight on its way from one frame's to the next one's, its
// fraction dropped as Ikemen GO drops it (src/anim.go:838-839 @ v1.0.0).
func moved(from, to int, progress float64) int {
	return int(float32(from) + float32(to-from)*float32(progress))
}

// numberOr reads a frame's scale or angle, fallback when it is absent or not a
// number.
func numberOr(text string, fallback float64) float64 {
	text = strings.TrimSpace(text)
	if text == "" {
		return fallback
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || !isFinite(value) {
		return fallback
	}
	return value
}

// interpolateLines are the directives of an action and the list each fills.
func (anim *BGAnimation) interpolateLines() []interpolateLine {
	return []interpolateLine{
		{"Interpolate Offset", &anim.InterpolateOffset},
		{"Interpolate Scale", &anim.InterpolateScale},
		{"Interpolate Angle", &anim.InterpolateAngle},
		{"Interpolate Blend", &anim.InterpolateBlend},
	}
}

type interpolateLine struct {
	word   string
	frames *[]int
}

// readInterpolate records an Interpolate line that stands before the next
// frame of anim and reports whether line is one, by its first words
// (src/anim.go:327-334 @ v1.0.0).
func (anim *BGAnimation) readInterpolate(line string) bool {
	lower := strings.ToLower(line)
	for _, directive := range anim.interpolateLines() {
		if strings.HasPrefix(lower, strings.ToLower(directive.word)) {
			*directive.frames = append(*directive.frames, len(anim.Frames))
			return true
		}
	}
	return false
}
