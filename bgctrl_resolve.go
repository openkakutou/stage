package stage

import "math"

// BGLayerState is one BG element's controller-driven state at a tick, as
// returned by ResolveBGCtrlState.
type BGLayerState struct {
	// Name is the element's section name (BGElement.Name).
	Name string `json:"name"`
	// Visible is false once a "visible" controller with value 0 is in
	// effect; true by default.
	Visible bool `json:"visible"`
	// Enabled is false once an "enabled" controller with value 0 is in
	// effect; true by default.
	Enabled bool `json:"enabled"`
	// OffsetX and OffsetY are the position offset added to the element's
	// start position by posset/posadd/velset/veladd, plus the current sine
	// offset of a sinx (X) / siny (Y) controller, as Ikemen GO's
	// offset = pos + sinoffset (stage.go:67-69); 0 by default.
	OffsetX float64 `json:"offsetX"`
	OffsetY float64 `json:"offsetY"`
	// AnimAction is the action number set by an "anim" controller, or -1
	// when no controller overrides the element's own action.
	AnimAction int `json:"animAction"`
	// AnimElapsed is the number of ticks the element's animation has played:
	// since tick 0, or since an "anim" controller last restarted it (it does
	// so on every tick it is in effect). It stands still while the element is
	// disabled, as Ikemen GO steps the animation only for an enabled element
	// (stage.go:2085-2092 @ 54d4148a). Pass it, with AnimAction's animation,
	// to ResolveBGFrame.
	AnimElapsed int `json:"animElapsed"`
}

// maxBGCtrlTick is the last tick a simulation runs to; a later tick gets the
// state of this one. About 1.2 hours at 60 ticks a second: far past any
// match, and what keeps a huge tick from hanging the caller (under a second of
// simulation, 3.5 s measured at 1 << 20 under a load of 17, on a stage of 92
// elements and 100 controllers).
const maxBGCtrlTick = 1 << 18

// ResolveBGCtrlState resolves, for every element of s (same order as
// s.Elements), the state its BGCtrl controllers put it in at tick: it runs a
// BGCtrlSimulation from tick 0 up to tick, so its cost grows with tick. A
// caller that resolves successive ticks keeps one BGCtrlSimulation instead.
// Pure and total: it never errors or panics.
func ResolveBGCtrlState(s Stage, tick int) []BGLayerState {
	return NewBGCtrlSimulation(s).StateAt(tick)
}

// BGCtrlSimulation plays a stage's background controllers one tick after the
// other, as Ikemen GO does (Stage.bgCtrlAction then bgAction.action every
// tick, stage.go:1829-1850, 2034-2093 @ 54d4148a), and gives the state at any
// tick. Rules (see decisions 012, 014 and 016):
//
//   - Every tick, each controller in file order (groups in file order) whose
//     window is active runs on the elements it targets, then each element
//     moves: its position adds its velocity and its sine time advances.
//     Nothing is undone after a window and nothing is rebuilt when a group's
//     loop wraps, so a state carries over: posadd and veladd add on every
//     active tick, and the latest controller to run decides an attribute.
//   - A controller targets an element as decided in ctrlTargets: its own
//     CtrlIDs when non-empty, else its group's; empty or exactly [-1] means
//     every element, otherwise the elements whose ID is in the list.
//   - A controller is active on ticks start <= tick <= end (end inclusive,
//     equal to start when omitted) of its "time" list "start,end,loop" (kept
//     raw in Params), repeated every loop ticks from start, loop being the
//     third field else the group's looptime. A loop of 0 (explicit "looptime =
//     0", or 0 as the third field) disables the controller; no loop at all
//     means a single window.
//   - An element starts with its own "velocity" and "sin.x"/"sin.y". A velset
//     controller replaces the velocity, a veladd adds to it, a sinx or siny
//     replaces the sine of its axis. A posset, posadd, velset or veladd
//     that gives only x or only y changes only that axis (stage.go:1903-1910).
//   - The state at tick T is what Ikemen GO draws once its stage has run the
//     tick T, the first being 0 (Stage.action, src/stage.go:1812-1866 @ v1.0.0):
//     the controllers of tick T are applied, the velocity has moved the position
//     T+1 times, and the sine and the animation are read before the tick counts
//     them (src/stage.go:55-72, src/anim.go:784-812). An animation started at
//     tick T has AnimElapsed 0 at T.
//   - Handled types: visible, enabled (also spelled "enable", as the vendored
//     fixture does), posset, posadd, velset, veladd, anim, sinx, siny (see
//     sineFromCtrl). A blank or missing value reads as 0, as in Ikemen GO
//     (stage.go:1031-1032, 1860-1877 @ 54d4148a). Anything else is ignored.
//
// shortcut: an anim controller whose action the stage does not declare still
// restarts the animation here, where Ikemen GO changes nothing (changeAnim,
// stage.go:536-541), and a controller's own positionlink, which moves the whole
// stage, is not read. Upgrade if a real
// stage needs either.
//
// A simulation costs one pass over the controllers and the elements per tick
// it advances; StateAt on a later tick continues from where it stood, and on
// an earlier tick starts again from tick 0.
type BGCtrlSimulation struct {
	initial  []bgElementRun
	ctrls    []bgCtrlRun
	elements []bgElementRun
	names    []string
	// links holds the element each one follows (BGElement.PositionLink), -1 for
	// none.
	links []int
	hires bool
	// tick is the next one to run: the elements are in the state of the one before.
	tick int
}

// bgElementRun is what the controllers and the movement change in one
// element, Ikemen GO's backGround fields and bgAction (stage.go:30-70).
type bgElementRun struct {
	visible, enabled bool
	animAction       int
	animElapsed      int
	pos, vel         [2]float64
	radius           [2]float64
	sineLoop         [2]int
	sineTime         [2]int
	// What the tick shows: the place once moved, the rest read before it advances the times.
	shownPos     [2]float64
	shownSine    [2]float64
	shownElapsed int
}

// bgCtrlRun is one controller read once: its window, its targets and its
// values.
type bgCtrlRun struct {
	// id is the controller's "sctrlid", by which a character changes it.
	id      int
	typ     string
	window  ctrlWindow
	targets []int
	value   int
	axis    [2]float64
	hasAxis [2]bool
	// sineValue are the whole numbers of a sinx or siny "value", from which sine is made.
	sineValue [3]int
	sine      sineWave
}

// NewBGCtrlSimulation prepares the simulation of s, at tick 0. It keeps no
// reference to s.
func NewBGCtrlSimulation(s Stage) *BGCtrlSimulation {
	sim := &BGCtrlSimulation{names: make([]string, len(s.Elements)), hires: s.BGdef.Hires}
	for i, el := range s.Elements {
		sim.names[i] = el.Name
		sim.links = append(sim.links, linkOf(s.Elements, i))
		sim.initial = append(sim.initial, newElementRun(linkedElement(s.Elements, i)))
	}
	for _, g := range s.BGCtrlDefs {
		for _, c := range g.Controllers {
			sim.ctrls = append(sim.ctrls, newCtrlRun(s.Elements, g, c))
		}
	}
	sim.elements = make([]bgElementRun, len(sim.initial))
	sim.rewind()
	return sim
}

// rewind puts the simulation back at tick 0.
func (sim *BGCtrlSimulation) rewind() {
	copy(sim.elements, sim.initial)
	sim.tick = 0
}

// StateAt returns the state of every element at tick, in element order. A
// negative tick counts as 0 and a tick past maxBGCtrlTick as maxBGCtrlTick.
func (sim *BGCtrlSimulation) StateAt(tick int) []BGLayerState {
	return sim.StateInto(nil, tick)
}

// StateInto is StateAt writing into out, resized to the number of elements: a
// caller that passes the previous result back allocates nothing.
func (sim *BGCtrlSimulation) StateInto(out []BGLayerState, tick int) []BGLayerState {
	tick = min(max(tick, 0), maxBGCtrlTick)
	if tick+1 < sim.tick {
		sim.rewind()
	}
	for sim.tick <= tick {
		sim.step()
	}
	return sim.states(out)
}

// states writes what every element shows into out, resized to their number.
func (sim *BGCtrlSimulation) states(out []BGLayerState) []BGLayerState {
	if out == nil || cap(out) < len(sim.elements) {
		out = make([]BGLayerState, len(sim.elements))
	}
	out = out[:len(sim.elements)]
	for i := range sim.elements {
		out[i] = sim.elements[i].state(sim.names[i])
		if sim.links[i] >= 0 {
			sim.followSine(&out[i], &sim.elements[sim.links[i]])
		}
	}
	return out
}

// followSine adds to a linked element's offset the sine of the element it
// follows, halved for a hires stage (src/stage.go:2080-2095 @ 54d4148a). What
// the controllers move the followed element by does not carry over.
func (sim *BGCtrlSimulation) followSine(state *BGLayerState, followed *bgElementRun) {
	scale := 1.0
	if sim.hires {
		scale = 0.5
	}
	state.OffsetX = finite(state.OffsetX + followed.shownSine[axisX]*scale)
	state.OffsetY = finite(state.OffsetY + followed.shownSine[axisY]*scale)
}

// step runs one tick: the controllers, then the movement of every element.
func (sim *BGCtrlSimulation) step() {
	sim.runControllers(sim.tick)
	for i := range sim.elements {
		sim.elements[i].move()
	}
	sim.tick++
}

// runControllers applies, in order, the controllers active at tick to the
// elements they target.
func (sim *BGCtrlSimulation) runControllers(tick int) {
	for i := range sim.ctrls {
		c := &sim.ctrls[i]
		if !c.window.activeAt(tick) {
			continue
		}
		for _, target := range c.targets {
			sim.elements[target].apply(c)
		}
	}
}

// newElementRun is an element's state before the first tick: its own
// velocity, and its own sine from "sin.x" and "sin.y" (stage.go:480-505), the
// start time being the phase in degrees as a fraction of the loop.
func newElementRun(el BGElement) bgElementRun {
	run := bgElementRun{visible: true, enabled: true, animAction: -1}
	run.vel = [2]float64{el.VelocityX, el.VelocityY}
	for axis, sine := range []*BGSine{el.SinX, el.SinY} {
		if sine == nil || sine.LoopTime <= 0 {
			continue
		}
		start := int(float32(sine.Phase)*float32(sine.LoopTime)/360) % sine.LoopTime
		if start < 0 {
			start += sine.LoopTime
		}
		run.radius[axis] = sine.Radius
		run.sineLoop[axis] = sine.LoopTime
		run.sineTime[axis] = start
	}
	return run
}

// newCtrlRun reads controller c of group g once, with the indexes of the
// elements it targets.
func newCtrlRun(elements []BGElement, g BGCtrlDef, c BGCtrl) bgCtrlRun {
	run := bgCtrlRun{id: ctrlParamInt(c, "sctrlid"), typ: c.Type, window: bgCtrlWindow(c, g.loopTime())}
	for i, el := range elements {
		if ctrlTargets(g, c, el.ID) {
			run.targets = append(run.targets, i)
		}
	}
	switch c.Type {
	case "visible", "enabled", "enable", "anim":
		run.value = ctrlParamInt(c, "value")
	case "posset", "posadd", "velset", "veladd":
		run.axis[axisX], run.hasAxis[axisX] = ctrlParamAxis(c, "x")
		run.axis[axisY], run.hasAxis[axisY] = ctrlParamAxis(c, "y")
	case "sinx", "siny":
		run.sine, run.sineValue = sineFromCtrl(c)
	}
	return run
}

// apply runs controller c on the element.
func (e *bgElementRun) apply(c *bgCtrlRun) {
	switch c.typ {
	case "visible":
		e.visible = c.value != 0
	case "enabled", "enable":
		e.enabled = c.value != 0
	case "anim":
		e.animAction = c.value
		e.animElapsed = 0
	case "posset":
		e.eachAxis(c, func(axis int, v float64) { e.pos[axis] = v })
	case "posadd":
		e.eachAxis(c, func(axis int, v float64) { e.pos[axis] += v })
	case "velset":
		e.eachAxis(c, func(axis int, v float64) { e.vel[axis] = v })
	case "veladd":
		e.eachAxis(c, func(axis int, v float64) { e.vel[axis] += v })
	case "sinx":
		e.setSine(axisX, c.sine)
	case "siny":
		e.setSine(axisY, c.sine)
	}
}

// eachAxis calls set for each axis the controller gives a value for.
func (e *bgElementRun) eachAxis(c *bgCtrlRun, set func(axis int, v float64)) {
	for axis := range c.axis {
		if c.hasAxis[axis] {
			set(axis, c.axis[axis])
		}
	}
}

// setSine replaces the sine of an axis with the controller's.
func (e *bgElementRun) setSine(axis int, w sineWave) {
	e.radius[axis] = w.amp
	e.sineLoop[axis] = w.period
	e.sineTime[axis] = w.start
}

// move is bgAction.action (stage.go:56-70) and the animation step of an
// enabled element (stage.go:2085-2092): the position adds the velocity, and
// the sine time and the animation advance only while the element is enabled,
// once what the tick shows of them is read.
func (e *bgElementRun) move() {
	e.shownElapsed = e.animElapsed
	for axis := range e.pos {
		e.pos[axis] += e.vel[axis]
		e.shownPos[axis] = e.pos[axis]
		e.shownSine[axis] = e.sine(axis)
		if e.sineLoop[axis] > 0 && e.enabled {
			e.sineTime[axis]++
			if e.sineTime[axis] >= e.sineLoop[axis] {
				e.sineTime[axis] = 0
			}
		}
	}
	if e.enabled {
		e.animElapsed++
	}
}

// sine is the sine movement of the element on one axis, 0 without one.
func (e *bgElementRun) sine(axis int) float64 {
	if e.sineLoop[axis] <= 0 {
		return 0
	}
	return e.radius[axis] * math.Sin(2*math.Pi*float64(e.sineTime[axis])/float64(e.sineLoop[axis]))
}

// offset is the position plus the sine the tick shows, on one axis.
func (e *bgElementRun) offset(axis int) float64 {
	return finite(e.shownPos[axis] + e.shownSine[axis])
}

// state is the element's BGLayerState.
func (e *bgElementRun) state(name string) BGLayerState {
	return BGLayerState{
		Name: name, Visible: e.visible, Enabled: e.enabled,
		OffsetX: e.offset(axisX), OffsetY: e.offset(axisY),
		AnimAction: e.animAction, AnimElapsed: e.shownElapsed,
	}
}

// finite clamps an overflowed offset to ±MaxFloat64 (NaN to 0), so the result
// always survives JSON encoding.
func finite(v float64) float64 {
	switch {
	case math.IsNaN(v):
		return 0
	case math.IsInf(v, 1):
		return math.MaxFloat64
	case math.IsInf(v, -1):
		return -math.MaxFloat64
	}
	return v
}

// ctrlTargets is the one targeting rule (Ikemen GO stage.go:1687-1720 and
// getBg, stage.go:1776-1785): the ids are the controller's own CtrlIDs when
// non-empty, else its group's. An empty list, or exactly [-1], targets every
// element; otherwise only the elements whose ID is in the list. Negative ids
// match nothing (getBg), and an element without an "id" has ID 0, so an
// explicit 0 targets those elements (this replaces decision 012's "0 = all").
// A controller before any "[BGCtrlDef]" has no group to take ids from: without
// its own it targets nothing.
func ctrlTargets(g BGCtrlDef, c BGCtrl, elemID int) bool {
	ids := c.CtrlIDs
	if len(ids) == 0 {
		ids = g.CtrlIDs
	}
	if len(ids) == 0 && g.NoHeader {
		return false
	}
	if len(ids) == 0 || (len(ids) == 1 && ids[0] == -1) {
		return true
	}
	for _, id := range ids {
		if id >= 0 && id == elemID {
			return true
		}
	}
	return false
}

// ctrlWindow is a controller's activity window on the raw tick, as Ikemen GO
// reads the "time" list "start, end, loop" (stage.go:971, 1701, 1704 @
// 54d4148a): active on start <= tick and (tick-start) % loop <= end-start
// (stage.go:1844); without a loop, on start <= tick <= end. loop is the third
// field, else the group's looptime, -1 when it has none; 0 never fires.
type ctrlWindow struct {
	start, end, loop int
}

// loopTime is the group's looptime as Ikemen GO holds it: -1 without the
// key, 0 for an explicit 0.
func (g BGCtrlDef) loopTime() int {
	if g.LoopTime == 0 && !g.ZeroLoopTime {
		return -1
	}
	return g.LoopTime
}

// bgCtrlWindow reads c's timing: the start and end default to the single
// Time (or the leading number of a "time" list) and the loop to groupLoop
// (stage.go:969-971, 1701, 1704 @ 54d4148a); a non-empty "time" list
// overrides them field by field, as readI32ForStage leaves a value alone for
// an empty field (common.go:1159-1161). The end is clamped to a positive loop
// (stage.go:1836-1837).
func bgCtrlWindow(c BGCtrl, groupLoop int) ctrlWindow {
	w := ctrlWindow{start: c.Time, end: c.Time, loop: groupLoop}
	list := ctrlParam(c, "time")
	readInts(list, &w.start)
	w.end = w.start
	readIntsForStage(list, &w.start, &w.end, &w.loop)
	return w.clamped()
}

// clamped is the window with its end within a positive loop.
func (w ctrlWindow) clamped() ctrlWindow {
	if w.loop > 0 && w.end > w.loop {
		w.end = w.loop
	}
	return w
}

// activeAt reports whether the controller runs at tick: never with a
// negative start, or a start at or after a loop of 0 or more (stage.go:1832).
func (w ctrlWindow) activeAt(tick int) bool {
	if w.start < 0 || (w.loop >= 0 && w.start >= w.loop) || tick < w.start {
		return false
	}
	if w.loop > 0 {
		return (tick-w.start)%w.loop <= w.end-w.start
	}
	return tick <= w.end
}

// ctrlParam returns the value of the first entry of c's Params named key,
// even when it is blank: Ikemen GO keeps the first occurrence of a key and
// reads nothing from an empty one (common.go:1085-1088 @ 54d4148a).
func ctrlParam(c BGCtrl, key string) string {
	for _, p := range c.Params {
		if p.Key == key {
			return p.Value
		}
	}
	return ""
}

// ctrlParamInt reads key's value as readI32ForStage reads its first piece
// (stage.go:1032 @ 54d4148a); 0 when it is absent or blank.
func ctrlParamInt(c BGCtrl, key string) int {
	var n int
	readIntsForStage(ctrlParam(c, key), &n)
	return n
}

// ctrlParamAxis reads key's value as readF32ForStage reads x and y of a
// posset, posadd, velset or veladd (stage.go:1005-1007, common.go:1192-1209);
// ok is false when it gives no number (absent or blank), and the axis is then
// left alone (xEnable, yEnable).
func ctrlParamAxis(c BGCtrl, key string) (v float64, ok bool) {
	v = math.NaN()
	readFloatsForStage(ctrlParam(c, key), &v)
	return v, !math.IsNaN(v)
}

// Axes of an offset: sinx moves X, siny moves Y.
const (
	axisX = 0
	axisY = 1
)

// sineWave is the sine a sinx/siny controller gives one axis (stage.go:
// 1971-1991 BT_SinX/BT_SinY): the controller sets the radius, the loop and
// the sine time to start, and the element's movement then computes
// amp*sin(2*pi*time/period) and advances the time modulo the period.
type sineWave struct {
	amp    float64
	period int
	start  int
}

// sineFromCtrl reads a sinx/siny "value = amplitude, period, timeoffset"
// (stage.go:1031-1033, 1971-1991). The amplitude is a float, the period and
// time offset are leniently read integers; the period is forced to 0 when the
// integer part of the amplitude is 0. The start time is the fractional part
// of timeoffset/period times the period, shifted into [0, period).
func sineFromCtrl(c BGCtrl) (sineWave, [3]int) {
	var amp float64
	var v [3]int
	value := ctrlParam(c, "value")
	readFloats(value, &amp)
	readIntsForStage(value, &v[0], &v[1], &v[2])
	return sineOf(amp, v), v
}

func sineOf(amp float64, v [3]int) sineWave {
	w := sineWave{amp: amp}
	if v[0] == 0 {
		return w
	}
	w.period = v[1]
	if w.period <= 0 {
		return w
	}
	phase := float32(v[2]) / float32(w.period)
	w.start = int((phase - float32(int32(phase))) * float32(w.period))
	if w.start < 0 {
		w.start += w.period
	}
	return w
}
