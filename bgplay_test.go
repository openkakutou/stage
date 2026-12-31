package stage

import (
	"reflect"
	"strings"
	"testing"
)

const playedStage = `[BGdef]
spr = a.sff
[BG moving]
type = normal
id = 5
spriteno = 0,0
start = 10,20
delta = .5,.5
velocity = 2,0
[BG follower]
type = normal
id = 6
spriteno = 0,0
positionlink = 1
start = 1,1
[BG pillar]
type = anim
id = 5
actionno = 0
[Begin Action 0]
0,0, 0,0, 4
[Begin Action 1]
0,1, 0,0, 4
[BGCtrlDef a]
ctrlID = 5
[BGCtrl show]
type = visible
time = 0,-1
value = 0
sctrlid = 301
[BGCtrl wave]
type = sinx
time = 1000
value = 4,8,0
sctrlid = 302
`

func newPlay(t *testing.T) *BGPlay {
	t.Helper()
	s, err := Parse(strings.NewReader(playedStage))
	if err != nil {
		t.Fatal(err)
	}
	return NewBGPlay(s)
}

func TestBGPlay_AStageNobodyChanges_ShowsWhatTheSimulationSays(t *testing.T) {
	s, err := Parse(strings.NewReader(playedStage))
	if err != nil {
		t.Fatal(err)
	}
	play := NewBGPlay(s)
	for tick := range 30 {
		play.Step()
		if got, want := play.States(), ResolveBGCtrlState(s, tick); !reflect.DeepEqual(got, want) {
			t.Fatalf("tick %d: %+v, want %+v", tick, got, want)
		}
	}
}

func TestBGPlay_StartRound_PutsBackThePlacesAndKeepsTheChanges(t *testing.T) {
	play := newPlay(t)
	for range 3 {
		play.Step()
	}
	play.SetAction(2, 1)
	play.Change(0, func(e *BGElement) { e.DeltaX = 0.25 })
	play.SetVel(0, 0, 9)
	play.StartRound()
	if pos, vel := play.Pos(0), play.Vel(0); pos != [2]float64{} || vel != [2]float64{2, 0} {
		t.Errorf("pos %v vel %v, want the start and the velocity of the stage", pos, vel)
	}
	if action, delta := play.Action(2), play.Elements()[0].DeltaX; action != 1 || delta != 0.25 {
		t.Errorf("action %d delta %v, want 1 and 0.25 kept", action, delta)
	}
}

func TestBGPlay_SetPos_ShowsFromTheNextTick(t *testing.T) {
	play := newPlay(t)
	play.Step()
	play.SetPos(0, 0, 100)
	if x := play.States()[0].OffsetX; x != 2 {
		t.Errorf("offset %v in the tick of the change, want 2", x)
	}
	play.Step()
	if x := play.States()[0].OffsetX; x != 102 {
		t.Errorf("offset %v a tick later, want 102", x)
	}
}

func TestBGPlay_SetAction_OnlyAnAnimElementAndAKnownAction(t *testing.T) {
	play := newPlay(t)
	play.SetAction(0, 1)
	play.SetAction(2, 7)
	if play.States()[0].AnimAction != -1 || play.Action(2) != 0 {
		t.Errorf("actions %d and %d, want none given", play.States()[0].AnimAction, play.Action(2))
	}
	if elapsed := play.States()[2].AnimElapsed; elapsed != 0 {
		t.Errorf("an unknown action leaves %d ticks shown, want the tick it takes the animation on", elapsed)
	}
	play.Step()
	if elapsed := play.States()[2].AnimElapsed; elapsed != 1 {
		t.Errorf("%d ticks shown after the next tick, want 1", elapsed)
	}
	if action := play.Action(0); action != -1 {
		t.Errorf("an element of a sprite plays action %d, want -1", action)
	}
	play.SetAction(2, 1)
	play.Step()
	if state := play.States()[2]; state.AnimAction != 1 || state.AnimElapsed != 1 {
		t.Errorf("%+v, want action 1, a tick after the one it was given in", state)
	}
}

func TestBGPlay_Change_LeavesTheElementThatFollows(t *testing.T) {
	play := newPlay(t)
	play.Change(0, func(e *BGElement) { e.StartX = 500 })
	if x := play.Elements()[1].StartX; x != 11 {
		t.Errorf("follower starts at %v, want 11", x)
	}
}

func TestBGPlay_Select(t *testing.T) {
	play := newPlay(t)
	for _, c := range []struct {
		id, index int
		want      []int
	}{{5, -1, []int{0, 2}}, {5, 1, []int{2}}, {-1, -1, []int{0, 1, 2}}, {5, 2, nil}, {9, -1, nil}, {5, 3, nil}} {
		got := play.Select(c.id, c.index)
		if len(got) != len(c.want) || (len(got) > 0 && !reflect.DeepEqual(got, c.want)) {
			t.Errorf("Select(%d, %d) = %v, want %v", c.id, c.index, got, c.want)
		}
	}
}

func TestBGPlay_ChangeCtrls_OnlyThoseOfTheID(t *testing.T) {
	play := newPlay(t)
	zero, last, one, amplitude := 0, 100, 1, 6.0
	play.ChangeCtrls(301, BGCtrlChange{End: &last, Value: [3]*int{&zero}})
	play.Step()
	if play.States()[0].Visible {
		t.Error("the element is still visible")
	}
	play.ChangeCtrls(301, BGCtrlChange{Value: [3]*int{&one}})
	play.ChangeCtrls(302, BGCtrlChange{Start: &zero, End: &one, X: &amplitude})
	for range 3 {
		play.Step()
	}
	if !play.States()[0].Visible {
		t.Error("the element is hidden by a controller that now shows it")
	}
	play.StartRound()
	play.Step()
	if radius := play.sim.elements[0].radius[axisX]; radius != 6 {
		t.Errorf("radius %v in the next round, want the 6 it was changed to", radius)
	}
}
