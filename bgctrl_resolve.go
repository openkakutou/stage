package stage

import (
	"math"
	"sort"
	"strconv"
	"strings"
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
// total: it never errors or panics. Rules (see decisions 012 and 014):
//
//   - Group tick t = tick mod LoopTime when LoopTime > 0, else tick; a
//     negative tick counts as 0.
//   - A controller targets an element as decided in ctrlTargets: its own
//     CtrlIDs when non-empty, else its group's; empty or exactly [-1] means
//     every element, otherwise the elements whose ID is in the list.
//   - A single "time" T is in effect once t >= T. A "time" list
//     "start,end,loop" (kept raw in Params) is in effect while
//     start <= t' < end, t' = t mod loop when loop > 0; an omitted end means
//     "no end".
//   - Controllers in effect are folded in chronological order of when they
//     last fired (window start, shifted to the current loop period), file
//     order breaking ties, so the latest one wins for an attribute. Groups
//     are folded in file order.
//   - Handled types: visible, enabled (also spelled "enable", as the vendored
//     fixture does), posset, posadd, velset, veladd, anim, sinx, siny (see
//     sineWave). Anything else, or an unparsable value, is ignored.
func ResolveBGCtrlState(s Stage, tick int) []BGLayerState {
	states := make([]BGLayerState, len(s.Elements))
	if tick < 0 {
		tick = 0
	}
	for i, el := range s.Elements {
		st := BGLayerState{Name: el.Name, Visible: true, Enabled: true, AnimAction: -1}
		var dx, dy float64
		var sines [2]sineWave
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
	t := tick
	if g.LoopTime > 0 {
		t = tick % g.LoopTime
	}
	var targeted []BGCtrl
	for _, c := range g.Controllers {
		if ctrlTargets(g, c, elemID) {
			targeted = append(targeted, c)
		}
	}
	all := timedCtrls(targeted)
	posStart := 0
	for _, f := range firedAt(all, t) {
		applyBGCtrl(st, f.c)
		if f.c.Type == "posset" {
			posStart = f.start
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
	dx, dy := velocityDisplacement(vel, posStart, t)
	return groupEffect{dx: dx, dy: dy, sines: latestSines(all, t)}
}

// ctrlWindow is a controller's activity window on the group tick: in effect
// while start <= t' < end (end < 0 = no end), t' = t mod loop when loop > 0.
type ctrlWindow struct {
	start, end, loop int
}

// timedCtrl is a controller with its parsed window. start is filled by
// firedAt: the tick the controller last fired.
type timedCtrl struct {
	c     BGCtrl
	w     ctrlWindow
	start int
}

// timedCtrls pairs each controller with its window, dropping those whose
// "time" list is unparsable.
func timedCtrls(ctrls []BGCtrl) []timedCtrl {
	var out []timedCtrl
	for _, c := range ctrls {
		if w, ok := bgCtrlWindow(c); ok {
			out = append(out, timedCtrl{c: c, w: w})
		}
	}
	return out
}

// firedAt returns the controllers in effect at tick t, each with start set
// to when it last fired, ordered oldest first (input order breaks ties).
func firedAt(tcs []timedCtrl, t int) []timedCtrl {
	var out []timedCtrl
	for _, tc := range tcs {
		if tc.w.activeAt(t) {
			tc.start = tc.w.lastStart(t)
			out = append(out, tc)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].start < out[j].start })
	return out
}

// bgCtrlWindow reads c's timing: the raw "time" list from Params when
// present, else the single Time. ok is false when the list is unparsable.
func bgCtrlWindow(c BGCtrl) (w ctrlWindow, ok bool) {
	w = ctrlWindow{start: c.Time, end: -1}
	for _, p := range c.Params {
		if p.Key != "time" {
			continue
		}
		parts := strings.Split(p.Value, ",")
		start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return w, false
		}
		w.start = start
		for j, dst := range []*int{&w.end, &w.loop} {
			if j+1 >= len(parts) || strings.TrimSpace(parts[j+1]) == "" {
				continue
			}
			n, err := strconv.Atoi(strings.TrimSpace(parts[j+1]))
			if err != nil {
				return w, false
			}
			*dst = n
		}
		return w, true
	}
	return w, true
}

// activeAt reports whether the window is in effect at group tick t.
func (w ctrlWindow) activeAt(t int) bool {
	if w.loop > 0 {
		t %= w.loop
	}
	return t >= w.start && (w.end < 0 || t < w.end)
}

// lastStart is the tick, at most t, where the window's current activation
// began (its start shifted to the current loop period).
func (w ctrlWindow) lastStart(t int) int {
	if w.loop > 0 {
		return t - t%w.loop + w.start
	}
	return w.start
}

// ctrlParamFloat returns the lenient float value of key in c's Params.
func ctrlParamFloat(c BGCtrl, key string) (float64, bool) {
	for _, p := range c.Params {
		if p.Key == key {
			f, err := strconv.ParseFloat(strings.TrimSpace(p.Value), 64)
			if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
				return 0, false
			}
			return f, true
		}
	}
	return 0, false
}

// applyBGCtrl folds controller c, known to be in effect, into st. Types
// without a base-state effect (velset, veladd, unknown) are ignored.
func applyBGCtrl(st *BGLayerState, c BGCtrl) {
	switch c.Type {
	case "visible":
		if v, ok := ctrlParamFloat(c, "value"); ok {
			st.Visible = v != 0
		}
	case "enabled", "enable":
		if v, ok := ctrlParamFloat(c, "value"); ok {
			st.Enabled = v != 0
		}
	case "anim":
		if v, ok := ctrlParamFloat(c, "value"); ok {
			st.AnimAction = int(v)
		}
	case "posset":
		x, _ := ctrlParamFloat(c, "x")
		y, _ := ctrlParamFloat(c, "y")
		st.OffsetX, st.OffsetY = x, y
	case "posadd":
		x, _ := ctrlParamFloat(c, "x")
		y, _ := ctrlParamFloat(c, "y")
		st.OffsetX += x
		st.OffsetY += y
	}
}

// velocityDisplacement integrates the velset/veladd controllers vel of one
// group over the ticks from..t-1: the sum over u of the velocity at tick u,
// itself folded from the controllers in effect at u in chronological order
// (velset replaces, veladd adds). It is computed in closed form per
// constant-velocity segment.
// shortcut: segment count grows with t/loop for a looped velocity time
// list, upgrade to a period reduction if huge ticks without a group
// looptime matter.
func velocityDisplacement(vel []timedCtrl, from, t int) (dx, dy float64) {
	bounds := velBoundaries(vel, from, t)
	for i := 0; i+1 < len(bounds); i++ {
		vx, vy := velocityAt(vel, bounds[i])
		n := float64(bounds[i+1] - bounds[i])
		dx += vx * n
		dy += vy * n
	}
	return dx, dy
}

// velBoundaries returns the sorted ticks in [from, t] where the velocity can
// change: from, t, and every window start, end and loop period start
// strictly between them.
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
		if w.loop <= 0 {
			add(w.start)
			add(w.end)
			continue
		}
		for k := from - from%w.loop; k < t; k += w.loop {
			add(k)
			add(k + w.start)
			add(k + w.end)
		}
	}
	bounds := make([]int, 0, len(set))
	for p := range set {
		bounds = append(bounds, p)
	}
	sort.Ints(bounds)
	return bounds
}

// velocityAt folds the velocity controllers in effect at tick u.
func velocityAt(vel []timedCtrl, u int) (vx, vy float64) {
	for _, f := range firedAt(vel, u) {
		x, _ := ctrlParamFloat(f.c, "x")
		y, _ := ctrlParamFloat(f.c, "y")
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
// controller that fired last by group tick t, file order breaking ties.
func latestSines(tcs []timedCtrl, t int) [2]sineWave {
	var waves [2]sineWave
	var fired [2]int
	for _, tc := range tcs {
		var axis int
		switch tc.c.Type {
		case "sinx":
			axis = axisX
		case "siny":
			axis = axisY
		default:
			continue
		}
		last, ok := tc.w.lastFire(t)
		if !ok || (waves[axis].set && last < fired[axis]) {
			continue
		}
		fired[axis] = last
		waves[axis] = sineFromCtrl(tc.c, t-last)
	}
	return waves
}

// sineFromCtrl reads a sinx/siny "value = amplitude, period, timeoffset"
// (stage.go:1031-1033, 1971-1991). The amplitude is a float, the period and
// time offset are leniently read integers; the period is forced to 0 when the
// integer part of the amplitude is 0. The start time is the fractional part
// of timeoffset/period times the period, shifted into [0, period).
func sineFromCtrl(c BGCtrl, elapsed int) sineWave {
	pieces := make([]string, 3)
	amp := ""
	for _, p := range c.Params {
		if p.Key == "value" {
			copy(pieces, csvPieces(p.Value))
			// The amplitude is ReadF32: plain comma split, no stop rule
			// (common.go:1118-1132).
			amp, _, _ = strings.Cut(p.Value, ",")
			break // the first occurrence of a repeated key wins (common.go:1085-1088)
		}
	}
	w := sineWave{set: true, elapsed: elapsed, amp: atofLenient(amp)}
	if atoiLenient(pieces[0]) == 0 {
		return w
	}
	w.period = atoiLenient(pieces[1])
	if w.period <= 0 {
		return w
	}
	phase := float32(atoiLenient(pieces[2])) / float32(w.period)
	w.start = int((phase - float32(int32(phase))) * float32(w.period))
	if w.start < 0 {
		w.start += w.period
	}
	return w
}

// lastFire is the latest group tick, at most t and within the current loop
// period, where the controller is active in the sense of Ikemen GO's
// bgCtrlAction (stage.go:1829-1856): a window with an end is active on
// start <= u < end; without an end (a single "time", as Ikemen GO sets
// end = start) it fires only at start. ok is false when it has not fired yet.
func (w ctrlWindow) lastFire(t int) (last int, ok bool) {
	base, local := 0, t
	if w.loop > 0 {
		base, local = t-t%w.loop, t%w.loop
	}
	if local < w.start {
		return 0, false
	}
	if w.end < 0 {
		return base + w.start, true
	}
	last = min(local, w.end-1)
	if last < w.start {
		return 0, false
	}
	return base + last, true
}
