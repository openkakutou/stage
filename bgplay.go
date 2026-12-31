package stage

// BGPlay is a stage's background as a match plays it: it runs one tick after the other, starts again with a round, and
// the characters may change its elements and its controllers in between (Ikemen GO's ModifyStageBG and ModifyBGCtrl).
// A caller that only wants the state at some tick uses BGCtrlSimulation.
type BGPlay struct {
	// elements are the stage's, their links resolved: a change to one never moves those that followed it.
	elements []BGElement
	actions  map[int]BGAnimation
	sim      *BGCtrlSimulation
	states   []BGLayerState
}

// NewBGPlay starts the background of s, before its first tick. It never changes s.
func NewBGPlay(s Stage) *BGPlay {
	p := &BGPlay{actions: s.Animations, sim: NewBGCtrlSimulation(s), elements: make([]BGElement, len(s.Elements))}
	for i := range s.Elements {
		p.elements[i] = linkedElement(s.Elements, i)
		p.elements[i].PositionLink = false
	}
	return p
}

// Elements are the elements as the match has left them, in the stage's order. The caller must not change them.
func (p *BGPlay) Elements() []BGElement { return p.elements }

// Step runs one tick: the controllers, then the movement of every element.
func (p *BGPlay) Step() { p.sim.step() }

// States is what every element shows. The next call writes over the result.
func (p *BGPlay) States() []BGLayerState {
	p.states = p.sim.states(p.states)
	return p.states
}

// StartRound puts back what Ikemen GO does at the start of a round (Stage.reset and backGround.reset, v1.0.0,
// stage.go:479-498, 1954-1970): the time, the places, the velocities, the sines and what is shown. The action an
// element was given, and every change made to an element or a controller, stay for the match.
func (p *BGPlay) StartRound() {
	for i := range p.sim.elements {
		action := p.sim.elements[i].animAction
		p.sim.elements[i] = p.sim.initial[i]
		p.sim.elements[i].animAction = action
	}
	p.sim.tick = 0
}

// Select are the indexes of the elements of an id, any for a negative one. With an index of 0 or more it is only the
// one of that rank among them (getMultipleStageBg, v1.0.0, char.go:8273-8304).
func (p *BGPlay) Select(id, index int) []int {
	if index >= len(p.elements) {
		return nil
	}
	var selected []int
	for i := range p.elements {
		if id < 0 || p.elements[i].ID == id {
			selected = append(selected, i)
		}
	}
	if index < 0 {
		return selected
	}
	if index >= len(selected) {
		return nil
	}
	return selected[index : index+1]
}

// Pos and Vel are where element i has moved from its start, its sine left out, and its velocity, x then y.
func (p *BGPlay) Pos(i int) [2]float64 { return p.sim.elements[i].pos }
func (p *BGPlay) Vel(i int) [2]float64 { return p.sim.elements[i].vel }

// SetPos and SetVel change them on one axis, 0 for x and 1 for y. The element shows it from the next tick.
func (p *BGPlay) SetPos(i, axis int, v float64) { p.sim.elements[i].pos[axis] = v }
func (p *BGPlay) SetVel(i, axis int, v float64) { p.sim.elements[i].vel[axis] = v }

// Change calls set on element i. It is for what an element keeps from one round to the next: its start, delta, scale,
// layer, sprite and blend. Its action goes through SetAction.
func (p *BGPlay) Change(i int, set func(*BGElement)) { set(&p.elements[i]) }

// Action is the action element i plays: its own, or the last one it was given; -1 for none.
func (p *BGPlay) Action(i int) int {
	if given := p.sim.elements[i].animAction; given >= 0 {
		return given
	}
	if p.elements[i].NoAction {
		return -1
	}
	return p.elements[i].ActionNumber
}

// SetAction starts an action on an element of type anim, shown at once; nothing happens for another type. An action the
// stage does not have only takes the one it plays a tick further (v1.0.0, bytecode.go:15045-15054).
func (p *BGPlay) SetAction(i, action int) {
	if p.elements[i].Type != BGElementAnim {
		return
	}
	e := &p.sim.elements[i]
	if _, declared := p.actions[action]; !declared {
		e.shownElapsed = e.animElapsed
		e.animElapsed++
		return
	}
	e.animAction = action
	e.shownElapsed = 0
	e.animElapsed = 1
}

// BGCtrlChange is what ModifyBGCtrl writes in a controller; a nil field is left alone.
type BGCtrlChange struct {
	Start, End, Loop *int
	Value            [3]*int
	X, Y             *float64
}

// ChangeCtrls changes the controllers whose "sctrlid" is id, 0 for those that write none (v1.0.0, stage.go:897,
// 1985-2084).
func (p *BGPlay) ChangeCtrls(id int, change BGCtrlChange) {
	for i := range p.sim.ctrls {
		if p.sim.ctrls[i].id == id {
			p.sim.ctrls[i].change(change)
		}
	}
}

func (c *bgCtrlRun) change(change BGCtrlChange) {
	setGiven(&c.window.start, change.Start)
	setGiven(&c.window.end, change.End)
	setGiven(&c.window.loop, change.Loop)
	c.window = c.window.clamped()
	setGiven(&c.value, change.Value[0])
	for axis, given := range [2]*float64{change.X, change.Y} {
		if given != nil {
			c.axis[axis], c.hasAxis[axis] = *given, true
		}
	}
	if c.typ != "sinx" && c.typ != "siny" {
		return
	}
	for i, given := range change.Value {
		setGiven(&c.sineValue[i], given)
	}
	amplitude := c.sine.amp
	if change.X != nil {
		amplitude = *change.X
	}
	c.sine = sineOf(amplitude, c.sineValue)
}

func setGiven(field, given *int) {
	if given != nil {
		*field = *given
	}
}
