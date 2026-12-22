// Package placer holds the stages a web page has opened, so that placing the
// layers of one at a tick does not need the stage sent again. It lives
// outside the js-tagged glue so that `go test` can exercise it.
package placer

import (
	"fmt"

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
	r.opened[handle] = &openedStage{stage: s, sim: stage.NewBGCtrlSimulation(s)}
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
