package stage

import (
	"strings"
	"testing"
)

const linkedStage = `[StageInfo]
zoffset = 100
zoffsetlink = 9
yscale = 0.5
[BG ground]
type = normal
start = 10, 200
delta = 0.5, 0.6
velocity = 1, 2
[BG top]
type = normal
positionlink = 1
start = 3, -20.5
delta = 4, 4
[BG end]
type = dummy
positionlink = 1
id = 9
start = 1, 20
velocity = 7
`

func TestPlaceBGElements_PositionLink_CountsFromTheElementItFollows(t *testing.T) {
	s := mustParseString(t, linkedStage)
	if top := s.Elements[1]; !top.PositionLink || top.StartX != 3 || top.StartY != -20.5 || top.DeltaX != 4 {
		t.Fatalf("top = %+v; want its own start and delta as written", top)
	}
	linked := *placeStage(placeElement(), placeElement(), placeElement())
	linked.Elements[0].StartX, linked.Elements[0].StartY, linked.Elements[0].DeltaX = 10, 40, 0.5
	for i := 1; i < 3; i++ {
		linked.Elements[i].PositionLink = true
		linked.Elements[i].StartX, linked.Elements[i].StartY, linked.Elements[i].DeltaX = 3, -20.5, 4
	}
	states := []BGLayerState{shownState, shownState, shownState}
	sprites := []BGSprite{placeSprite, placeSprite, placeSprite}
	placed := PlaceBGElements(&linked, states, sprites, BGCamera{X: 40, Zoom: 1}, placeView, nil)
	// x = 160 + (10 + 3) - 40*0.5 - axis 50; y = 40 - 20.5 - axis 30.
	for i := 1; i < 3; i++ {
		wantFloats(t, "X", placed[i].X, 103)
		wantFloats(t, "Y", placed[i].Y, -10.5)
	}
	var one BGPlacement
	PlaceBGElement(&linked, 2, shownState, placeSprite, BGCamera{X: 40, Zoom: 1}, placeView, &one)
	if one != placed[2] {
		t.Errorf("PlaceBGElement = %+v, PlaceBGElements %+v", one, placed[2])
	}
}

func TestResolveBGCtrlState_PositionLink_TakesTheVelocityUnlessItsOwnIsWritten(t *testing.T) {
	states := ResolveBGCtrlState(mustParseString(t, linkedStage), 10)
	if states[1].OffsetX != 10 || states[1].OffsetY != 20 {
		t.Errorf("top moved by %v,%v; want 10,20", states[1].OffsetX, states[1].OffsetY)
	}
	if states[2].OffsetX != 70 {
		t.Errorf("end moved by %v; want 70", states[2].OffsetX)
	}
}

func TestResolveBGCtrlState_PositionLink_TakesTheSineHalvedWhenHires(t *testing.T) {
	src := "[BG a]\ntype = normal\nsin.y = 8, 40, 90\n[BG b]\ntype = normal\npositionlink = 1\n"
	if got := ResolveBGCtrlState(mustParseString(t, src), 0)[1].OffsetY; !near(got, 8) {
		t.Errorf("offset %v; want 8", got)
	}
	hires := mustParseString(t, "[StageInfo]\nhires = 1\n"+src)
	if got := ResolveBGCtrlState(hires, 0)[1].OffsetY; !near(got, 4) {
		t.Errorf("hires offset %v; want 4", got)
	}
}

func TestParse_ZOffsetLinkOnALinkedElement_CountsItsWholeStart(t *testing.T) {
	// 100 + (200 + 20) * 0.5.
	if got := mustParseString(t, linkedStage).BGdef.ResolvedZOffset; got != 210 {
		t.Errorf("ResolvedZOffset = %d; want 210", got)
	}
}

func TestParse_PositionLinkOnTheFirstElement_FollowsNothingAndScrollsByOne(t *testing.T) {
	s := mustParseString(t, "[BG a]\ntype = normal\npositionlink = 1\nstart = 5, 6\ndelta = 3, 3\n")
	el := linkedElement(s.Elements, 0)
	if el.StartX != 5 || el.StartY != 6 || el.DeltaX != 1 || el.DeltaY != 1 {
		t.Errorf("first linked element = %+v; want start 5,6 and delta 1,1", el)
	}
}

func TestPlaceBGElements_NoPositionLink_AllocatesNothingOnASecondCall(t *testing.T) {
	s := placeStage(placeElement(), placeElement())
	s.Elements[1].PositionLink = true
	states := []BGLayerState{shownState, shownState}
	sprites := []BGSprite{placeSprite, placeSprite}
	out := PlaceBGElements(s, states, sprites, stillCamera, placeView, nil)
	allocs := testing.AllocsPerRun(100, func() { out = PlaceBGElements(s, states, sprites, stillCamera, placeView, out) })
	if allocs > 1 {
		t.Errorf("%v allocations a call; want one at most, for the linked element", allocs)
	}
}

func TestPlaceBGElement_MaskWindow_CountsFromTheMiddleAndLeavesTheFarCornerOut(t *testing.T) {
	el := placeElement()
	el.StartY = 40
	el.Window = &[4]int{0, 0, 9, 9}
	el.MaskWindow = &[4]int{-30, 10, 30, 40}
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	wantFloats(t, "ClipX", p.ClipX, 130)
	wantFloats(t, "ClipY", p.ClipY, 10)
	wantFloats(t, "ClipW", p.ClipW, 60)
	wantFloats(t, "ClipH", p.ClipH, 30)
}

func TestParse_MaskWindowWithThreeValues_IsNotRead(t *testing.T) {
	s := mustParseString(t, "[BG a]\ntype = normal\nmaskwindow = 1,2,3\n")
	if s.Elements[0].MaskWindow != nil {
		t.Errorf("MaskWindow = %v; want nil", *s.Elements[0].MaskWindow)
	}
}

func TestParse_FractionalStart_IsKept(t *testing.T) {
	s := mustParseString(t, "[BG a]\ntype = normal\nstart = 10.5, -3.25\n")
	el := s.Elements[0]
	if el.StartX != 10.5 || el.StartY != -3.25 {
		t.Fatalf("start %v,%v; want 10.5,-3.25", el.StartX, el.StartY)
	}
	var out strings.Builder
	err := Serialize(&out, s)
	if err != nil || !strings.Contains(out.String(), "start = 10.5,-3.25\n") {
		t.Errorf("Serialize = %v, %s", err, out.String())
	}
}
