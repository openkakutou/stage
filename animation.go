package stage

// BGAnimFrame is a single displayed frame within a BGAnimation: which
// sprite to show and how long (in ticks) to hold it before advancing,
// mirroring the ".air"-syntax "[Begin Action N]" block a stage .def
// declares an animated BG element's frames in (.def "actionno").
type BGAnimFrame struct {
	Sprite SpriteRef `json:"sprite"`
	Time   int       `json:"time"`
	// OffsetX and OffsetY are the frame's x and y, the third and fourth
	// fields as written, in the sprite's pixels: they move the sprite's axis
	// (anim.go:1083-1094 @ 54d4148a). FlipH and FlipV are the "H" and "V"
	// letters of the sixth field, which mirror the sprite about its axis
	// (anim.go:75-87).
	OffsetX int  `json:"offsetX"`
	OffsetY int  `json:"offsetY"`
	FlipH   bool `json:"flipH"`
	FlipV   bool `json:"flipV"`
	// Blend is the frame's transparency field as written, the seventh of
	// "group,image,x,y,time,flip,blend" (for example "A", "AS128D64", "SS");
	// empty when absent. ResolveBGBlend reads it.
	Blend string `json:"blend"`
	// ScaleX, ScaleY and Angle are the frame's own scale and angle, the eighth
	// to tenth fields as written, empty when absent: a field that is not a
	// number changes nothing (src/anim.go:153-181 @ v1.0.0). ResolveBGFrame
	// reads them.
	ScaleX string `json:"scaleX,omitempty"`
	ScaleY string `json:"scaleY,omitempty"`
	Angle  string `json:"angle,omitempty"`
}

// BGAnimation is one "[Begin Action N]" block: an ordered sequence of
// BGAnimFrames plus the loop point frames return to once they have all
// played through once, mirroring `character`'s `air.Animation` — the two
// share the identical underlying file syntax, per MUGEN's own stage
// documentation.
//
// LoopStart is the index into Frames the animation loops back to once the
// full sequence has played once. Its zero value (0) matches the format's
// own default: an animation with no Loopstart marker loops back to its very
// first frame.
//
// This type is not yet populated by Parse: reading "[Begin Action N]"
// blocks out of stage .def text is tracked as a follow-up backlog item, see
// .vibe/decisions/004.
type BGAnimation struct {
	Frames    []BGAnimFrame `json:"frames"`
	LoopStart int           `json:"loopStart"`
	// InterpolateOffset, InterpolateScale, InterpolateAngle and
	// InterpolateBlend list the frames an "Interpolate Offset|Scale|Angle|Blend"
	// line of the block stands before: the frame ahead of each one moves to its
	// value over its own time (src/anim.go:327-334, 717-783 @ v1.0.0).
	// ResolveBGFrame and ResolveBGBlend apply them. An edit of a parsed file
	// leaves these lines where they are, whatever the lists say.
	InterpolateOffset []int `json:"interpolateOffset,omitempty"`
	InterpolateScale  []int `json:"interpolateScale,omitempty"`
	InterpolateAngle  []int `json:"interpolateAngle,omitempty"`
	InterpolateBlend  []int `json:"interpolateBlend,omitempty"`
}

// blankSpriteRef is the "no sprite" sentinel ResolveAnimationFrame falls
// back to for a malformed or empty frame sequence, mirroring the
// negative-group-or-image convention air.Frame.IsBlank() already
// establishes for the identical concept in character animations.
var blankSpriteRef = SpriteRef{Group: -1, Image: -1}

// IsBlank reports whether ref is the "no sprite shown" sentinel: a Group or
// Image of exactly -1. Ikemen GO nulls out -1 only and reads any other
// negative number as the 16-bit number it wraps to (src/anim.go:815-817
// @ 54d4148a, "Mugen only nulls out -1, other negatives wrap around"); see
// Wrapped.
func (ref SpriteRef) IsBlank() bool {
	return ref.Group == -1 || ref.Image == -1
}

// Wrapped is ref as Ikemen GO looks the sprite up: a negative group or image
// other than -1 becomes the unsigned 16-bit number it wraps to (-2 is 65534).
func (ref SpriteRef) Wrapped() SpriteRef {
	if ref.Group < -1 {
		ref.Group &= 0xFFFF
	}
	if ref.Image < -1 {
		ref.Image &= 0xFFFF
	}
	return ref
}

// ResolveAnimationFrame returns the sprite an animated BG element should
// currently show, elapsedTicks after its animation started, honoring
// anim.LoopStart the same way air.Animation's own LoopStart does: once the
// full Frames sequence has played through once, playback loops back to
// index LoopStart (not necessarily the start) and keeps cycling
// Frames[LoopStart:] indefinitely.
//
// A frame with a zero or negative Time is instantaneous — it is skipped
// when walking elapsed time, but does not otherwise break resolution. A
// last frame of Time -1 is the exception, as in Ikemen GO (anim.go:441-443,
// 931-946): the animation plays its timed frames once, then holds that last
// frame forever, without looping.
//
// ResolveAnimationFrame never panics or returns an out-of-bounds frame: an
// empty Frames sequence, an out-of-range LoopStart, or a sequence whose
// frames carry no positive Time at all (so it can never actually advance or
// loop) all resolve to the blank "no sprite" sentinel instead.
func ResolveAnimationFrame(anim BGAnimation, elapsedTicks int) SpriteRef {
	return resolveFrame(anim, elapsedTicks).Sprite
}

// ResolveBGAnimFrame is ResolveAnimationFrame returning the whole frame as
// written: its offset, flips and blend as well as its sprite. A malformed or
// empty animation gives a frame with the blank sprite. ResolveBGFrame gives
// what is drawn of it.
func ResolveBGAnimFrame(anim BGAnimation, elapsedTicks int) BGAnimFrame {
	return resolveFrame(anim, elapsedTicks)
}

// blankFrame is the frame resolveFrame falls back to.
var blankFrame = BGAnimFrame{Sprite: blankSpriteRef}

// resolveFrame is ResolveAnimationFrame returning the whole frame.
func resolveFrame(anim BGAnimation, elapsedTicks int) BGAnimFrame {
	index, _ := frameAt(anim, elapsedTicks)
	if index < 0 {
		return blankFrame
	}
	return anim.Frames[index]
}

// frameAt is the index of the frame shown elapsedTicks into anim and the ticks
// it has been shown for, or -1 for an animation that shows nothing.
func frameAt(anim BGAnimation, elapsedTicks int) (index, ticks int) {
	if anim.LoopStart < 0 || anim.LoopStart >= len(anim.Frames) {
		return -1, 0
	}
	elapsedTicks = max(elapsedTicks, 0)
	last := len(anim.Frames) - 1
	if anim.Frames[last].Time == -1 {
		// The timed frames play once, then the last one stays.
		played := totalDuration(anim.Frames[:last])
		if elapsedTicks < played {
			return frameAtOffset(anim.Frames[:last], elapsedTicks)
		}
		return last, elapsedTicks - played
	}

	firstPassDuration := totalDuration(anim.Frames)
	if firstPassDuration <= 0 {
		return -1, 0
	}
	if elapsedTicks < firstPassDuration {
		return frameAtOffset(anim.Frames, elapsedTicks)
	}
	loopFrames := anim.Frames[anim.LoopStart:]
	loopDuration := totalDuration(loopFrames)
	if loopDuration <= 0 {
		return -1, 0
	}
	index, ticks = frameAtOffset(loopFrames, (elapsedTicks-firstPassDuration)%loopDuration)
	return anim.LoopStart + index, ticks
}

// totalDuration sums the positive Time of every frame in frames, treating a
// zero or negative Time as contributing nothing (an instantaneous frame).
func totalDuration(frames []BGAnimFrame) int {
	total := 0
	for _, f := range frames {
		if f.Time > 0 {
			total += f.Time
		}
	}
	return total
}

// frameAtOffset walks frames, accumulating each positive-Time frame's
// duration, and returns the frame whose span contains offset and how far into
// it offset is.
// Callers must ensure frames has at least one frame with a positive Time
// and 0 <= offset < totalDuration(frames).
func frameAtOffset(frames []BGAnimFrame, offset int) (index, ticks int) {
	for i, f := range frames {
		if f.Time <= 0 {
			continue
		}
		if offset < f.Time {
			return i, offset
		}
		offset -= f.Time
	}
	// Unreachable given the caller contract above, but returning the last
	// frame rather than panicking keeps this defensive.
	return len(frames) - 1, 0
}
