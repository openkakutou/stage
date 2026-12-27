package stage

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"
)

const interpolatedStage = "[Info]\nname = \"a\"\n[BGDef]\nspr = a.sff\n[Begin Action 7]\n0,0, 10,0, 10, , AS100D200\nInterpolate Offset\ninterpolate scale ; a comment\nInterpolate Angle\nInterpolate Blend\n0,1, 30,-4, 20, H, AS200D50, 3, 2, 90\n"

func interpolatedAction(t *testing.T) BGAnimation {
	t.Helper()
	return mustParseString(t, interpolatedStage).Animations[7]
}

// The directives note how many frames were read before them
// (src/anim.go:327-334 @ v1.0.0), and a frame's eighth to tenth fields are its
// scale and angle (src/anim.go:153-181).
func TestParse_ReadsTheScaleTheAngleAndTheInterpolateLinesOfAnAction(t *testing.T) {
	anim := interpolatedAction(t)
	for name, list := range map[string][]int{
		"offset": anim.InterpolateOffset, "scale": anim.InterpolateScale, "angle": anim.InterpolateAngle, "blend": anim.InterpolateBlend,
	} {
		if !reflect.DeepEqual(list, []int{1}) {
			t.Errorf("%s: frames %v, want [1]", name, list)
		}
	}
	if f := anim.Frames[1]; f.ScaleX != "3" || f.ScaleY != "2" || f.Angle != "90" {
		t.Errorf("frame 1 = %+v, want scale 3,2 and angle 90", f)
	}
}

// A property moves from the frame's value to the next one's by the share of
// the frame's time that has passed; an offset written with H counts negated
// (src/anim.go:64-74, 717-767 @ v1.0.0): from 10 to -30.
func TestResolveBGFrame_MovesTowardTheNextFrame(t *testing.T) {
	anim := interpolatedAction(t)
	for _, c := range []struct {
		tick int
		want BGFrame
	}{
		{0, BGFrame{Sprite: SpriteRef{0, 0}, OffsetX: 10, ScaleX: 1, ScaleY: 1}},
		{5, BGFrame{Sprite: SpriteRef{0, 0}, OffsetX: -10, OffsetY: -2, ScaleX: 2, ScaleY: 1.5, Angle: 45}},
		// The last frame goes to the loop's start, which no line stands before.
		{20, BGFrame{Sprite: SpriteRef{0, 1}, OffsetX: 30, OffsetY: -4, FlipH: true, ScaleX: 3, ScaleY: 2, Angle: 90}},
	} {
		if got := ResolveBGFrame(anim, c.tick); got != c.want {
			t.Errorf("tick %d: %+v, want %+v", c.tick, got, c.want)
		}
	}
	anim.InterpolateAngle = []int{0}
	if got := ResolveBGFrame(anim, 20).Angle; got != 45 {
		t.Errorf("halfway back to the loop's start the angle is %v, want 45", got)
	}
}

func TestResolveBGFrame_NothingToShow_IsBlankAndOfItsOwnSize(t *testing.T) {
	if got := ResolveBGFrame(BGAnimation{}, 3); !got.Sprite.IsBlank() || got.ScaleX != 1 || got.ScaleY != 1 {
		t.Errorf("got %+v, want the blank sprite at scale 1", got)
	}
	odd := BGAnimation{Frames: []BGAnimFrame{{Time: 5, ScaleX: "big", Angle: "NaN"}}}
	if got := ResolveBGFrame(odd, 0); got.ScaleX != 1 || got.Angle != 0 {
		t.Errorf("a field that is not a number changes nothing, got %+v", got)
	}
}

// The weights move too, their fraction dropped (src/anim.go:770-781, 838-839 @
// v1.0.0), and only between blended frames.
func TestResolveBGBlend_InterpolateBlend_MovesTheWeights(t *testing.T) {
	el := BGElement{Type: BGElementAnim, ActionNumber: 7}
	anim := interpolatedAction(t)
	if got := ResolveBGBlend(el, anim, 3); got.Src != 130 || got.Dst != 155 || got.Mode != BGBlendAdd {
		t.Errorf("tick 3: %+v, want add 130/155", got)
	}
	trans := "sub"
	el.Trans = &trans
	if got := ResolveBGBlend(el, anim, 3); got.Src != 255 || got.Dst != 255 {
		t.Errorf("an element's own trans is not moved, got %+v", got)
	}
	el.Trans = nil
	anim.Frames[0].Blend = ""
	if got := ResolveBGBlend(el, anim, 3); got.Mode != BGBlendNone {
		t.Errorf("an opaque frame stays opaque, got %+v", got)
	}
}

func TestSerialize_WritesTheScaleTheAngleAndTheInterpolateLines(t *testing.T) {
	first := Stage{Elements: []BGElement{{Name: "a", Type: BGElementAnim, ActionNumber: 7}}, Animations: map[int]BGAnimation{7: interpolatedAction(t)}}
	var out bytes.Buffer
	if err := Serialize(&out, first); err != nil {
		t.Fatal(err)
	}
	back := mustParseString(t, out.String())
	if !reflect.DeepEqual(back.Animations, first.Animations) {
		t.Errorf("read back %+v, want %+v from:\n%s", back.Animations, first.Animations, out.String())
	}
}

// An editor that knows nothing of the Interpolate lines sends the animation
// without their lists: they stay in the file, with its comments.
func TestDocument_AnEditWithoutTheInterpolationLists_KeepsTheirLines(t *testing.T) {
	got := editFixture(t, []byte(interpolatedStage), func(s *Stage) {
		frames := append([]BGAnimFrame{{Sprite: SpriteRef{5, 5}, Time: 3}}, s.Animations[7].Frames...)
		frames[2].Time = 21
		s.Animations = map[int]BGAnimation{7: {Frames: frames}}
	})
	want := strings.Replace(interpolatedStage, "0,0, 10,0", "5,5, 0,0, 3\n0,0, 10,0", 1)
	want = strings.Replace(want, "0,1, 30,-4, 20, H, AS200D50, 3, 2, 90", "0,1, 30,-4, 21, H, AS200D50, 3, 2, 90", 1)
	if got != want {
		t.Errorf("saved:\n%s\nwant:\n%s", got, want)
	}
}

// The frame's scale sizes the sprite about its axis and leaves its offset
// alone; the angle turns it about that axis (src/anim.go:933-952, 1002-1006,
// src/render.go:306-345 @ v1.0.0).
func TestPlaceBGElement_AFramesScaleAndAngle(t *testing.T) {
	s := placeStage(placeElement())
	s.Elements[0].TileX, s.Elements[0].TileSpacingX = 3, 10
	var plain, scaled BGPlacement
	sprite := placeSprite
	sprite.OffsetX, sprite.OffsetY = 7, 5
	PlaceBGElement(s, 0, shownState, sprite, BGCamera{Zoom: 1}, placeView, &plain)
	frame := BGFrame{OffsetX: 7, OffsetY: 5, ScaleX: 2, ScaleY: 0.5, Angle: 30}
	PlaceBGElement(s, 0, shownState, placeSprite.InFrame(frame), BGCamera{Zoom: 1}, placeView, &scaled)
	if scaled.PivotX != plain.PivotX || scaled.PivotY != plain.PivotY || plain.PivotX != plain.X+float64(sprite.AxisX) {
		t.Errorf("the axis is at %v,%v scaled and %v,%v plain (left edge %v)", scaled.PivotX, scaled.PivotY, plain.PivotX, plain.PivotY, plain.X)
	}
	wantFloats(t, "Width", scaled.Width, 2*plain.Width)
	wantFloats(t, "BottomWidth", scaled.BottomWidth, 2*plain.BottomWidth)
	wantFloats(t, "Height", scaled.Height, plain.Height/2)
	wantFloats(t, "X", scaled.X, scaled.PivotX-2*float64(sprite.AxisX))
	wantFloats(t, "Y", scaled.Y, scaled.PivotY-float64(sprite.AxisY)/2)
	wantFloats(t, "StepX", scaled.StepX, plain.StepX)
	if scaled.Angle != 30 || plain.Angle != 0 {
		t.Errorf("angles %v and %v, want 30 and 0", scaled.Angle, plain.Angle)
	}
	frame.ScaleX = 0
	PlaceBGElement(s, 0, shownState, placeSprite.InFrame(frame), BGCamera{Zoom: 1}, placeView, &scaled)
	if scaled.Drawn {
		t.Error("a frame scaled to 0 is drawn")
	}
}

// The ground follows the first element of zoffsetlink's id by all that moves
// it (src/stage.go:1855-1858 @ v1.0.0).
func TestStageGroundOffset_IsTheLinkedElementsOwn(t *testing.T) {
	link := 4
	s := Stage{BGdef: BGdef{ZOffsetLink: &link}, Elements: []BGElement{
		{Name: "sky"}, {Name: "deck", ID: 4, SinY: &BGSine{Radius: 6, LoopTime: 8}}, {Name: "again", ID: 4, VelocityY: 1},
	}}
	if got := s.GroundOffset(ResolveBGCtrlState(s, 2)); math.Abs(got-6) > 1e-9 {
		t.Errorf("ground moved by %v, want 6", got)
	}
	link = -1
	if got := s.GroundOffset(ResolveBGCtrlState(s, 2)); got != 0 {
		t.Errorf("without a link the ground moved by %v", got)
	}
	s.BGdef.ZOffsetLink = nil
	if got := s.GroundOffset(nil); got != 0 {
		t.Errorf("without a zoffsetlink the ground moved by %v", got)
	}
}
