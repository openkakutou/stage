// Package placer holds the stages a web page has opened, so that placing the
// layers of one at a tick does not need the stage sent again. It lives
// outside the js-tagged glue so that `go test` can exercise it.
package placer

import (
	"fmt"
	"sort"

	stage "github.com/openkakutou/stage"
)

// Registry keeps opened stages by handle. A JS page is single-threaded, so
// it is not safe for concurrent use.
type Registry struct {
	next   int
	opened map[int]*openedStage
}

// openedStage is one stage with the controller simulation that follows the
// ticks the page asks for, and the placements buffer it reuses.
type openedStage struct {
	stage  stage.Stage
	sim    *stage.BGCtrlSimulation
	placed []stage.BGPlacement
	// order is the indexes of the elements a preview draws, back to front: a
	// stable sort on layerno, of the types that show a sprite.
	order []int
	// sheet holds the size and axis of the sprites of the stage's sheet, by
	// reference, once the page gave them (SetSprites).
	sheet   map[stage.SpriteRef]stage.BGSprite
	sprites []stage.BGSprite
	shown   []shownLayer
	layers  []Layer
}

// New returns a registry with no stage open.
func New() *Registry {
	return &Registry{next: 1, opened: map[int]*openedStage{}}
}

// Open keeps s and returns its handle, a positive number never given twice by
// this registry. The stage stays held until Close.
func (r *Registry) Open(s stage.Stage) int {
	handle := r.next
	r.next++
	r.opened[handle] = &openedStage{stage: s, sim: stage.NewBGCtrlSimulation(s), order: drawOrder(s.Elements)}
	return handle
}

// Place places every layer of the stage opened as handle at tick: the
// controllers' state, then the placement of each element with its sprite. The
// result is valid until the next Place on the same handle, which reuses it.
// Ticks may come in any order; going forward costs only the ticks in between
// (see stage.BGCtrlSimulation).
func (r *Registry) Place(handle, tick int, cam stage.BGCamera, view stage.BGView, sprites []stage.BGSprite) ([]stage.BGPlacement, error) {
	o, ok := r.opened[handle]
	if !ok {
		return nil, unknownHandle(handle)
	}
	states := o.sim.StateAt(tick)
	o.placed = stage.PlaceBGElements(&o.stage, states, sprites, cam, view, o.placed)
	return o.placed, nil
}

// Close frees the stage opened as handle. Its handle is not given again.
func (r *Registry) Close(handle int) error {
	if _, ok := r.opened[handle]; !ok {
		return unknownHandle(handle)
	}
	delete(r.opened, handle)
	return nil
}

func unknownHandle(handle int) error {
	return fmt.Errorf("unknown handle %d (never opened, or already closed)", handle)
}

// drawOrder is the indexes of the elements that show a sprite (normal,
// parallax, anim), back to front: a stable sort on layerno, as the game orders
// them.
func drawOrder(elements []stage.BGElement) []int {
	var order []int
	for i, e := range elements {
		switch e.Type {
		case stage.BGElementNormal, stage.BGElementParallax, stage.BGElementAnim:
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return elements[order[a]].LayerNo < elements[order[b]].LayerNo })
	return order
}

// SheetSprite is the size and axis of one sprite of the stage's sprite sheet.
type SheetSprite struct {
	Group, Image, Width, Height, AxisX, AxisY int
}

// SetSprites gives the table of the sprites of the stage's sheet, replacing the
// one given before.
func (r *Registry) SetSprites(handle int, table []SheetSprite) error {
	o, ok := r.opened[handle]
	if !ok {
		return unknownHandle(handle)
	}
	o.sheet = make(map[stage.SpriteRef]stage.BGSprite, len(table))
	for _, sp := range table {
		o.sheet[stage.SpriteRef{Group: sp.Group, Image: sp.Image}] = stage.BGSprite{Width: sp.Width, Height: sp.Height, AxisX: sp.AxisX, AxisY: sp.AxisY}
	}
	return nil
}

// Layer is one layer a preview draws at a tick: the element, the sprite to take
// from the sheet, where and how to draw it.
type Layer struct {
	// Index is the element's index in the stage.
	Index int `json:"index"`
	// Group and Image name the sprite of the sheet. Placeholder is true when
	// the sheet's table does not have it: draw a 32 by 32 box in Placement.
	Group       int               `json:"group"`
	Image       int               `json:"image"`
	Placeholder bool              `json:"placeholder"`
	Placement   stage.BGPlacement `json:"placement"`
	Blend       stage.BGBlend     `json:"blend"`
}

// shownLayer is what an element shows at the tick, before it is placed.
type shownLayer struct {
	shows bool
	ref   stage.SpriteRef
	frame stage.BGAnimFrame
	blend stage.BGBlend
}

// placeholderSize is the side of the box drawn for a sprite the table lacks.
const placeholderSize = 32

// Draw gives every layer a preview draws at tick for the camera, back to
// front, with the sprite, the placement and the blend. The sprite and the
// blend are the ones the game takes (ResolveAnimationFrame as ResolveBGAnimFrame,
// ResolveBGBlend, on the element's own action: an anim element whose action the
// stage lacks, or whose frame is blank, shows nothing, as do a blank sprite and
// a layer the controllers hide or disable). The result is valid until the next
// Draw on the same handle.
func (r *Registry) Draw(handle, tick int, cam stage.BGCamera, view stage.BGView) ([]Layer, error) {
	o, ok := r.opened[handle]
	if !ok {
		return nil, unknownHandle(handle)
	}
	states := o.sim.StateAt(tick)
	n := len(o.stage.Elements)
	o.sprites = append(o.sprites[:0], make([]stage.BGSprite, n)...)
	o.shown = append(o.shown[:0], make([]shownLayer, n)...)
	for _, i := range o.order {
		o.shown[i] = o.show(o.stage.Elements[i], states[i])
		if o.shown[i].shows {
			o.sprites[i] = o.spriteOf(o.shown[i])
		}
	}
	o.placed = stage.PlaceBGElements(&o.stage, states, o.sprites, cam, view, o.placed)
	o.layers = o.layers[:0]
	for _, i := range o.order {
		if !o.shown[i].shows || !o.placed[i].Drawn {
			continue
		}
		_, known := o.sheet[o.shown[i].ref]
		o.layers = append(o.layers, Layer{
			Index: i, Group: o.shown[i].ref.Group, Image: o.shown[i].ref.Image, Placeholder: !known,
			Placement: o.placed[i], Blend: o.shown[i].blend,
		})
	}
	return o.layers, nil
}

// show is the sprite and blend of element e in state st.
func (o *openedStage) show(e stage.BGElement, st stage.BGLayerState) shownLayer {
	var anim stage.BGAnimation
	shown := shownLayer{ref: e.Sprite}
	if _, declared := o.stage.Animations[st.AnimAction]; declared && st.AnimAction >= 0 {
		// An anim controller gives any element an action of the stage
		// (Ikemen GO changeAnim, stage.go:536-550 @ 54d4148a).
		e.Type, e.ActionNumber = stage.BGElementAnim, st.AnimAction
	}
	if e.Type == stage.BGElementAnim {
		found := false
		anim, found = o.stage.Animations[e.ActionNumber]
		if !found {
			return shownLayer{}
		}
		shown.frame = stage.ResolveBGAnimFrame(anim, st.AnimElapsed)
		shown.ref = shown.frame.Sprite
	}
	shown.shows = !shown.ref.IsBlank()
	shown.blend = stage.ResolveBGBlend(e, anim, st.AnimElapsed)
	return shown
}

// spriteOf is what PlaceBGElements is told about a layer: the sprite's size and
// axis from the table, with the frame's offset and flips, or the placeholder box.
func (o *openedStage) spriteOf(shown shownLayer) stage.BGSprite {
	sprite, known := o.sheet[shown.ref.Wrapped()]
	if !known {
		return stage.BGSprite{Width: placeholderSize, Height: placeholderSize, AxisX: placeholderSize / 2, AxisY: placeholderSize / 2}
	}
	sprite.OffsetX, sprite.OffsetY = shown.frame.OffsetX, shown.frame.OffsetY
	sprite.FlipH, sprite.FlipV = shown.frame.FlipH, shown.frame.FlipV
	return sprite
}
