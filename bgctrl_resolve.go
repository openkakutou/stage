package stage

import (
	"math"
	"sort"
)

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
}

// ResolveBGCtrlState resolves, for every element of s (same order as
// s.Elements), the state its BGCtrl controllers put it in at tick. Pure and
// total: it never errors or panics. Rules (see decisions 012, 014 and 016):
//
//   - A negative tick counts as 0. Windows are evaluated on the raw tick; a
//     controller counts only once it has fired within the current group
//     period (tick mod LoopTime when LoopTime > 0).
//   - A controller targets an element as decided in ctrlTargets: its own
//     CtrlIDs when non-empty, else its group's; empty or exactly [-1] means
//     every element, otherwise the elements whose ID is in the list.
//   - A controller fires on ticks start <= tick <= end (end inclusive, equal
//     to start when omitted) of its "time" list "start,end,loop" (kept raw
//     in Params), repeated every loop ticks from start, loop being the
//     third field else the group's LoopTime (stage.go:1829-1850 @
//     54d4148a). Its effect stays after the window.
//   - Controllers that have fired are folded in chronological order of
//     their last firing tick, file order breaking ties, so the latest one
//     wins for an attribute. Groups are folded in file order.
//   - An element's own "velocity", "sin.x" and "sin.y" keys move it from the
//     first tick, under the controllers' effects (stage.go:40-61, 503-526).
//     shortcut: a velset or veladd controller does not replace the own
//     velocity: the two add up; no stage of the quick-versus collection has
//     both.
//   - Handled types: visible, enabled (also spelled "enable", as the vendored
//     fixture does), posset, posadd, velset, veladd, anim, sinx, siny (see
//     sineWave). A blank or missing value reads as 0, as in Ikemen GO
//     (stage.go:1031-1032, 1860-1877 @ 54d4148a). Anything else is ignored.
func ResolveBGCtrlState(s Stage, tick int) []BGLayerState {
	states := make([]BGLayerState, len(s.Elements))
	if tick < 0 {
		tick = 0
	}
	for i, el := range s.Elements {
		st := BGLayerState{Name: el.Name, Visible: true, Enabled: true, AnimAction: -1}
		// The element's own velocity and sine are there from the first tick.
		dx, dy := el.VelocityX*float64(tick), el.VelocityY*float64(tick)
		sines := ownSines(el, tick)
		for _, g := range s.BGCtrlDefs {
			eff := resolveGroup(&st, g, el.ID, tick)
			dx += eff.dx
			dy += eff.dy
			// The most recently fired wave wins across groups, file order
			// breaking same-tick ties (bgCtrlAction, stage.go:1829-1856).
			for axis, w := range eff.sines {
				if w.set && (!sines[axis].set || w.elapsed <= sines[axis].elapsed) {
					sines[axis] = w
				}
			}
		}
		// Velocity displacement and the sine ride on top of the folded base
		// position.
		st.OffsetX = finite(st.OffsetX + dx + sines[axisX].offset())
		st.OffsetY = finite(st.OffsetY + dy + sines[axisY].offset())
		states[i] = st
	}
	return states
}

// ownSines is the sine movement the element's own "sin.x" and "sin.y" give at
// the tick, which a controller's later sine replaces (stage.go:40-61, 504-526).
// The phase is in degrees, the start time the fraction of the loop it makes.
func ownSines(el BGElement, tick int) [2]sineWave {
	var waves [2]sineWave
	for axis, sine := range []*BGSine{el.SinX, el.SinY} {
		if sine == nil || sine.LoopTime <= 0 {
			continue
		}
		start := int(float32(sine.Phase)*float32(sine.LoopTime)/360) % sine.LoopTime
		if start < 0 {
			start += sine.LoopTime
		}
		waves[axis] = sineWave{set: true, amp: sine.Radius, period: sine.LoopTime, start: start, elapsed: tick}
	}
	return waves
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
func ctrlTargets(g BGCtrlDef, c BGCtrl, elemID int) bool {
	ids := c.CtrlIDs
	if len(ids) == 0 {
		ids = g.CtrlIDs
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

// groupEffect is what one group adds to an element beyond the base state:
// the velocity displacement and the sine waves in effect (set per axis).
type groupEffect struct {
	dx, dy float64
	sines  [2]sineWave
}

// resolveGroup folds the controllers of g that target an element into st at
// the tick and returns the group's remaining effect on the element.
func resolveGroup(st *BGLayerState, g BGCtrlDef, elemID, tick int) groupEffect {
	periodStart := groupPeriodStart(g.LoopTime, tick)
	var targeted []BGCtrl
	for _, c := range g.Controllers {
		if ctrlTargets(g, c, elemID) {
			targeted = append(targeted, c)
		}
	}
	all := timedCtrls(targeted, g.LoopTime)
	posStart := periodStart
	fired := firedAt(all, tick, periodStart)
	for _, f := range fired {
		applyBGCtrl(st, f.c)
		if f.c.Type == "posset" {
			posStart = f.lastFired
		}
	}
	var vel []timedCtrl
	for _, tc := range all {
		if tc.c.Type == "velset" || tc.c.Type == "veladd" {
			vel = append(vel, tc)
		}
	}
	// A posset restarts the position, so only the displacement since the
	// latest posset counts.
	dx, dy := velocityDisplacement(vel, posStart, tick, periodStart)
	return groupEffect{dx: dx, dy: dy, sines: latestSines(fired, tick)}
}

// groupPeriodStart is the first tick of the group's current loop period; a
// controller only counts as fired when it fired within that period. The
// period restarts what the group did, as the controllers' effects are
// re-applied after the loop (decision 012).
func groupPeriodStart(groupLoop, tick int) int {
	if groupLoop <= 0 {
		return 0
	}
	return tick - tick%groupLoop
}

// ctrlWindow is a controller's activity window on the raw tick, as Ikemen GO
// reads the "time" list "start, end, loop" (stage.go:971, 1701, 1704 @
// 54d4148a): active on start <= tick and (tick-start) % loop <= end-start
// (stage.go:1844); without a loop, on start <= tick <= end. loop is the third
// field, else the group's looptime; 0 means no loop.
type ctrlWindow struct {
	start, end, loop int
}

// timedCtrl is a controller with its parsed window. lastFired is filled by
// firedAt: the tick the controller last fired.
type timedCtrl struct {
	c         BGCtrl
	w         ctrlWindow
	lastFired int
}

// timedCtrls pairs each controller with its window.
func timedCtrls(ctrls []BGCtrl, groupLoop int) []timedCtrl {
	out := make([]timedCtrl, len(ctrls))
	for i, c := range ctrls {
		out[i] = timedCtrl{c: c, w: bgCtrlWindow(c, groupLoop)}
	}
	return out
}

// firedAt returns the controllers that have fired within the group period
// starting at periodStart, by the tick, each with lastFired set to when it last
// fired, ordered oldest first (input order breaks ties). An effect stays
// after the window ends because Ikemen GO writes state and never undoes it
// (stage.go:1829-1850 @ 54d4148a).
func firedAt(tcs []timedCtrl, tick, periodStart int) []timedCtrl {
	var out []timedCtrl
	for _, tc := range tcs {
		last, ok := tc.w.lastFire(tick)
		if ok && last >= periodStart {
			tc.lastFired = last
			out = append(out, tc)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].lastFired < out[j].lastFired })
	return out
}

// bgCtrlWindow reads c's timing: the start and end default to the single
// Time (or the leading number of a "time" list) and the loop to groupLoop
// (stage.go:969-971, 1701, 1704 @ 54d4148a); a non-empty "time" list
// overrides them field by field, as readI32ForStage leaves a value alone for
// an empty field (common.go:1159-1161). The end is clamped to the loop
// (stage.go:1836-1837).
func bgCtrlWindow(c BGCtrl, groupLoop int) ctrlWindow {
	w := ctrlWindow{start: c.Time, end: c.Time}
	if groupLoop > 0 {
		w.loop = groupLoop
	}
	list := ctrlParam(c, "time")
	readInts(list, &w.start)
	w.end = w.start
	readIntsForStage(list, &w.start, &w.end, &w.loop)
	if w.loop > 0 && w.end > w.loop {
		w.end = w.loop
	}
	return w
}

// lastFire is the latest tick, at most tick, where the window is active, or
// ok false when it never fires by then: a negative start, a start at or after
// the loop, or an end before the start never fire (stage.go:1832, 1844).
func (w ctrlWindow) lastFire(tick int) (last int, ok bool) {
	if w.start < 0 || w.end < w.start || tick < w.start {
		return 0, false
	}
	if w.loop <= 0 {
		return min(tick, w.end), true
	}
	if w.start >= w.loop {
		return 0, false
	}
	length := w.end - w.start
	since := tick - w.start
	if since%w.loop <= length {
		return tick, true
	}
	return tick - since%w.loop + length, true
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

// ctrlParamFloat reads key's value as a float (ReadF32); 0 when it is absent
// or blank.
func ctrlParamFloat(c BGCtrl, key string) float64 {
	var f float64
	readFloats(ctrlParam(c, key), &f)
	return f
}

// ctrlParamInt reads key's value as readI32ForStage reads its first piece
// (stage.go:1032 @ 54d4148a); 0 when it is absent or blank.
func ctrlParamInt(c BGCtrl, key string) int {
	var n int
	readIntsForStage(ctrlParam(c, key), &n)
	return n
}

// applyBGCtrl folds controller c, known to be in effect, into st. Types
// without a base-state effect (velset, veladd, unknown) are ignored.
func applyBGCtrl(st *BGLayerState, c BGCtrl) {
	switch c.Type {
	case "visible":
		st.Visible = ctrlParamInt(c, "value") != 0
	case "enabled", "enable":
		st.Enabled = ctrlParamInt(c, "value") != 0
	case "anim":
		st.AnimAction = ctrlParamInt(c, "value")
	case "posset":
		x := ctrlParamFloat(c, "x")
		y := ctrlParamFloat(c, "y")
		st.OffsetX, st.OffsetY = x, y
	case "posadd":
		x := ctrlParamFloat(c, "x")
		y := ctrlParamFloat(c, "y")
		st.OffsetX += x
		st.OffsetY += y
	}
}

// velocityDisplacement integrates the velset/veladd controllers vel of one
// group over the ticks from..tick-1: the sum over u of the velocity at tick
// u, itself folded from the controllers fired by u in chronological order
// (velset replaces, veladd adds). It is computed in closed form per
// constant-velocity segment. from and tick lie in the group period starting
// at periodStart.
// shortcut: segment count grows with tick/loop for a looped velocity time
// list, upgrade to a period reduction if huge ticks without a group
// looptime matter.
func velocityDisplacement(vel []timedCtrl, from, tick, periodStart int) (dx, dy float64) {
	bounds := velBoundaries(vel, from, tick)
	for i := 0; i+1 < len(bounds); i++ {
		vx, vy := velocityAt(vel, bounds[i], periodStart)
		n := float64(bounds[i+1] - bounds[i])
		dx += vx * n
		dy += vy * n
	}
	return dx, dy
}

// velBoundaries returns the sorted ticks in [from, t] where the velocity can
// change: from, t, and every window start and window end + 1 (the end is
// inclusive) strictly between them, for each loop period of the window.
func velBoundaries(vel []timedCtrl, from, t int) []int {
	if from >= t {
		return nil
	}
	set := map[int]bool{from: true, t: true}
	add := func(p int) {
		if p > from && p < t {
			set[p] = true
		}
	}
	for _, v := range vel {
		w := v.w
		if w.start < 0 || w.end < w.start {
			continue
		}
		if w.loop <= 0 {
			add(w.start)
			add(w.end + 1)
			continue
		}
		first := 0
		if from > w.start {
			first = (from - w.start) / w.loop
		}
		for k := first; w.start+k*w.loop < t; k++ {
			add(w.start + k*w.loop)
			add(w.end + k*w.loop + 1)
		}
	}
	bounds := make([]int, 0, len(set))
	for p := range set {
		bounds = append(bounds, p)
	}
	sort.Ints(bounds)
	return bounds
}

// velocityAt folds the velocity controllers fired by tick u within the group
// period starting at periodStart.
func velocityAt(vel []timedCtrl, u, periodStart int) (vx, vy float64) {
	for _, f := range firedAt(vel, u, periodStart) {
		x := ctrlParamFloat(f.c, "x")
		y := ctrlParamFloat(f.c, "y")
		if f.c.Type == "velset" {
			vx, vy = x, y
		} else {
			vx += x
			vy += y
		}
	}
	return vx, vy
}

// Axes of a sine wave: sinx moves X, siny moves Y.
const (
	axisX = 0
	axisY = 1
)

// sineWave is the sine offset a sinx/siny controller gives one axis of an
// element, following Ikemen GO (stage.go:40-70 bgAction.action, 1971-1991
// BT_SinX/BT_SinY): the controller sets sintime to start and the element's
// next action computes amp*sin(2*pi*sintime/period), then increments
// sintime modulo the period. elapsed counts the ticks since the last tick
// the controller was active, so sintime = (start + elapsed) mod period.
// shortcut: Ikemen GO freezes sintime while the element is disabled
// (bga.action(b.enabled)); not modelled, upgrade if a stage disables an
// element mid-sine. positionlink is not modelled either.
type sineWave struct {
	set     bool
	amp     float64
	period  int
	start   int
	elapsed int
}

// offset is the wave's value; 0 for an unset wave or a period <= 0.
func (w sineWave) offset() float64 {
	if !w.set || w.period <= 0 {
		return 0
	}
	sintime := (w.start + w.elapsed) % w.period
	return w.amp * math.Sin(2*math.Pi*float64(sintime)/float64(w.period))
}

// latestSines returns, per axis (axisX = sinx, axisY = siny), the wave of the
// controller that fired last: fired is firedAt's result, oldest first, so a
// later entry replaces an earlier one on the same axis.
func latestSines(fired []timedCtrl, tick int) [2]sineWave {
	var waves [2]sineWave
	for _, f := range fired {
		switch f.c.Type {
		case "sinx":
			waves[axisX] = sineFromCtrl(f.c, tick-f.lastFired)
		case "siny":
			waves[axisY] = sineFromCtrl(f.c, tick-f.lastFired)
		}
	}
	return waves
}

// sineFromCtrl reads a sinx/siny "value = amplitude, period, timeoffset"
// (stage.go:1031-1033, 1971-1991). The amplitude is a float, the period and
// time offset are leniently read integers; the period is forced to 0 when the
// integer part of the amplitude is 0. The start time is the fractional part
// of timeoffset/period times the period, shifted into [0, period).
func sineFromCtrl(c BGCtrl, elapsed int) sineWave {
	var amp float64
	var v [3]int
	value := ctrlParam(c, "value")
	readFloats(value, &amp)
	readIntsForStage(value, &v[0], &v[1], &v[2])
	w := sineWave{set: true, elapsed: elapsed, amp: amp}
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
