package stage

import "math"

// This file says where and how a BG element's sprite is drawn on the view, as
// Ikemen GO draws it (src/stage.go:570-760 backGround.drawTransformed,
// 2137-2220 Stage.draw, src/anim.go:1056-1200 Animation.Draw,
// src/render.go:560-800 and 908-1000 the quads and their tiles,
// src/camera.go:135-160 and 278-283 the corrections, all @ 54d4148a). It is
// pure and does no drawing: a caller draws the sprite where it says, with
// ResolveBGBlend's blend.
//
// shortcut: no autoresizeparallax, xbottomzoomdelta, zoomscaledelta, xshear or
// angle of an element (no stage of the quick-versus collection writes them), no
// shake, no negative tile step, no 3D model.

// BGCamera is Ikemen GO's camera at one tick, in the view's pixels: X is Pos[0]
// (the view's centre in the fighters' space), Y is Pos[1], the camera height
// already multiplied by the zoom, down positive (camera.go:340), and Zoom is
// Scale divided by BaseScale. A Zoom of 0 or less is read as 1.
type BGCamera struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Zoom float64 `json:"zoom"`
}

// BGView is the view the layers are drawn on: Ikemen GO's game width and
// height, 320 by 240 by default. Every position and size BGPlacement gives is
// in its pixels, the stage's localcoord width being mapped to Width.
type BGView struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// BGSprite is the sprite an element shows at the tick, from the .sff: its
// size and its axis (the offset of the point the sprite is placed by), and,
// for an element that plays an action, what its frame gives (InFrame; all zero
// for a single sprite). A sprite of no width or height draws nothing. A ScaleX
// or ScaleY of 0 is read as 1; Angle is in degrees, counter-clockwise.
type BGSprite struct {
	Width   int     `json:"width"`
	Height  int     `json:"height"`
	AxisX   int     `json:"axisX"`
	AxisY   int     `json:"axisY"`
	OffsetX float64 `json:"offsetX"`
	OffsetY float64 `json:"offsetY"`
	FlipH   bool    `json:"flipH"`
	FlipV   bool    `json:"flipV"`
	ScaleX  float64 `json:"scaleX"`
	ScaleY  float64 `json:"scaleY"`
	Angle   float64 `json:"angle"`
}

// InFrame is the sprite as frame shows it. A frame scaled to 0 shows nothing.
func (s BGSprite) InFrame(frame BGFrame) BGSprite {
	if frame.ScaleX == 0 || frame.ScaleY == 0 {
		return BGSprite{}
	}
	s.OffsetX, s.OffsetY = frame.OffsetX, frame.OffsetY
	s.FlipH, s.FlipV = frame.FlipH, frame.FlipV
	s.ScaleX, s.ScaleY, s.Angle = frame.ScaleX, frame.ScaleY, frame.Angle
	return s
}

// scale is the frame's scale, 1 where none is given.
func (s BGSprite) scale() (x, y float64) {
	x, y = s.ScaleX, s.ScaleY
	if x == 0 {
		x = 1
	}
	if y == 0 {
		y = 1
	}
	return x, y
}

// flipSigns are the signs of the horizontal and vertical scale a frame's flips
// give: -1 for a flipped axis (anim.go:1074-1076).
func (s BGSprite) flipSigns() (h, v float64) {
	h, v = 1, 1
	if s.FlipH {
		h = -1
	}
	if s.FlipV {
		v = -1
	}
	return h, v
}

// BGPlacement is where and how one element's sprite is drawn. A copy of the
// sprite is the quad whose top edge starts at (X, Y) and is Width wide, whose
// bottom edge starts at (BottomX, Y+Height) and is BottomWidth wide, each row
// in between being the straight line between the two edges, as a parallax
// element is drawn (the two edges are the same width and BottomX is X for any
// other). Width and Height are negative for a mirrored sprite.
//
// Tiles repeat the quad: copy i on x starts at X + i*StepX on its top edge and
// BottomX + i*BottomStepX on its bottom one, copy j on y is Y + j*StepY lower,
// for i from FirstX over CountX copies and j from FirstY over CountY. They
// are the copies that touch the view, as Ikemen GO draws them; an untiled
// sprite is one copy, FirstX and FirstY 0.
//
// Angle turns each copy that many degrees counter-clockwise on the view about
// the point (PivotX + i*BottomStepX, PivotY + j*StepY), the sprite's axis, when
// it is not 0; every other number is the one before the turn
// (src/render.go:306-338, 341-345 @ v1.0.0).
//
// The clip is the rectangle the sprite is cut to, inside the view, from the
// element's window (Ikemen GO rounds it to the screen's pixels).
type BGPlacement struct {
	Drawn       bool    `json:"drawn"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	BottomX     float64 `json:"bottomX"`
	BottomWidth float64 `json:"bottomWidth"`
	FirstX      int     `json:"firstX"`
	CountX      int     `json:"countX"`
	StepX       float64 `json:"stepX"`
	BottomStepX float64 `json:"bottomStepX"`
	FirstY      int     `json:"firstY"`
	CountY      int     `json:"countY"`
	StepY       float64 `json:"stepY"`
	Angle       float64 `json:"angle"`
	PivotX      float64 `json:"pivotX"`
	PivotY      float64 `json:"pivotY"`
	ClipX       float64 `json:"clipX"`
	ClipY       float64 `json:"clipY"`
	ClipW       float64 `json:"clipW"`
	ClipH       float64 `json:"clipH"`
}

// bgFrame is what is the same for every element of a stage for one camera.
type bgFrame struct {
	view        BGView
	localScale  float64
	stageScaleX float64
	// stageScaleZero is whether the stage's scale is written as 0: nothing is drawn.
	stageScaleZero       bool
	stageScaleY          float64
	zoom                 float64
	posX, posY           float64
	ground               float64
	aspectCorrection     float64
	zoomAnchorCorrection float64
	boundHigh            float64
	// artScale is Ikemen GO's bgscl: 0.5 for a hires stage, 1 for any other.
	artScale float64
}

// mugenLocalWidth and mugenLocalHeight are the localcoord of a stage that
// declares none.
const (
	mugenLocalWidth  = 320
	mugenLocalHeight = 240
)

func newBGFrame(s *Stage, cam BGCamera, view BGView) bgFrame {
	bgdef := s.BGdef
	localWidth := float64(bgdef.LocalCoordWidth)
	if localWidth <= 0 {
		localWidth = mugenLocalWidth
	}
	localHeight := float64(bgdef.LocalCoordHeight)
	if localHeight <= 0 {
		localHeight = mugenLocalHeight
	}
	f := bgFrame{view: view, zoom: cam.Zoom, artScale: 1}
	f.stageScaleX, f.stageScaleY = bgdef.DrawScale()
	if bgdef.Hires {
		f.artScale = 0.5
	}
	if f.zoom <= 0 {
		f.zoom = 1
	}
	// A stage scale written as 0 draws nothing, as in Ikemen GO (DrawScale).
	// shortcut: a negative one is read as 1, where Ikemen GO flips the art; no
	// stage writes one.
	f.stageScaleZero = f.stageScaleX == 0 || f.stageScaleY == 0
	if f.stageScaleX < 0 {
		f.stageScaleX = 1
	}
	if f.stageScaleY < 0 {
		f.stageScaleY = 1
	}
	f.localScale = view.Width / localWidth
	f.posX = cam.X / f.localScale
	f.posY = cam.Y / f.localScale
	f.ground = float64(bgdef.ResolvedZOffset) * f.localScale
	f.boundHigh = float64(s.CameraBounds.High)
	f.aspectCorrection = aspectCorrection(bgdef, localHeight, f.localScale, view.Height)
	if ResolveCameraZoom(bgdef).AnchorBottom {
		f.zoomAnchorCorrection = f.ground - (view.Height + f.aspectCorrection - (view.Height-f.ground+f.aspectCorrection)*f.zoom)
	}
	return f
}

// aspectCorrection is how far the stage is moved on the view when its
// localcoord height is not the view's: a shorter stage is bottom-aligned, less
// its overdrawlow, up to half the gap; a taller one is cropped by its cuthigh
// and cutlow (camera.go:149-160).
func aspectCorrection(bgdef BGdef, localHeight, localScale, viewHeight float64) float64 {
	stageHeight := localHeight * localScale
	if stageHeight < viewHeight {
		gap := viewHeight - stageHeight
		return math.Min(0, -gap+math.Min(gap/2, float64(bgdef.OverdrawLow)*localScale))
	}
	if stageHeight == viewHeight {
		return 0
	}
	cutHigh := bgdef.CutHigh
	cutLow := int(localHeight - float64(bgdef.ResolvedZOffset) - localHeight*0.05)
	if bgdef.CutLow != nil {
		cutLow = *bgdef.CutLow
	}
	excess := math.Ceil(stageHeight) - viewHeight
	if cutHigh+cutLow <= 0 {
		return excess
	}
	high := math.Ceil(float64(cutHigh) * localScale)
	low := math.Ceil(float64(cutLow) * localScale)
	share := high * excess / (high + low)
	if excess-share <= float64(cutLow) {
		return share
	}
	return excess - low
}

// PlaceBGElement says where and how element index of s is drawn, for the
// element's state at the tick (ResolveBGCtrlState), the sprite it shows
// (ResolveAnimationFrame, then the sprite sheet), the camera and the view. It
// writes into out, whose Drawn is false when Ikemen GO draws nothing: an
// element hidden by a controller, a dummy or untyped element, a video the
// caller gave no size, a sprite
// of no size, or a window outside the view.
func PlaceBGElement(s *Stage, index int, state BGLayerState, sprite BGSprite, cam BGCamera, view BGView, out *BGPlacement) {
	if index < 0 || index >= len(s.Elements) {
		*out = BGPlacement{}
		return
	}
	frame := newBGFrame(s, cam, view)
	el := linkedElement(s.Elements, index)
	frame.place(&el, state, sprite, out)
}

// PlaceBGElements places every element of s for one camera and tick: states
// and sprites hold one entry per element, in element order (an element
// without an entry is not drawn). The result is out resized to the number of
// elements, so a caller that passes the previous result back allocates
// nothing. Elements come in file order; Ikemen GO draws those of one layerno
// in that order.
func PlaceBGElements(s *Stage, states []BGLayerState, sprites []BGSprite, cam BGCamera, view BGView, out []BGPlacement) []BGPlacement {
	if cap(out) < len(s.Elements) {
		out = make([]BGPlacement, len(s.Elements))
	}
	out = out[:len(s.Elements)]
	frame := newBGFrame(s, cam, view)
	for i := range s.Elements {
		if i >= len(states) || i >= len(sprites) {
			out[i] = BGPlacement{}
			continue
		}
		el := &s.Elements[i]
		if el.PositionLink {
			linked := linkedElement(s.Elements, i)
			el = &linked
		}
		frame.place(el, states[i], sprites[i], &out[i])
		if !out[i].finite() {
			// A number past what a float holds (a delta of 1e308 times a
			// camera): nothing a caller could draw, and not a value JSON can carry.
			out[i] = BGPlacement{}
		}
	}
	return out
}

// finite reports whether every number of the placement is one a caller can use.
func (p BGPlacement) finite() bool {
	for _, v := range []float64{p.X, p.Y, p.Width, p.Height, p.BottomX, p.BottomWidth, p.StepX, p.BottomStepX, p.StepY, p.Angle, p.PivotX, p.PivotY, p.ClipX, p.ClipY, p.ClipW, p.ClipH} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// bgQuad is the scales and the shear an element is drawn with.
type bgQuad struct {
	// xScale and xBottomScale are the horizontal scales of the sprite's top
	// and bottom edges; yScale the vertical one, all before the zoom.
	xScale, xBottomScale, yScale float64
	// shear moves the bottom edge by shear times its height (a parallax
	// element's xscale).
	shear float64
	// x and y are the element's position in stage units, before the zoom.
	x, y float64
}

// floored is the frame with the camera position floored.
func (f *bgFrame) floored() *bgFrame {
	g := *f
	g.posX, g.posY = math.Floor(f.posX), math.Floor(f.posY)
	return &g
}

func (f *bgFrame) place(el *BGElement, state BGLayerState, sprite BGSprite, out *BGPlacement) {
	*out = BGPlacement{}
	if f.stageScaleZero || !drawsSprite(el.Type) || !state.Visible || !state.Enabled || sprite.Width <= 0 || sprite.Height <= 0 {
		return
	}
	zoomDelta := [2]float64{1, 1}
	if el.ZoomDelta != nil {
		zoomDelta = *el.ZoomDelta
	}
	// Zoom scaling, stage.go:596-600.
	zoomX := f.zoom + (1-f.zoom)*(1-zoomDelta[0])
	zoomY := f.zoom + (1-f.zoom)*(1-zoomDelta[1])
	if zoomX == 0 || zoomY == 0 {
		return
	}
	quad, ok := f.quad(el, state, sprite, zoomX, zoomY, zoomDelta)
	if !ok {
		return
	}
	scaleX := zoomX * f.localScale * f.stageScaleX
	scaleY := zoomY * f.localScale * f.stageScaleY
	f.layOut(sprite, quad, scaleX, scaleY, out)
	if !f.tile(el, sprite, out) {
		return
	}
	clipFrame := f
	if el.RoundPos {
		clipFrame = f.floored()
	}
	out.Drawn = clipFrame.clip(el, zoomDelta, scaleX, scaleY, out)
}

// drawsSprite is whether Ikemen GO has a sprite to draw for a type of element.
// A video element draws the frames of its video as a sprite of the video's
// size and no axis, the caller giving that size as the element's BGSprite
// (src/stage.go:774-801 @ 54d4148a); with no size it is drawn nowhere.
func drawsSprite(t BGElementType) bool {
	return t == BGElementNormal || t == BGElementAnim || t == BGElementParallax || t == BGElementVideo
}

// quad works the element's scales, shear and position out (stage.go:570-730).
func (f *bgFrame) quad(el *BGElement, state BGLayerState, sprite BGSprite, zoomX, zoomY float64, zoomDelta [2]float64) (bgQuad, bool) {
	parallax := el.Type == BGElementParallax
	spriteWidth := float64(sprite.Width)
	xScale, xBottomScale := 1.0, 1.0
	scaleStartX := el.ScaleStartX
	xOffset := 0.0
	if parallax && (el.WidthTop != 0 || el.WidthBottom != 0) {
		xScale = float64(el.WidthTop) / spriteWidth
		xBottomScale = float64(el.WidthBottom) / spriteWidth
		scaleStartX = math.Abs(scaleStartX)
		xOffset = scaleStartX * (-float64(el.WidthTop)/2 + float64(sprite.AxisX)*xScale)
	}
	rasterRatio := 0.0
	if parallax {
		if el.XScaleTop == 0 {
			return bgQuad{}, false
		}
		rasterRatio = (el.XScaleBottom - el.XScaleTop) / el.XScaleTop
	}
	// Scroll against the camera, stage.go:633-651, from the start moved by
	// the controllers.
	scrollX := f.posX / f.stageScaleX
	scrollY := f.posY / f.zoom / f.stageScaleY
	if el.RoundPos {
		// The camera is floored for a stage of an old MUGEN version
		// (stage.go:637-649); the rest of the element's maths read the floored
		// position too (the pos[i] = floor assignment).
		scrollX, scrollY = math.Floor(scrollX), math.Floor(scrollY)
		f = f.floored()
	}
	x := (el.StartX + xOffset - scrollX*el.DeltaX + state.OffsetX) * f.artScale
	y := (el.StartY - scrollY*el.DeltaY + state.OffsetY) * f.artScale

	// A positive boundhigh moves the reference of yscaledelta (stage.go:653-667).
	positiveBoundHigh := 0.0
	if f.boundHigh > 0 {
		positiveBoundHigh = f.boundHigh * el.DeltaY * f.artScale / f.zoom / f.stageScaleY
	}
	yScaleStart := DefaultYScaleStart
	if parallax && el.YScaleStart != nil {
		yScaleStart = *el.YScaleStart
	}
	yScaleDivisor := yScaleStart + el.YScaleDelta*(f.posY-positiveBoundHigh)
	if yScaleStart*yScaleDivisor < 0 {
		yScaleDivisor = -yScaleDivisor
	}
	if yScaleDivisor == 0 {
		return bgQuad{}, false
	}
	yScale := (100/yScaleDivisor)*el.ScaleStartY*f.artScale + el.ScaleDeltaY*f.posY*el.DeltaY*f.artScale/f.zoom/f.stageScaleY
	xGrowth := el.ScaleDeltaX * f.posX * el.DeltaX * f.artScale / f.stageScaleX

	// The camera's corrections of y (stage.go:675-686).
	y += (f.ground/zoomY - f.ground) / f.localScale / f.stageScaleY
	y -= f.aspectCorrection / (zoomY * f.localScale * f.stageScaleY)
	y -= (f.zoomAnchorCorrection / (zoomY * f.localScale * f.stageScaleY)) * zoomDelta[1]

	quad := bgQuad{x: x, y: y, yScale: yScale}
	quad.xScale = xScale * f.artScale * (scaleStartX + xGrowth)
	quad.xBottomScale = xBottomScale * f.artScale * (scaleStartX + xGrowth)
	if rasterRatio != 0 {
		xRecip := 1 + zoomDelta[0]*(1/zoomX-1)
		divisor := math.Abs(yScale) * f.localScale * f.stageScaleY * float64(sprite.Height) * el.ScaleStartY
		quad.shear = rasterRatio * x / divisor * xRecip * el.ScaleStartY
	}
	if !isFinite(quad.shear) || !isFinite(quad.xScale) || !isFinite(quad.yScale) {
		return bgQuad{}, false
	}
	return quad, true
}

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// layOut puts the first copy's corners on the view (anim.go:1056-1135,
// render.go:786-800). A flipped frame has a negative scale on its axis, and
// moves the sprite by its offset times that scale (anim.go:1074-1076,
// 1083-1094: Ikemen GO also reverses the offset's sign for a flipped frame,
// which the scale's sign reverses back). The frame's own scale sizes the sprite
// about its axis and leaves the offset alone (src/anim.go:933-952 @ v1.0.0).
func (f *bgFrame) layOut(sprite BGSprite, quad bgQuad, scaleX, scaleY float64, out *BGPlacement) {
	spriteWidth := float64(sprite.Width)
	spriteHeight := float64(sprite.Height)
	flipX, flipY := sprite.flipSigns()
	xs := quad.xScale * scaleX * flipX
	ys := quad.yScale * scaleY * flipY
	out.PivotX = f.view.Width/2 + scaleX*quad.x + xs*sprite.OffsetX*flipX
	out.PivotY = scaleY*quad.y + ys*sprite.OffsetY*flipY
	out.Angle = sprite.Angle
	frameX, frameY := sprite.scale()
	xs *= frameX
	ys *= frameY
	out.X = out.PivotX - xs*float64(sprite.AxisX)
	out.Y = out.PivotY - ys*float64(sprite.AxisY)
	out.Width = xs * spriteWidth
	out.Height = ys * spriteHeight
	out.BottomWidth = scaleX * quad.xBottomScale * flipX * frameX * spriteWidth
	out.BottomX = out.X + scaleX*quad.shear*ys*spriteHeight
	// The convergence is worked on the widths as drawn without the flip.
	top := out.Width * flipX
	bottom := out.BottomWidth * flipX
	if math.Abs(top) >= 0.01 {
		out.BottomX += (out.X - f.view.Width/2) * (bottom - top) / math.Abs(top)
	}
}

// tile works the repeats out (stage.go:437-453, anim.go:1100-1126,
// render.go:586-625, 626-700, 880-905) and reports whether any copy is left.
func (f *bgFrame) tile(el *BGElement, sprite BGSprite, out *BGPlacement) bool {
	parallax := el.Type == BGElementParallax
	flagX, flagY := el.TileX, el.TileY
	if flagX < 0 {
		flagX = math.MaxInt32
	}
	if flagY < 0 {
		flagY = math.MaxInt32
	}
	if parallax {
		flagY = 0
	}
	// What Ikemen GO stores as the spacing: nothing for a parallax element,
	// the written one for an action, which then tiles only when it is not 0,
	// the written one plus the sprite's size for a single sprite.
	spacingX, spacingY := 0, 0
	switch {
	case parallax:
	case el.playsAction():
		spacingX, spacingY = el.TileSpacingX, el.TileSpacingY
		if spacingX == 0 {
			flagX = 0
		}
		if spacingY == 0 {
			flagY = 0
		}
	default:
		spacingX, spacingY = el.TileSpacingX+sprite.Width, el.TileSpacingY+sprite.Height
	}
	spriteWidth := float64(sprite.Width)
	spriteHeight := float64(sprite.Height)
	pitchX := float64(renderSpacing(spacingX, sprite.Width)) + spriteWidth
	pitchY := float64(renderSpacing(spacingY, sprite.Height)) + spriteHeight
	// A flipped or scaled frame steps the way it would as it is written
	// (render.go:586-591; the division by xas and yas, src/render.go:477-478 @
	// v1.0.0).
	flipX, flipY := sprite.flipSigns()
	frameX, frameY := sprite.scale()
	out.StepX = out.Width * flipX / frameX / spriteWidth * pitchX
	out.BottomStepX = out.BottomWidth * flipX / frameX / spriteWidth * pitchX
	out.StepY = out.Height * flipY / frameY / spriteHeight * pitchY

	left := math.Min(math.Min(0, out.Width), math.Min(out.BottomX-out.X, out.BottomX-out.X+out.BottomWidth))
	right := math.Max(math.Max(0, out.Width), math.Max(out.BottomX-out.X, out.BottomX-out.X+out.BottomWidth))
	stepX := math.Min(out.StepX, out.BottomStepX)
	out.FirstX, out.CountX = tileRange(out.X, left, right, stepX, f.view.Width, flagX)
	out.FirstY, out.CountY = tileRange(out.Y, math.Min(0, out.Height), math.Max(0, out.Height), out.StepY, f.view.Height, flagY)
	return out.CountX > 0 && out.CountY > 0
}

// renderSpacing is the spacing the renderer works with: a positive one less
// the sprite's size, any other as it is (render.go:880-905).
func renderSpacing(spacing, size int) int {
	if spacing > 0 {
		return spacing - size
	}
	return spacing
}

// tileRange is the first copy and the number of copies of a span that goes
// from origin+low to origin+high (copy 0), repeated every step, that touch
// 0 to limit. A flag of 0 is one copy, 1 repeats both ways, more is that many
// copies from the first, those past the limit dropped. A step of less than
// 0.01 or a negative one is one copy.
func tileRange(origin, low, high, step, limit float64, flag int) (first, count int) {
	if flag == 0 || step < 0.01 {
		return 0, 1
	}
	last := int(math.Ceil((limit-low-origin)/step)) - 1
	if flag == 1 {
		first = int(math.Floor((-high-origin)/step)) + 1
		return capCopies(first, max(0, last-first+1))
	}
	return 0, min(maxTileCopies, max(0, min(flag, last+1)))
}

// maxTileCopies is the most copies of a sprite along one axis that a placement
// asks a caller to draw. Ikemen GO draws as many as the view holds; a view the
// size of a screen holds a few hundred, and a step of 0.01 pixel on a view of
// 1e9 pixels (a caller's mistake or a hostile file) would ask for 1e11. The
// cap is beyond anything a real stage reaches (backlog item 017).
const maxTileCopies = 4096

// capCopies keeps the copies nearest to the view's origin when there are too
// many, and a first copy that is a number a caller can add to.
func capCopies(first, count int) (int, int) {
	if count > maxTileCopies {
		count = maxTileCopies
	}
	return first, count
}

// clip is the element's window on the view (stage.go:715-760) and whether
// anything of it is on the view.
func (f *bgFrame) clip(el *BGElement, zoomDelta [2]float64, scaleX, scaleY float64, out *BGPlacement) bool {
	out.ClipX, out.ClipY, out.ClipW, out.ClipH = 0, 0, f.view.Width, f.view.Height
	window := el.Window
	masked := el.MaskWindow != nil
	if masked {
		window = el.MaskWindow
	}
	if window == nil {
		return true
	}
	x1, x2 := sortedPair(window[0], window[2])
	y1, y2 := sortedPair(window[1], window[3])
	if !masked {
		// The far corner is part of a "window", not of a "maskwindow".
		x2++
		y2++
	}
	localX := f.localScale * f.stageScaleX
	windowScaleX := math.Max(0, f.zoom+(1-f.zoom)*(1-math.Max(0, zoomDelta[0]))) * f.artScale * localX
	windowScaleY := math.Max(0, f.zoom+(1-f.zoom)*(1-math.Max(0, zoomDelta[1]))) * f.artScale * f.localScale * f.stageScaleY

	winX := float64(x1) - f.posX/f.stageScaleX*el.WindowDeltaX + f.view.Width/2/scaleX
	if !masked {
		winX -= f.view.Width / 2 / localX
	}
	winX *= windowScaleX
	winY := float64(y1) - f.posY/f.zoom/f.stageScaleY*el.WindowDeltaY
	winY += f.ground/scaleY - f.ground/f.localScale/f.stageScaleY
	winY -= f.aspectCorrection / scaleY
	winY -= (f.zoomAnchorCorrection / scaleY) * zoomDelta[1]
	winY *= windowScaleY
	winW := float64(x2-x1) * windowScaleX
	winH := float64(y2-y1) * windowScaleY

	left := math.Max(winX, 0)
	top := math.Max(winY, 0)
	right := math.Min(winX+winW, f.view.Width)
	bottom := math.Min(winY+winH, f.view.Height)
	if right <= left || bottom <= top {
		return false
	}
	out.ClipX, out.ClipY, out.ClipW, out.ClipH = left, top, right-left, bottom-top
	return true
}

func sortedPair(a, b int) (low, high int) {
	if a > b {
		return b, a
	}
	return a, b
}
