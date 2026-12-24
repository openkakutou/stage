package stage

import "testing"

func TestResolveAnimationFrame_ReturnsFirstFrameAtZeroElapsedTime(t *testing.T) {
	anim := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 10},
		{Sprite: SpriteRef{Group: 1, Image: 1}, Time: 10},
	}}

	got := ResolveAnimationFrame(anim, 0)

	want := SpriteRef{Group: 1, Image: 0}
	if got != want {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}

func TestResolveAnimationFrame_AdvancesToNextFrameOncePriorFramesElapse(t *testing.T) {
	anim := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 10},
		{Sprite: SpriteRef{Group: 1, Image: 1}, Time: 5},
		{Sprite: SpriteRef{Group: 1, Image: 2}, Time: 20},
	}}

	got := ResolveAnimationFrame(anim, 12)

	want := SpriteRef{Group: 1, Image: 1}
	if got != want {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}

func TestResolveAnimationFrame_LoopsBackToLoopStartAfterLastFrame(t *testing.T) {
	// Total duration of one full pass is 10+5+20=35 ticks. LoopStart=1 means
	// the loop segment replayed forever afterward is frames[1:] (5+20=25
	// ticks long), mirroring air.Animation's own LoopStart semantics.
	anim := BGAnimation{
		Frames: []BGAnimFrame{
			{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 10},
			{Sprite: SpriteRef{Group: 1, Image: 1}, Time: 5},
			{Sprite: SpriteRef{Group: 1, Image: 2}, Time: 20},
		},
		LoopStart: 1,
	}

	// 35 (first pass) + 3 into the loop segment lands back on frame 1.
	got := ResolveAnimationFrame(anim, 35+3)

	want := SpriteRef{Group: 1, Image: 1}
	if got != want {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}

func TestResolveAnimationFrame_LoopsMultipleTimesForLargeElapsedTime(t *testing.T) {
	// LoopStart=0: the whole 15-tick sequence repeats. A large elapsed time
	// (7 full loops + 4 ticks) must still land on the correct frame.
	anim := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{Group: 2, Image: 0}, Time: 10},
		{Sprite: SpriteRef{Group: 2, Image: 1}, Time: 5},
	}}

	got := ResolveAnimationFrame(anim, 15*7+4)

	want := SpriteRef{Group: 2, Image: 0}
	if got != want {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}

func TestResolveAnimationFrame_ReturnsBlankSentinelForEmptyFrameSequence(t *testing.T) {
	got := ResolveAnimationFrame(BGAnimation{}, 0)

	if !got.IsBlank() {
		t.Errorf("expected a blank sentinel for an empty frame sequence, got %+v", got)
	}
}

func TestResolveAnimationFrame_ReturnsBlankSentinelForOutOfRangeLoopStart(t *testing.T) {
	anim := BGAnimation{
		Frames:    []BGAnimFrame{{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 10}},
		LoopStart: 5,
	}

	got := ResolveAnimationFrame(anim, 0)

	if !got.IsBlank() {
		t.Errorf("expected a blank sentinel for an out-of-range LoopStart, got %+v", got)
	}
}

// anim.go:441-443, 931-946: a last frame of time -1 makes the animation
// stop on it; with no earlier timed frame it shows at once.
func TestResolveAnimationFrame_ALastFrameOfMinusOneHoldsForever(t *testing.T) {
	anim := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{Group: 5, Image: 0}, Time: 10},
		{Sprite: SpriteRef{Group: 5, Image: 1}, Time: -1},
	}}
	for _, tc := range []struct{ ticks, image int }{{0, 0}, {9, 0}, {10, 1}, {50, 1}, {10000, 1}} {
		if got := ResolveAnimationFrame(anim, tc.ticks); got != (SpriteRef{Group: 5, Image: tc.image}) {
			t.Errorf("tick %d: %+v, want 5,%d", tc.ticks, got, tc.image)
		}
	}
	static := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 0},
		{Sprite: SpriteRef{Group: 1, Image: 1}, Time: -1},
	}}
	if got := ResolveAnimationFrame(static, 0); got != (SpriteRef{Group: 1, Image: 1}) {
		t.Errorf("static -1 animation: %+v, want 1,1 shown at once", got)
	}
}

func TestResolveAnimationFrame_ReturnsBlankSentinelWhenEveryFrameHasNoDuration(t *testing.T) {
	anim := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 0},
		{Sprite: SpriteRef{Group: 1, Image: 1}, Time: 0},
	}}

	got := ResolveAnimationFrame(anim, 0)

	if !got.IsBlank() {
		t.Errorf("expected a blank sentinel when no frame has positive duration, got %+v", got)
	}
}

func TestResolveAnimationFrame_SkipsZeroDurationFramesInTheMiddleOfTheSequence(t *testing.T) {
	// A zero-Time frame is instantaneous — it is never the frame landed on
	// by elapsed-time resolution, but it must not break the walk over the
	// frames after it.
	anim := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 10},
		{Sprite: SpriteRef{Group: 1, Image: 1}, Time: 0},
		{Sprite: SpriteRef{Group: 1, Image: 2}, Time: 10},
	}}

	got := ResolveAnimationFrame(anim, 15)

	want := SpriteRef{Group: 1, Image: 2}
	if got != want {
		t.Errorf("expected %+v, got %+v", want, got)
	}
}

func TestSpriteRef_IsBlank_IsExactlyMinusOne(t *testing.T) {
	cases := []struct {
		name string
		ref  SpriteRef
		want bool
	}{
		{"positive group and image", SpriteRef{Group: 1, Image: 2}, false},
		{"zero group and image", SpriteRef{Group: 0, Image: 0}, false},
		{"negative group", SpriteRef{Group: -1, Image: 0}, true},
		{"negative image", SpriteRef{Group: 0, Image: -1}, true},
		// Ikemen GO nulls out exactly -1 (anim.go:815, "Mugen only nulls out
		// -1, other negatives wrap around"): -2 is the sprite 65534.
		{"group -2 is not blank", SpriteRef{Group: -2, Image: 0}, false},
		{"image -5 is not blank", SpriteRef{Group: 0, Image: -5}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.ref.IsBlank(); got != c.want {
				t.Errorf("IsBlank() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestSpriteRef_Wrapped_ReadsOtherNegativesAsTheSixteenBitNumber(t *testing.T) {
	got := SpriteRef{Group: -2, Image: -3}.Wrapped()
	if want := (SpriteRef{Group: 65534, Image: 65533}); got != want {
		t.Errorf("Wrapped() = %+v, want %+v", got, want)
	}
	if got := (SpriteRef{Group: 5, Image: 6}).Wrapped(); got != (SpriteRef{Group: 5, Image: 6}) {
		t.Errorf("a positive reference changed: %+v", got)
	}
}
