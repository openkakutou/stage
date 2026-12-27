package stage

import (
	"bytes"
	"math"
	"reflect"
	"testing"
)

func TestParse_Velocity_ReadsTheElementsOwnStartingVelocity(t *testing.T) {
	// readF32ForStage (stage.go:503); a missing second value stays 0.
	el := firstElement(t, "[BG a]\ntype = normal\nvelocity = 0.5, -1.5\n")
	if el.VelocityX != 0.5 || el.VelocityY != -1.5 {
		t.Errorf("Velocity = %v,%v, want 0.5,-1.5", el.VelocityX, el.VelocityY)
	}
	single := firstElement(t, "[BG a]\ntype = normal\nvelocity = 4\n")
	if single.VelocityX != 4 || single.VelocityY != 0 {
		t.Errorf("Velocity = %v,%v, want 4,0", single.VelocityX, single.VelocityY)
	}
}

func TestParse_SinXAndSinY_ReadRadiusLoopTimeAndPhase(t *testing.T) {
	// sin.x and sin.y = radius, looptime, start angle in degrees (stage.go:504-526).
	el := firstElement(t, "[BG a]\ntype = normal\nsin.x = 25, 350, 90\nsin.y = 3.5,120\n")
	if el.SinX == nil || *el.SinX != (BGSine{Radius: 25, LoopTime: 350, Phase: 90}) {
		t.Errorf("SinX = %v, want {25 350 90}", el.SinX)
	}
	if el.SinY == nil || *el.SinY != (BGSine{Radius: 3.5, LoopTime: 120}) {
		t.Errorf("SinY = %v, want {3.5 120 0}", el.SinY)
	}
	none := firstElement(t, "[BG a]\ntype = normal\n")
	if none.SinX != nil || none.SinY != nil {
		t.Errorf("SinX, SinY = %v, %v, want nil when absent", none.SinX, none.SinY)
	}
}

func TestSerialize_VelocityAndSine_SurviveARoundTrip(t *testing.T) {
	src := "[BG a]\ntype = normal\nspriteno = 0,0\nvelocity = 0.5,-1.5\nsin.x = 25,350,90\n"
	first := mustParseString(t, src)
	var out bytes.Buffer
	if err := Serialize(&out, first); err != nil {
		t.Fatal(err)
	}
	back := mustParseString(t, out.String())
	if !reflect.DeepEqual(back.Elements, first.Elements) {
		t.Errorf("round trip changed the element:\n got %+v\nwant %+v", back.Elements, first.Elements)
	}
}

func motionStage(el BGElement) Stage {
	s := Stage{Elements: []BGElement{el}}
	return s
}

func TestResolveBGCtrlState_OwnVelocity_MovesTheElementEveryTick(t *testing.T) {
	s := motionStage(BGElement{Name: "cloud", VelocityX: 0.5, VelocityY: -2})
	state := ResolveBGCtrlState(s, 10)[0]
	// Ticks 0 to 10 at velocity 0.5,-2 (src/stage.go:55-72 @ v1.0.0: pos += vel, then the offset).
	if state.OffsetX != 5.5 || state.OffsetY != -22 {
		t.Errorf("offset = %v,%v, want 5.5,-22", state.OffsetX, state.OffsetY)
	}
}

func TestResolveBGCtrlState_OwnSine_FollowsItsRadiusLoopTimeAndPhase(t *testing.T) {
	// radius 10, loop 100, phase 90 degrees: start = int(90*100/360) = 25 ticks,
	// so tick 0 is sin(2*pi*25/100) = 1 and tick 50 is sin(2*pi*75/100) = -1.
	s := motionStage(BGElement{Name: "lamp", SinX: &BGSine{Radius: 10, LoopTime: 100, Phase: 90}})
	if x := ResolveBGCtrlState(s, 0)[0].OffsetX; math.Abs(x-10) > 1e-9 {
		t.Errorf("OffsetX at tick 0 = %v, want 10", x)
	}
	if x := ResolveBGCtrlState(s, 50)[0].OffsetX; math.Abs(x+10) > 1e-9 {
		t.Errorf("OffsetX at tick 50 = %v, want -10", x)
	}
	if y := ResolveBGCtrlState(s, 50)[0].OffsetY; y != 0 {
		t.Errorf("OffsetY = %v, want 0: only sin.x was written", y)
	}
}

func TestResolveBGCtrlState_OwnSineWithoutALoopTime_DoesNotMove(t *testing.T) {
	s := motionStage(BGElement{Name: "lamp", SinX: &BGSine{Radius: 10}})
	if x := ResolveBGCtrlState(s, 7)[0].OffsetX; x != 0 {
		t.Errorf("OffsetX = %v, want 0 (looptime 0 gives no sine, stage.go:49-55)", x)
	}
}

func TestParse_FrameLine_ReadsOffsetsAndFlipFlags(t *testing.T) {
	// "group,image,x,y,time,flip,blend" (anim.go:45-100 @ 54d4148a).
	s := mustParseString(t, "[Begin Action 1]\n1,0, 5,-3, 4, HV, A\n2,1,0,0,3,h\n3,2,7,8,2\n")
	frames := s.Animations[1].Frames
	want := []BGAnimFrame{
		{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 4, OffsetX: 5, OffsetY: -3, FlipH: true, FlipV: true, Blend: "A"},
		{Sprite: SpriteRef{Group: 2, Image: 1}, Time: 3, FlipH: true},
		{Sprite: SpriteRef{Group: 3, Image: 2}, Time: 2, OffsetX: 7, OffsetY: 8},
	}
	if !reflect.DeepEqual(frames, want) {
		t.Errorf("frames = %+v, want %+v", frames, want)
	}
}

func TestSerialize_FrameOffsetsAndFlips_SurviveARoundTrip(t *testing.T) {
	src := "[BG a]\ntype = anim\nactionno = 1\n[Begin Action 1]\n1,0, 5,-3, 4, HV, A\n2,1,0,0,3,H\n3,2,7,8,2\n"
	first := mustParseString(t, src)
	var out bytes.Buffer
	if err := Serialize(&out, first); err != nil {
		t.Fatal(err)
	}
	back := mustParseString(t, out.String())
	if !reflect.DeepEqual(back.Animations, first.Animations) {
		t.Errorf("round trip changed the action:\n got %+v\nwant %+v", back.Animations, first.Animations)
	}
}

func TestResolveBGAnimFrame_ReturnsTheWholeFrameAtTheTick(t *testing.T) {
	anim := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{Group: 1, Image: 0}, Time: 10, OffsetX: 4},
		{Sprite: SpriteRef{Group: 1, Image: 1}, Time: 10, OffsetY: -2, FlipH: true},
	}}
	got := ResolveBGAnimFrame(anim, 12)
	if got != anim.Frames[1] {
		t.Errorf("frame = %+v, want %+v", got, anim.Frames[1])
	}
}
