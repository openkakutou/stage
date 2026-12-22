package stage

import (
	"bytes"
	"strings"
	"testing"
)

func TestParse_BeginActionBlock_PopulatesAnimationsMap(t *testing.T) {
	src := `[Begin Action 200]
0,0, 0,0, 5
0,1, 5,-2, 4
0,2, 0,0, 3
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	anim, ok := s.Animations[200]
	if !ok {
		t.Fatalf("expected Animations[200] to be present, got %v", s.Animations)
	}
	want := []BGAnimFrame{
		{Sprite: SpriteRef{Group: 0, Image: 0}, Time: 5},
		{Sprite: SpriteRef{Group: 0, Image: 1}, Time: 4, OffsetX: 5, OffsetY: -2},
		{Sprite: SpriteRef{Group: 0, Image: 2}, Time: 3},
	}
	if len(anim.Frames) != len(want) {
		t.Fatalf("expected %d frames, got %d: %+v", len(want), len(anim.Frames), anim.Frames)
	}
	for i, f := range anim.Frames {
		if f != want[i] {
			t.Errorf("frame %d = %+v, want %+v", i, f, want[i])
		}
	}
}

func TestParse_LoopstartMarker_SetsLoopStartToFrameIndex(t *testing.T) {
	src := `[Begin Action 5]
0,0, 0,0, 1
Loopstart
0,1, 0,0, 2
0,2, 0,0, 3
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	anim := s.Animations[5]
	if anim.LoopStart != 1 {
		t.Errorf("expected LoopStart 1, got %d", anim.LoopStart)
	}
	if len(anim.Frames) != 3 {
		t.Fatalf("expected 3 frames, got %d", len(anim.Frames))
	}
}

func TestParse_LoopstartCaseInsensitive_IsRecognized(t *testing.T) {
	src := `[Begin Action 5]
0,0, 0,0, 1
LOOPSTART
0,1, 0,0, 2
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Animations[5].LoopStart != 1 {
		t.Errorf("expected LoopStart 1, got %d", s.Animations[5].LoopStart)
	}
}

func TestParse_MultipleBeginActionBlocks_InterleavedWithBGElements_AreAllParsed(t *testing.T) {
	// Real MUGEN/Ikemen files can group [Begin Action N] blocks anywhere in
	// the file, not necessarily right after the [BG name] element that
	// references them.
	src := `[BG torch]
type = anim
actionno = 10
layerno = 1

[Begin Action 20]
1,0, 0,0, 6

[BG candle]
type = anim
actionno = 20
layerno = 1

[Begin Action 10]
2,0, 0,0, 8
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(s.Elements) != 2 {
		t.Fatalf("expected 2 BG elements, got %d", len(s.Elements))
	}
	torch, candle := s.Elements[0], s.Elements[1]
	if torch.Name != "torch" || torch.ActionNumber != 10 {
		t.Errorf("torch = %+v, want name torch actionNumber 10", torch)
	}
	if candle.Name != "candle" || candle.ActionNumber != 20 {
		t.Errorf("candle = %+v, want name candle actionNumber 20", candle)
	}

	anim10, ok := s.Animations[torch.ActionNumber]
	if !ok || len(anim10.Frames) != 1 || anim10.Frames[0].Sprite != (SpriteRef{Group: 2, Image: 0}) {
		t.Errorf("Animations[10] = %+v, ok=%v, want a single {2,0} frame", anim10, ok)
	}
	anim20, ok := s.Animations[candle.ActionNumber]
	if !ok || len(anim20.Frames) != 1 || anim20.Frames[0].Sprite != (SpriteRef{Group: 1, Image: 0}) {
		t.Errorf("Animations[20] = %+v, ok=%v, want a single {1,0} frame", anim20, ok)
	}

	// End-to-end: resolving torch's currently-visible sprite via the
	// already-shipped ResolveAnimationFrame against the newly-parsed data.
	sprite := ResolveAnimationFrame(anim10, 0)
	if sprite != (SpriteRef{Group: 2, Image: 0}) {
		t.Errorf("ResolveAnimationFrame at tick 0 = %+v, want {2,0}", sprite)
	}
}

func TestParse_NoBeginActionBlocks_LeavesAnimationsNil(t *testing.T) {
	src := "[Info]\nname = \"Training Room\"\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Animations != nil {
		t.Errorf("expected Animations to stay nil, got %v", s.Animations)
	}
}

func TestParse_UnrelatedBracketLineInsideAnimationParsing_IsSkippedNotErrored(t *testing.T) {
	src := `[Begin Action 1]
0,0, 0,0, 1

[SomeUnrelatedSection]
whatever = 1

[Begin Action 2]
0,1, 0,0, 2
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.Animations) != 2 {
		t.Fatalf("expected 2 animations, got %d: %v", len(s.Animations), s.Animations)
	}
}

func TestParse_MalformedActionHeader_ReturnsLineNumberedError(t *testing.T) {
	src := "[Begin Action]\n0,0, 0,0, 1\n"
	_, err := Parse(strings.NewReader(src))
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "line 1") {
		t.Errorf("expected error to mention line 1, got: %v", err)
	}
}

func TestParse_MalformedFrameLine_TooFewFields_ReturnsLineNumberedError(t *testing.T) {
	src := "[Begin Action 1]\n0,0,0\n"
	_, err := Parse(strings.NewReader(src))
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("expected error to mention line 2, got: %v", err)
	}
}

// A line starting with a letter is not a frame for Ikemen GO (anim.go:47-49):
// it is skipped, not an error.
func TestParse_LineStartingWithALetter_IsSkippedNotAFrame(t *testing.T) {
	src := "[Begin Action 1]\nabc,0, 0,0, 5\n1,0, 0,0, 5\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := len(s.Animations[1].Frames); got != 1 {
		t.Errorf("frames = %d, want 1", got)
	}
}

// TestParse_FrameLineBlankTime_DefaultsToZero covers a real-file shape found
// by backlog item 007's corpus scan ("XX'GARAGE'XX"'s Action 1): a frame
// line with a blank (whitespace-only) time field instead of a number — a
// real-world authoring slip, not corrupt data. Defaults to 0, the same
// "absent numeric value reads as its zero value" convention already applied
// elsewhere in this parser.
func TestParse_FrameLineBlankTime_DefaultsToZero(t *testing.T) {
	src := "[Begin Action 1]\n3,0,0,2, ,as156d256\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	anim, ok := s.Animations[1]
	if !ok || len(anim.Frames) != 1 {
		t.Fatalf("expected 1 frame in action 1, got %+v", s.Animations[1])
	}
	frame := anim.Frames[0]
	if frame.Sprite != (SpriteRef{Group: 3, Image: 0}) {
		t.Errorf("expected Sprite {3,0}, got %+v", frame.Sprite)
	}
	if frame.Time != 0 {
		t.Errorf("expected Time 0 for a blank time field, got %d", frame.Time)
	}
}

func TestSerialize_WritesBeginActionBlocksForReferencedElements_ReparsingToEquivalentResult(t *testing.T) {
	s := Stage{
		Elements: []BGElement{
			{Name: "torch", Type: BGElementAnim, ActionNumber: 10, LayerNo: 1},
		},
		Animations: map[int]BGAnimation{
			10: {
				Frames: []BGAnimFrame{
					{Sprite: SpriteRef{Group: 2, Image: 0}, Time: 8},
					{Sprite: SpriteRef{Group: 2, Image: 1}, Time: 4},
				},
				LoopStart: 1,
			},
		},
	}

	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reparsed, err := Parse(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatalf("re-parsing serialized output failed: %v\noutput:\n%s", err, buf.String())
	}

	got, ok := reparsed.Animations[10]
	if !ok {
		t.Fatalf("expected Animations[10] in re-parsed result, got %v", reparsed.Animations)
	}
	if len(got.Frames) != 2 || got.Frames[0].Sprite != (SpriteRef{Group: 2, Image: 0}) || got.Frames[0].Time != 8 {
		t.Errorf("re-parsed frame 0 = %+v, want {2,0} time 8", got.Frames)
	}
	if got.LoopStart != 1 {
		t.Errorf("re-parsed LoopStart = %d, want 1", got.LoopStart)
	}
}

func TestSerialize_SkipsAnActionNumber_NotResolvableInAnimationsMap(t *testing.T) {
	s := Stage{
		Elements: []BGElement{
			{Name: "torch", Type: BGElementAnim, ActionNumber: 999, LayerNo: 1},
		},
		// No entry for 999 in Animations at all.
	}

	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(buf.String(), "Begin Action") {
		t.Errorf("expected no [Begin Action] block for an unresolvable reference, got:\n%s", buf.String())
	}
}

func TestSerialize_WritesEachReferencedActionNumberOnlyOnce(t *testing.T) {
	s := Stage{
		Elements: []BGElement{
			{Name: "torch", Type: BGElementAnim, ActionNumber: 10, LayerNo: 1},
			{Name: "torch2", Type: BGElementAnim, ActionNumber: 10, LayerNo: 1},
		},
		Animations: map[int]BGAnimation{
			10: {Frames: []BGAnimFrame{{Sprite: SpriteRef{Group: 0, Image: 0}, Time: 1}}},
		},
	}

	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	count := strings.Count(buf.String(), "[Begin Action 10]")
	if count != 1 {
		t.Errorf("expected exactly 1 [Begin Action 10] block, got %d:\n%s", count, buf.String())
	}
}

// anim.go:383, 440-442: a Loopstart after the last frame falls back to the
// loop start in effect when that frame was read.
func TestParse_LoopstartAfterTheLastFrame_FallsBackToTheEarlierLoopStart(t *testing.T) {
	src := "[Begin Action 10]\n10,0,0,0,5\nLoopstart\n10,1,0,0,5\n10,2,0,0,5\nLoopstart\n[Begin Action 11]\n11,0,0,0,5\n11,1,0,0,5\nLoopstart\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Animations[10].LoopStart; got != 1 {
		t.Errorf("action 10 LoopStart = %d, want 1", got)
	}
	if got := s.Animations[11].LoopStart; got != 0 {
		t.Errorf("action 11 LoopStart = %d, want 0", got)
	}
	if got := ResolveAnimationFrame(s.Animations[11], 0); got != (SpriteRef{Group: 11, Image: 0}) {
		t.Errorf("action 11 at tick 0: %+v, want 11,0 (not blank)", got)
	}
}

// anim.go:47-49, 395: lines that do not start with a digit or '-' are
// skipped (Clsn, Interpolate), and loopstart matches as a prefix.
func TestParse_ActionLinesIkemenGOSkips_AreSkipped(t *testing.T) {
	src := "[Begin Action 20]\nClsn2Default: 1\n Clsn2[0] = -10,0,10,-80\n20,0,0,0,4\nLoopstart:\nInterpolate Offset\n20,1,0,0,4\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	a := s.Animations[20]
	if len(a.Frames) != 2 || a.LoopStart != 1 {
		t.Errorf("action 20 = %+v, want 2 frames looping from 1", a)
	}
}
