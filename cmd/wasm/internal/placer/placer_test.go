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

// layersStage is a 320x240 stage of four elements: 0 "back" (normal, sprite 0,0,
// layer 0), 1 "front" (normal, sprite 0,1, layer 1), 2 "fire" (anim, action 5,
// layer 0: sprite 1,0 for 10 ticks then sprite 1,1 mirrored) and 3 "blank"
// (normal, sprite -1,-1). A visible controller hides "back" from tick 20.
func layersStage() stage.Stage {
	base := stage.BGElement{Type: stage.BGElementNormal, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1, StartX: 10, StartY: 20}
	back, front, fire, blank := base, base, base, base
	back.Name, back.Sprite = "back", stage.SpriteRef{Group: 0, Image: 0}
	front.Name, front.Sprite, front.LayerNo = "front", stage.SpriteRef{Group: 0, Image: 1}, 1
	fire.Name, fire.Type, fire.ActionNumber = "fire", stage.BGElementAnim, 5
	blank.Name, blank.Sprite = "blank", stage.SpriteRef{Group: -1, Image: -1}
	return stage.Stage{
		BGdef:    stage.BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240, ResolvedZOffset: 200, XScale: 1, YScale: 1},
		Elements: []stage.BGElement{front, back, fire, blank},
		Animations: map[int]stage.BGAnimation{5: {Frames: []stage.BGAnimFrame{
			{Sprite: stage.SpriteRef{Group: 1, Image: 0}, Time: 10},
			{Sprite: stage.SpriteRef{Group: 1, Image: 1}, Time: -1, FlipH: true},
		}}},
		BGCtrlDefs: []stage.BGCtrlDef{{Controllers: []stage.BGCtrl{
			{Type: "visible", Time: 20, CtrlIDs: nil, Params: []stage.BGCtrlParam{{Key: "value", Value: "0"}}},
		}}},
	}
}

func sheet() []SheetSprite {
	return []SheetSprite{
		{Group: 0, Image: 0, Width: 100, Height: 50, AxisX: 50, AxisY: 30},
		{Group: 0, Image: 1, Width: 40, Height: 40, AxisX: 0, AxisY: 0},
		{Group: 1, Image: 0, Width: 10, Height: 10, AxisX: 0, AxisY: 0},
		{Group: 1, Image: 1, Width: 20, Height: 10, AxisX: 0, AxisY: 0},
	}
}

func drawn(t *testing.T, r *Registry, h, tick int) []Layer {
	t.Helper()
	layers, err := r.Draw(h, tick, stage.BGCamera{Zoom: 1}, view)
	if err != nil {
		t.Fatalf("Draw(tick %d): %v", tick, err)
	}
	return layers
}

func TestDraw_GivesTheDrawnLayersBackToFrontWithTheirSprite(t *testing.T) {
	r := New()
	h := r.Open(layersStage())
	if err := r.SetSprites(h, sheet()); err != nil {
		t.Fatal(err)
	}
	layers := drawn(t, r, h, 0)
	// Order: layer 0 in file order (the front-listed element 0 is layer 1, so
	// last): back (1), fire (2), then front (0). The blank sprite shows nothing.
	var order []int
	for _, l := range layers {
		order = append(order, l.Index)
	}
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 0 {
		t.Fatalf("layers = %v, want [1 2 0]", order)
	}
	back := layers[0]
	if back.Group != 0 || back.Image != 0 || back.Placeholder || back.Placement.X != 120 || back.Placement.Y != -10 {
		t.Errorf("back = %+v, want sprite 0,0 at 120,-10", back)
	}
	if back.Blend.Mode != stage.BGBlendNone || back.Blend.Src != 255 || back.Blend.Dst != 0 {
		t.Errorf("back blend = %+v, want opaque", back.Blend)
	}
	if fire := layers[1]; fire.Group != 1 || fire.Image != 0 {
		t.Errorf("fire at tick 0 = %+v, want sprite 1,0", fire)
	}
}

func TestDraw_AnAnimatedLayerChangesFrameAndMirrorsWithTheTick(t *testing.T) {
	r := New()
	h := r.Open(layersStage())
	if err := r.SetSprites(h, sheet()); err != nil {
		t.Fatal(err)
	}
	fire := drawn(t, r, h, 10)[1]
	if fire.Index != 2 || fire.Group != 1 || fire.Image != 1 || fire.Placement.Width != -20 {
		t.Errorf("fire at tick 10 = %+v, want sprite 1,1 mirrored (width -20)", fire)
	}
}

func TestDraw_AHiddenLayerIsLeftOut(t *testing.T) {
	r := New()
	h := r.Open(layersStage())
	_ = r.SetSprites(h, sheet())
	for _, l := range drawn(t, r, h, 20) {
		if l.Index == 1 || l.Index == 2 || l.Index == 0 {
			t.Errorf("layer %d drawn at tick 20, want every layer hidden by the controller", l.Index)
		}
	}
}

func TestDraw_ASpriteMissingFromTheTableIsAPlaceholderBox(t *testing.T) {
	r := New()
	h := r.Open(layersStage())
	_ = r.SetSprites(h, sheet()[:1]) // only sprite 0,0 is known
	layers := drawn(t, r, h, 0)
	front := layers[len(layers)-1]
	if front.Index != 0 || !front.Placeholder || front.Group != 0 || front.Image != 1 {
		t.Fatalf("front = %+v, want a placeholder naming sprite 0,1", front)
	}
	// 32x32 box with its axis in the middle: X = 160 + 10 - 16 = 154, Y = 20 - 16 = 4.
	if front.Placement.Width != 32 || front.Placement.X != 154 || front.Placement.Y != 4 {
		t.Errorf("front placement = %+v, want 32 wide at 154,4", front.Placement)
	}
}

func TestDraw_AnAnimationRestartedByAControllerShowsItsFirstFrameAgain(t *testing.T) {
	s := layersStage()
	s.BGCtrlDefs = []stage.BGCtrlDef{{Controllers: []stage.BGCtrl{
		{Type: "anim", Time: 15, Params: []stage.BGCtrlParam{{Key: "value", Value: "5"}}},
	}}}
	r := New()
	h := r.Open(s)
	_ = r.SetSprites(h, sheet())
	// Without the controller tick 12 would be on frame 2; it restarts at 15.
	if fire := drawn(t, r, h, 15)[1]; fire.Image != 0 {
		t.Errorf("fire at tick 15 = %+v, want frame 1 again", fire)
	}
}

func TestSetSprites_UnknownHandle_ReturnsAnError(t *testing.T) {
	r := New()
	if err := r.SetSprites(7, sheet()); err == nil || !strings.Contains(err.Error(), "unknown handle") {
		t.Errorf("SetSprites error = %v, want unknown handle", err)
	}
	if _, err := r.Draw(7, 0, stage.BGCamera{Zoom: 1}, view); err == nil || !strings.Contains(err.Error(), "unknown handle") {
		t.Errorf("Draw error = %v, want unknown handle", err)
	}
}

func TestDraw_AnAnimControllerChangesTheActionShown(t *testing.T) {
	s := layersStage()
	s.Animations[6] = stage.BGAnimation{Frames: []stage.BGAnimFrame{{Sprite: stage.SpriteRef{Group: 0, Image: 1}, Time: -1}}}
	s.BGCtrlDefs = []stage.BGCtrlDef{{Controllers: []stage.BGCtrl{
		{Type: "anim", Time: 15, Params: []stage.BGCtrlParam{{Key: "value", Value: "6"}}},
		{Type: "anim", Time: 30, Params: []stage.BGCtrlParam{{Key: "value", Value: "99"}}},
	}}}
	r := New()
	h := r.Open(s)
	_ = r.SetSprites(h, sheet())
	if back := drawn(t, r, h, 14)[0]; back.Group != 0 || back.Image != 0 {
		t.Errorf("back at tick 14 = %+v, want its own sprite 0,0", back)
	}
	for i, layer := range drawn(t, r, h, 15) {
		if layer.Group != 0 || layer.Image != 1 {
			t.Errorf("layer %d at tick 15 = %+v, want sprite 0,1 of action 6", i, layer)
		}
	}
}
