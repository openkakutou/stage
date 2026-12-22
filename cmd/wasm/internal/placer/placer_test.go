package placer

import (
	"strings"
	"testing"

	stage "github.com/openkakutou/stage"
)

var (
	view   = stage.BGView{Width: 320, Height: 240}
	sprite = stage.BGSprite{Width: 100, Height: 50, AxisX: 50, AxisY: 30}
)

// movingStage is a 320x240 stage with one 100x50 element at start 10,20
// (X = 160 + 10 - 50 = 120, Y = 20 - 30 = -10 at camera 0) that a posadd
// controller moves by 3 on X on each tick from 0 to 9.
func movingStage() stage.Stage {
	return stage.Stage{
		BGdef:    stage.BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240, ResolvedZOffset: 200, XScale: 1, YScale: 1},
		Elements: []stage.BGElement{{Name: "near", Type: stage.BGElementNormal, StartX: 10, StartY: 20, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1}},
		BGCtrlDefs: []stage.BGCtrlDef{{Controllers: []stage.BGCtrl{
			{Type: "posadd", Params: []stage.BGCtrlParam{{Key: "time", Value: "0,9"}, {Key: "x", Value: "3"}}},
		}}},
	}
}

func placeX(t *testing.T, r *Registry, handle, tick int, camX float64) float64 {
	t.Helper()
	placed, err := r.Place(handle, tick, stage.BGCamera{X: camX, Zoom: 1}, view, []stage.BGSprite{sprite})
	if err != nil {
		t.Fatalf("Place(tick %d): %v", tick, err)
	}
	if len(placed) != 1 || !placed[0].Drawn {
		t.Fatalf("Place(tick %d) = %+v, want one drawn placement", tick, placed)
	}
	return placed[0].X
}

func TestPlace_PlacesTheOpenedStageAtTheTickAndCamera(t *testing.T) {
	r := New()
	h := r.Open(movingStage())

	// 120 at rest; the posadd gives 3 on each of ticks 0..9, so 3 at tick 0 and
	// 30 from tick 9 on.
	if x := placeX(t, r, h, 0, 0); x != 123 {
		t.Errorf("X at tick 0 = %v, want 123", x)
	}
	if x := placeX(t, r, h, 10, 0); x != 150 {
		t.Errorf("X at tick 10 = %v, want 150", x)
	}
	// A camera at x 40 moves a delta-1 element by -40.
	if x := placeX(t, r, h, 10, 40); x != 110 {
		t.Errorf("X at tick 10, camera 40 = %v, want 110", x)
	}
}

func TestPlace_TicksInAnyOrderGiveTheirOwnState(t *testing.T) {
	r := New()
	h := r.Open(movingStage())
	for _, c := range []struct {
		tick int
		want float64
	}{{4, 135}, {5, 138}, {5, 138}, {2, 129}, {10, 150}, {50, 150}, {0, 123}} {
		if x := placeX(t, r, h, c.tick, 0); x != c.want {
			t.Errorf("X at tick %d = %v, want %v", c.tick, x, c.want)
		}
	}
}

func TestPlace_OpenedStagesAreIndependent(t *testing.T) {
	r := New()
	moving := r.Open(movingStage())
	still := movingStage()
	still.BGCtrlDefs = nil
	fixed := r.Open(still)
	if moving == fixed {
		t.Fatalf("two opened stages share the handle %d", moving)
	}
	if x := placeX(t, r, moving, 10, 0); x != 150 {
		t.Errorf("moving stage X = %v, want 150", x)
	}
	if x := placeX(t, r, fixed, 10, 0); x != 120 {
		t.Errorf("still stage X = %v, want 120", x)
	}
}

func TestPlace_ClosedOrUnknownHandle_ReturnsAnErrorNamingTheHandle(t *testing.T) {
	r := New()
	h := r.Open(movingStage())
	if err := r.Close(h); err != nil {
		t.Fatalf("Close: %v", err)
	}
	for _, handle := range []int{h, 0, -1, 99} {
		_, err := r.Place(handle, 0, stage.BGCamera{Zoom: 1}, view, nil)
		if err == nil || !strings.Contains(err.Error(), "unknown handle") {
			t.Errorf("Place(handle %d) error = %v, want one saying the handle is unknown", handle, err)
		}
	}
}

func TestClose_FreesTheStageAndRefusesASecondClose(t *testing.T) {
	r := New()
	h := r.Open(movingStage())
	other := r.Open(movingStage())
	if err := r.Close(h); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if len(r.opened) != 1 {
		t.Errorf("%d stages are still held after closing one of two, want 1", len(r.opened))
	}
	if err := r.Close(h); err == nil || !strings.Contains(err.Error(), "unknown handle") {
		t.Errorf("second Close error = %v, want unknown handle", err)
	}
	if x := placeX(t, r, other, 10, 0); x != 150 {
		t.Errorf("the other stage X = %v, want 150", x)
	}
}

func TestOpen_HandlesAreNotReusedAfterAClose(t *testing.T) {
	r := New()
	first := r.Open(movingStage())
	if err := r.Close(first); err != nil {
		t.Fatal(err)
	}
	second := r.Open(movingStage())
	if second == first {
		t.Errorf("handle %d given again after its close", second)
	}
}
