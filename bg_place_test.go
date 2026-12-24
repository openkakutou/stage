package stage

import (
	"encoding/json"
	"math"
	"testing"
)

// Every expected number below is worked out by hand from Ikemen GO's lines
// (src/stage.go:570-760 and 2137-2220, src/anim.go:1056-1200,
// src/render.go:560-800 @ 54d4148a), not by running the code under test. The
// stage is the 320x240 one unless a test says otherwise: localscl 1, the
// ground (zoffset) at row 200, a 320x240 view.

func placeStage(elements ...BGElement) *Stage {
	s := &Stage{}
	s.BGdef.LocalCoordWidth = 320
	s.BGdef.LocalCoordHeight = 240
	s.BGdef.ResolvedZOffset = 200
	s.BGdef.XScale = 1
	s.BGdef.YScale = 1
	s.Elements = elements
	return s
}

func placeElement() BGElement {
	return BGElement{
		Type: BGElementNormal, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1,
		XScaleTop: 1, XScaleBottom: 1,
	}
}

var (
	placeView   = BGView{Width: 320, Height: 240}
	placeSprite = BGSprite{Width: 100, Height: 50, AxisX: 50, AxisY: 30}
	stillCamera = BGCamera{X: 0, Y: 0, Zoom: 1}
	shownState  = BGLayerState{Visible: true, Enabled: true, AnimAction: -1}
)

func placeOne(t *testing.T, s *Stage, sprite BGSprite, cam BGCamera, state BGLayerState) BGPlacement {
	t.Helper()
	var out BGPlacement
	PlaceBGElement(s, 0, state, sprite, cam, placeView, &out)
	return out
}

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func wantFloats(t *testing.T, name string, got, want float64) {
	t.Helper()
	if !near(got, want) {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestPlaceBGElement_StillCamera_PutsTheAxisOnTheStartPointFromTheViewCentre(t *testing.T) {
	el := placeElement()
	el.StartX, el.StartY = 10, 20
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	// x = 160 + 10 - 1*50; y = 20 - 1*30 (stage.go:645, anim.go:1095).
	if !p.Drawn {
		t.Fatal("Drawn = false, want true")
	}
	wantFloats(t, "X", p.X, 120)
	wantFloats(t, "Y", p.Y, -10)
	wantFloats(t, "Width", p.Width, 100)
	wantFloats(t, "Height", p.Height, 50)
	wantFloats(t, "BottomX", p.BottomX, 120)
	wantFloats(t, "BottomWidth", p.BottomWidth, 100)
	if p.CountX != 1 || p.CountY != 1 || p.FirstX != 0 || p.FirstY != 0 {
		t.Errorf("tiles = first %d,%d count %d,%d, want one copy", p.FirstX, p.FirstY, p.CountX, p.CountY)
	}
}

func TestPlaceBGElement_CameraMoved_ScrollsAgainstItByDelta(t *testing.T) {
	el := placeElement()
	el.StartX, el.StartY = 10, 20
	el.DeltaX = 0.5
	// x = 10 - 40*0.5 = -10 (stage.go:645); y = 20 - (-30/1)*1 = 50 (stage.go:646-650).
	p := placeOne(t, placeStage(el), placeSprite, BGCamera{X: 40, Y: -30, Zoom: 1}, shownState)
	wantFloats(t, "X", p.X, 160-10-50)
	wantFloats(t, "Y", p.Y, 50-30)
}

func TestPlaceBGElement_ControllerOffset_IsAddedToTheStartPoint(t *testing.T) {
	el := placeElement()
	state := shownState
	state.OffsetX, state.OffsetY = 7, -3
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, state)
	wantFloats(t, "X", p.X, 160+7-50)
	wantFloats(t, "Y", p.Y, -3-30)
}

func TestPlaceBGElement_ZoomedOut_KeepsTheGroundRowAndScalesEachLayerByItsZoomDelta(t *testing.T) {
	el := placeElement()
	el.StartX, el.StartY = 10, 20
	// Default zoomdelta is 1,1 (stage.go:177, 376-377): zoomX = zoomY = 0.8.
	// y = 20 + (200/0.8 - 200) = 70, drawn at 0.8: row 56, less 0.8*30.
	p := placeOne(t, placeStage(el), placeSprite, BGCamera{Zoom: 0.8}, shownState)
	wantFloats(t, "X", p.X, 160+0.8*10-0.8*50)
	wantFloats(t, "Y", p.Y, 56-0.8*30)
	wantFloats(t, "Width", p.Width, 80)
	wantFloats(t, "Height", p.Height, 40)

	// A written zoomdelta of 0,0 does not follow the zoom at all.
	el.ZoomDelta = &[2]float64{0, 0}
	p = placeOne(t, placeStage(el), placeSprite, BGCamera{Zoom: 0.8}, shownState)
	wantFloats(t, "X with zoomdelta 0", p.X, 160+10-50)
	wantFloats(t, "Y with zoomdelta 0", p.Y, 20-30)
	wantFloats(t, "Width with zoomdelta 0", p.Width, 100)
}

func TestPlaceBGElement_ZoomAnchoredAtTheBottom_KeepsTheScreenBottomFixed(t *testing.T) {
	el := placeElement()
	el.StartY = 20
	st := placeStage(el)
	anchor := true
	st.BGdef.ZoomAnchorBottom = &anchor
	// correction = 200 - (240 - (240-200)*0.8) = -8; y = 20 + 50 + 10 = 80,
	// drawn at 0.8: row 64 (stage.go:726-728, camera.go:282).
	p := placeOne(t, st, BGSprite{Width: 10, Height: 10}, BGCamera{Zoom: 0.8}, shownState)
	wantFloats(t, "Y", p.Y, 64)
}

func TestPlaceBGElement_StageShorterThanTheView_SitsAtTheBottom(t *testing.T) {
	el := placeElement()
	el.StartY = 100
	st := placeStage(el)
	st.BGdef.LocalCoordHeight = 200
	st.BGdef.ResolvedZOffset = 160
	// aspectcorrection = min(0, (200-240) + min(20, 0)) = -40 (camera.go:149),
	// y = 100 - (-40) = 140 (stage.go:731).
	p := placeOne(t, st, BGSprite{Width: 10, Height: 10}, stillCamera, shownState)
	wantFloats(t, "Y", p.Y, 140)
}

func TestPlaceBGElement_StageScale_ShrinksTheArtAndTheCameraTravel(t *testing.T) {
	el := placeElement()
	st := placeStage(el)
	st.BGdef.XScale, st.BGdef.YScale = 0.35, 0.35
	// x = 0 - 35/0.35*1 = -100 stage units, drawn at 0.35: -35 (stage.go:645, 755).
	p := placeOne(t, st, placeSprite, BGCamera{X: 35, Zoom: 1}, shownState)
	wantFloats(t, "X", p.X, 160-35-0.35*50)
	wantFloats(t, "Width", p.Width, 35)
	wantFloats(t, "Height", p.Height, 17.5)
}

func TestPlaceBGElement_ScaleStartAndScaleDelta_SetTheVerticalScale(t *testing.T) {
	el := placeElement()
	el.ScaleStartX, el.ScaleStartY = 2, 2
	el.ScaleDeltaX, el.ScaleDeltaY = 0.5, 0.1
	// ys = 100/100*2 + 0.1*(-10)*1 = 1; xs = 0.5*20*1 = 10 (stage.go:670-673),
	// xScale = 1*(2 + 10) = 12.
	p := placeOne(t, placeStage(el), placeSprite, BGCamera{X: 20, Y: -10, Zoom: 1}, shownState)
	wantFloats(t, "Height", p.Height, 1*50)
	wantFloats(t, "Width", p.Width, 12*100)
}

func TestPlaceBGElement_ParallaxYScale_FollowsTheCameraHeight(t *testing.T) {
	el := placeElement()
	el.Type = BGElementParallax
	el.YScaleDelta = 0.5
	// ysdelta = 100 + 0.5*(-40) = 80; ys = 100/80 (stage.go:660-667).
	p := placeOne(t, placeStage(el), placeSprite, BGCamera{Y: -40, Zoom: 1}, shownState)
	wantFloats(t, "Height", p.Height, 1.25*50)
}

func TestPlaceBGElement_PositiveBoundHigh_MovesTheReferenceOfYScaleDelta(t *testing.T) {
	el := placeElement()
	el.Type = BGElementParallax
	el.YScaleDelta = 0.5
	el.DeltaY = 0.5
	st := placeStage(el)
	st.CameraBounds.High = 40
	// positiveBoundhigh = 40*0.5 = 20; ysdelta = 100 + 0.5*(-40-20) = 70 (stage.go:655-661).
	p := placeOne(t, st, placeSprite, BGCamera{Y: -40, Zoom: 1}, shownState)
	wantFloats(t, "Height", p.Height, 100.0/70*50)
}

func TestPlaceBGElement_ParallaxWidth_DrawsATrapezoidConvergingOnTheViewCentre(t *testing.T) {
	el := placeElement()
	el.Type = BGElementParallax
	el.WidthTop, el.WidthBottom = 200, 100
	sprite := BGSprite{Width: 100, Height: 20, AxisX: 50, AxisY: 0}
	// xscale 2 and 1; xofs = 1*(-200/2 + 50*2) = 0 (stage.go:575-581): the top
	// edge is 200 wide from 160-100 = 60 (anim.go:1095), the bottom 100 wide;
	// db = (60-160)*(100-200)/200 = +50 puts it on 110 (render.go:790-793).
	p := placeOne(t, placeStage(el), sprite, stillCamera, shownState)
	wantFloats(t, "X", p.X, 60)
	wantFloats(t, "Width", p.Width, 200)
	wantFloats(t, "BottomWidth", p.BottomWidth, 100)
	wantFloats(t, "BottomX", p.BottomX, 110)
}

func TestPlaceBGElement_ParallaxXScale_ShearsTheBottomEdgeAwayFromTheCentre(t *testing.T) {
	el := placeElement()
	el.Type = BGElementParallax
	el.StartX = 30
	el.XScaleTop, el.XScaleBottom = 1, 2
	sprite := BGSprite{Width: 100, Height: 20, AxisX: 50, AxisY: 0}
	// xras = (2-1)/1 = 1; x = 30; the shear moves the bottom by xras*x = 30
	// (stage.go:593, 715-716, render.go:786-788).
	p := placeOne(t, placeStage(el), sprite, stillCamera, shownState)
	wantFloats(t, "X", p.X, 160+30-50)
	wantFloats(t, "BottomX", p.BottomX, 160+30-50+30)
	wantFloats(t, "BottomWidth", p.BottomWidth, 100)
}

func TestPlaceBGElement_XScaleOnANormalElement_IsNotARaster(t *testing.T) {
	el := placeElement()
	el.StartX = 30
	el.XScaleTop, el.XScaleBottom = 1, 2
	p := placeOne(t, placeStage(el), BGSprite{Width: 100, Height: 20, AxisX: 50}, stillCamera, shownState)
	wantFloats(t, "BottomX", p.BottomX, p.X)
}

func TestPlaceBGElement_TileOnX_RepeatsAcrossTheViewAtTheSpritePlusSpacing(t *testing.T) {
	el := placeElement()
	el.StartX = 10
	el.TileX = 1
	// Copies start at 120 + i*100; those overlapping 0..320 are -80..220: i -2..1.
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	wantFloats(t, "StepX", p.StepX, 100)
	if p.FirstX != -2 || p.CountX != 4 {
		t.Errorf("tiles on x = first %d count %d, want first -2 count 4", p.FirstX, p.CountX)
	}
	if p.CountY != 1 {
		t.Errorf("CountY = %d, want 1", p.CountY)
	}

	// tilespacing 20 adds to the sprite's width: step 120 (stage.go:437-445).
	el.TileSpacingX = 20
	p = placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	wantFloats(t, "StepX with spacing", p.StepX, 120)
}

func TestPlaceBGElement_TileTwiceOnX_DrawsTwoCopiesFromTheFirst(t *testing.T) {
	el := placeElement()
	el.StartX = 10
	el.TileX = 2
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	if p.FirstX != 0 || p.CountX != 2 {
		t.Errorf("tiles on x = first %d count %d, want first 0 count 2", p.FirstX, p.CountX)
	}
}

func TestPlaceBGElement_FiniteTiles_StopAtTheViewEdge(t *testing.T) {
	el := placeElement()
	el.StartX = 10
	el.TileX = 3
	// Copies at 120, 220 and 320: the third starts on the view's edge.
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	if p.FirstX != 0 || p.CountX != 2 {
		t.Errorf("tiles on x = first %d count %d, want first 0 count 2", p.FirstX, p.CountX)
	}
}

func TestPlaceBGElement_TileOnY_RepeatsDownAndUpTheView(t *testing.T) {
	el := placeElement()
	el.StartY = 100
	el.TileY = 1
	// Rows start at 100-30 = 70 + j*50; those overlapping 0..240: j -2..3.
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	wantFloats(t, "StepY", p.StepY, 50)
	if p.FirstY != -2 || p.CountY != 6 {
		t.Errorf("tiles on y = first %d count %d, want first -2 count 6", p.FirstY, p.CountY)
	}
}

func TestPlaceBGElement_ActionWithTileSpacing_StepsByTheSpacingAlone(t *testing.T) {
	el := placeElement()
	el.Type = BGElementAnim
	el.NoAction = false
	el.TileX = 1
	el.TileSpacingX = 120
	// An action's tilespacing is the whole pitch (stage.go:437-453, render.go:590-591).
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	wantFloats(t, "StepX", p.StepX, 120)

	// With no spacing, Ikemen GO draws one copy (stage.go:451-453).
	el.TileSpacingX = 0
	p = placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	if p.CountX != 1 {
		t.Errorf("CountX = %d, want 1 for an action without spacing", p.CountX)
	}
}

func TestPlaceBGElement_Window_IsMovedAndScaledAsTheViewIs(t *testing.T) {
	el := placeElement()
	el.Window = &[4]int{10, 20, 110, 70}
	// winX = 10 + 160 - 160; width 101 (inclusive corner); winY = 20 + 200 - 200.
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	wantFloats(t, "ClipX", p.ClipX, 10)
	wantFloats(t, "ClipY", p.ClipY, 20)
	wantFloats(t, "ClipW", p.ClipW, 101)
	wantFloats(t, "ClipH", p.ClipH, 51)

	// Zoomed to 0.5 with the default zoomdelta 1,1 (stage.go:735-741): scale
	// 0.5; winX = (10 + 160/0.5 - 160) * 0.5 = 85; width 101*0.5.
	p = placeOne(t, placeStage(el), placeSprite, BGCamera{Zoom: 0.5}, shownState)
	wantFloats(t, "ClipX zoomed", p.ClipX, 85)
	wantFloats(t, "ClipW zoomed", p.ClipW, 50.5)
}

func TestPlaceBGElement_NoWindow_ClipsToTheView(t *testing.T) {
	p := placeOne(t, placeStage(placeElement()), placeSprite, stillCamera, shownState)
	wantFloats(t, "ClipX", p.ClipX, 0)
	wantFloats(t, "ClipY", p.ClipY, 0)
	wantFloats(t, "ClipW", p.ClipW, 320)
	wantFloats(t, "ClipH", p.ClipH, 240)
}

func TestPlaceBGElement_WindowOffTheView_IsNotDrawn(t *testing.T) {
	el := placeElement()
	el.Window = &[4]int{400, 0, 500, 100}
	p := placeOne(t, placeStage(el), placeSprite, stillCamera, shownState)
	if p.Drawn {
		t.Error("Drawn = true, want false for a window beyond the view's right edge")
	}
}

func TestPlaceBGElement_NothingToDraw_IsNotDrawn(t *testing.T) {
	hidden := shownState
	hidden.Visible = false
	disabled := shownState
	disabled.Enabled = false
	dummy := placeElement()
	dummy.Type = BGElementDummy
	untyped := placeElement()
	untyped.Type = BGElementUntyped
	tests := []struct {
		name   string
		el     BGElement
		sprite BGSprite
		state  BGLayerState
	}{
		{"hidden by a controller", placeElement(), placeSprite, hidden},
		{"disabled by a controller", placeElement(), placeSprite, disabled},
		{"dummy element", dummy, placeSprite, shownState},
		{"untyped element", untyped, placeSprite, shownState},
		{"no sprite", placeElement(), BGSprite{}, shownState},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := placeOne(t, placeStage(tc.el), tc.sprite, stillCamera, tc.state)
			if p.Drawn {
				t.Error("Drawn = true, want false")
			}
		})
	}
}

func TestPlaceBGElements_FillsTheCallersBufferInElementOrderWithoutAllocating(t *testing.T) {
	a, b := placeElement(), placeElement()
	a.StartX = 10
	b.StartX = 20
	st := placeStage(a, b)
	states := []BGLayerState{shownState, shownState}
	sprites := []BGSprite{placeSprite, placeSprite}
	buffer := make([]BGPlacement, 0, 2)

	got := PlaceBGElements(st, states, sprites, stillCamera, placeView, buffer)

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	wantFloats(t, "first X", got[0].X, 120)
	wantFloats(t, "second X", got[1].X, 130)
	if &got[0] != &buffer[:1][0] {
		t.Error("the result does not reuse the caller's buffer")
	}
	allocs := testing.AllocsPerRun(20, func() {
		PlaceBGElements(st, states, sprites, stillCamera, placeView, got)
	})
	if allocs != 0 {
		t.Errorf("allocations per call = %v, want 0", allocs)
	}
}

func TestPlaceBGElements_ReadsOnlyTheEntriesThatExist(t *testing.T) {
	st := placeStage(placeElement(), placeElement())
	// Fewer states and sprites than elements: the missing ones are not drawn.
	got := PlaceBGElements(st, []BGLayerState{shownState}, []BGSprite{placeSprite}, stillCamera, placeView, nil)
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if !got[0].Drawn || got[1].Drawn {
		t.Errorf("Drawn = %v,%v, want true,false", got[0].Drawn, got[1].Drawn)
	}
}

func TestPlaceBGElement_HiresStage_DrawsTheArtAtHalfSize(t *testing.T) {
	el := placeElement()
	el.StartX, el.StartY = 10, 20
	st := placeStage(el)
	st.BGdef.Hires = true
	// bgscl 0.5 (stage.go:2139-2142): x = 10*0.5 = 5, xs = ys = 0.5, y = 20*0.5 = 10.
	p := placeOne(t, st, placeSprite, stillCamera, shownState)
	wantFloats(t, "X", p.X, 160+5-0.5*50)
	wantFloats(t, "Y", p.Y, 10-0.5*30)
	wantFloats(t, "Width", p.Width, 50)
	wantFloats(t, "Height", p.Height, 25)

	// Zoomed to 0.8: y = 20*0.5 + (200/0.8 - 200) = 60, drawn at 0.8 (the
	// correction of the ground is not halved, stage.go:675).
	p = placeOne(t, st, placeSprite, BGCamera{Zoom: 0.8}, shownState)
	wantFloats(t, "zoomed X", p.X, 160+0.8*5-0.8*0.5*50)
	wantFloats(t, "zoomed Y", p.Y, 0.8*60-0.8*0.5*30)
}

func TestPlaceBGElement_HiresStageWithAWrittenScale_CountsItTwice(t *testing.T) {
	el := placeElement()
	st := placeStage(el)
	st.BGdef.Hires = true
	st.BGdef.XScale, st.BGdef.XScaleWritten = 0.4, true
	// scale 0.8 and bgscl 0.5: 0.4 a pixel of art.
	p := placeOne(t, st, placeSprite, stillCamera, shownState)
	wantFloats(t, "Width", p.Width, 40)
}

func TestPlaceBGElement_HiresStage_HalvesTheWindowToo(t *testing.T) {
	el := placeElement()
	el.Window = &[4]int{10, 20, 110, 70}
	st := placeStage(el)
	st.BGdef.Hires = true
	// wscl = 0.5 (stage.go:735-741): winX = 10*0.5 = 5, width 101*0.5.
	p := placeOne(t, st, placeSprite, stillCamera, shownState)
	wantFloats(t, "ClipX", p.ClipX, 5)
	wantFloats(t, "ClipW", p.ClipW, 50.5)
}

func TestPlaceBGElement_StageTallerThanTheView_IsCroppedByCutHighAndCutLow(t *testing.T) {
	el := placeElement()
	el.StartY = 100
	// A 320x300 stage on the 320x240 view: 60 too tall (camera.go:150-160).
	tests := []struct {
		name    string
		cutHigh int
		cutLow  *int
		wantY   float64
	}{
		// cuthigh + cutlow <= 0: the whole excess is cut from the top, 100 - 60.
		{"both written as 0", 0, intPtr(0), 40},
		// share = 30*60/(30+10) = 45; 60-45 = 15 > cutlow 10, so 60 - 10 = 50 is cut: 100 - 50.
		{"cuthigh 30 and cutlow 10", 30, intPtr(10), 50},
		// no cutlow: int(300 - 200 - 300*0.05) = 85; share = 0 and 60-0 <= 85: nothing cut from the top.
		{"cutlow left to its default", 0, nil, 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := placeStage(el)
			st.BGdef.LocalCoordHeight = 300
			st.BGdef.CutHigh = tc.cutHigh
			st.BGdef.CutLow = tc.cutLow
			p := placeOne(t, st, BGSprite{Width: 10, Height: 10}, stillCamera, shownState)
			wantFloats(t, "Y", p.Y, tc.wantY)
		})
	}
}

func intPtr(n int) *int { return &n }

func TestPlaceBGElement_IndexOutsideTheStage_IsNotDrawn(t *testing.T) {
	st := placeStage(placeElement())
	for _, index := range []int{-1, 1} {
		out := BGPlacement{Drawn: true}
		PlaceBGElement(st, index, shownState, placeSprite, stillCamera, placeView, &out)
		if out.Drawn {
			t.Errorf("index %d: Drawn = true, want false", index)
		}
	}
}

func TestPlaceBGElement_FrameOffset_MovesTheAxisByTheScaledOffset(t *testing.T) {
	el := placeElement()
	el.StartX, el.StartY = 10, 20
	sprite := placeSprite
	sprite.OffsetX, sprite.OffsetY = 10, 5
	// xoff = xs*10 and yoff = ys*5 (anim.go:1083-1094): 160+10+10-50, 20+5-30.
	p := placeOne(t, placeStage(el), sprite, stillCamera, shownState)
	wantFloats(t, "X", p.X, 130)
	wantFloats(t, "Y", p.Y, -5)

	// Zoomed to 0.8 the offset is scaled with the sprite: 0.8*(10+10) - 0.8*50.
	p = placeOne(t, placeStage(el), sprite, BGCamera{Zoom: 0.8}, shownState)
	wantFloats(t, "zoomed X", p.X, 160+0.8*10+0.8*10-0.8*50)
}

func TestPlaceBGElement_FrameFlippedHorizontally_MirrorsTheSpriteAboutItsAxis(t *testing.T) {
	el := placeElement()
	el.StartX, el.StartY = 10, 20
	sprite := placeSprite
	sprite.FlipH = true
	// xs = -1: left = 160 + 10 - (-1)*50 = 220, the quad runs from 220 back to
	// 120 around the axis at 170 (anim.go:1100-1115, render.go:876).
	p := placeOne(t, placeStage(el), sprite, stillCamera, shownState)
	wantFloats(t, "X", p.X, 220)
	wantFloats(t, "Width", p.Width, -100)
	wantFloats(t, "Y", p.Y, -10)
	wantFloats(t, "Height", p.Height, 50)

	// Ikemen GO reverses the sign of the offset of a flipped frame (anim.go:78-81),
	// and the scale's sign reverses it again: the axis still moves right by 10.
	sprite.OffsetX = 10
	p = placeOne(t, placeStage(el), sprite, stillCamera, shownState)
	wantFloats(t, "X with offset", p.X, 230)
}

func TestPlaceBGElement_FrameFlippedVertically_MirrorsTheSpriteAboutItsAxis(t *testing.T) {
	el := placeElement()
	el.StartX, el.StartY = 10, 20
	sprite := placeSprite
	sprite.FlipV = true
	// ys = -1: top = 20 - (-1)*30 = 50, the quad runs from 50 up to 0.
	p := placeOne(t, placeStage(el), sprite, stillCamera, shownState)
	wantFloats(t, "Y", p.Y, 50)
	wantFloats(t, "Height", p.Height, -50)
	wantFloats(t, "X", p.X, 120)
}

func TestPlaceBGElement_FlippedTiles_StepTheSameWayAsUnflippedOnes(t *testing.T) {
	el := placeElement()
	el.StartX = 10
	el.TileX = 1
	sprite := placeSprite
	sprite.FlipH = true
	p := placeOne(t, placeStage(el), sprite, stillCamera, shownState)
	wantFloats(t, "StepX", p.StepX, 100)
	// The axis is at 170; copies cover 120..220 + i*100: i -2..1 touch 0..320.
	if p.FirstX != -2 || p.CountX != 4 {
		t.Errorf("tiles on x = first %d count %d, want first -2 count 4", p.FirstX, p.CountX)
	}
}

func TestTileRange_CapsTheCopiesOfOneAxis(t *testing.T) {
	cases := []struct {
		name              string
		origin, low, high float64
		step, limit       float64
		flag              int
	}{
		{"endless tile of a tiny step over a huge view", 0, 0, 10, 0.01, 1e9, 1},
		{"a count of 1e9 copies", 0, 0, 10, 1, 1e12, 1000000000},
		{"endless tile, the view far from the origin", -1e15, 0, 10, 0.5, 1e9, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, count := tileRange(c.origin, c.low, c.high, c.step, c.limit, c.flag)
			if count > maxTileCopies {
				t.Errorf("count = %d, want at most %d", count, maxTileCopies)
			}
		})
	}
}

func TestTileRange_KeepsEveryCopyOfARealTile(t *testing.T) {
	// A 320 pixel view tiled by an 8 pixel sprite: 40 copies, none dropped.
	first, count := tileRange(0, 0, 8, 8, 320, 1)
	if count < 40 || count > 42 {
		t.Errorf("first = %d, count = %d, want about 40 copies", first, count)
	}
}

func TestPlaceBGElements_ANumberPastWhatAFloatHoldsIsNotDrawn(t *testing.T) {
	s := &Stage{
		BGdef:    BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240, XScale: 1, YScale: 1},
		Elements: []BGElement{{Type: BGElementParallax, DeltaX: 1e307, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1}},
	}
	states := []BGLayerState{{Visible: true, Enabled: true}}
	sprites := []BGSprite{{Width: 8, Height: 8}}

	placed := PlaceBGElements(s, states, sprites, BGCamera{X: 32, Zoom: 1}, BGView{Width: 320, Height: 240}, nil)

	if placed[0].Drawn {
		t.Errorf("a placement of infinity is drawn: %+v", placed[0])
	}
	if _, err := json.Marshal(placed); err != nil {
		t.Errorf("the placements cannot be made JSON: %v", err)
	}
}

func TestPlaceBGElements_AVideoIsPlacedAsASpriteOfTheVideosSize(t *testing.T) {
	s := &Stage{
		BGdef:    BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240, XScale: 1, YScale: 1},
		Elements: []BGElement{{Type: BGElementVideo, StartX: 10, StartY: 20, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1}},
	}
	states := []BGLayerState{{Visible: true, Enabled: true}}
	view := BGView{Width: 320, Height: 240}

	withSize := PlaceBGElements(s, states, []BGSprite{{Width: 160, Height: 90}}, BGCamera{Zoom: 1}, view, nil)
	noSize := PlaceBGElements(s, states, []BGSprite{{}}, BGCamera{Zoom: 1}, view, nil)

	if !withSize[0].Drawn || withSize[0].Width != 160 || withSize[0].Height != 90 {
		t.Errorf("a video of 160x90 = %+v", withSize[0])
	}
	if noSize[0].Drawn {
		t.Errorf("a video of no known size is drawn: %+v", noSize[0])
	}
}
