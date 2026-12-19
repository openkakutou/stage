package stage

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func parseTargetingFixture(t *testing.T) Stage {
	t.Helper()
	s, err := Parse(strings.NewReader(string(readTestdataFile(t, "mugen-bgctrl-targeting.def"))))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	return s
}

// layers indexes: 0 Sky(id1), 1 Neon(id2), 2 Free(id3), 3 Plain(no id).
func TestParse_BGElementID_ReadsIdKeyCaseInsensitively(t *testing.T) {
	s := parseTargetingFixture(t)
	want := []int{1, 2, 3, 0}
	for i, w := range want {
		if s.Elements[i].ID != w {
			t.Errorf("Elements[%d].ID = %d, want %d", i, s.Elements[i].ID, w)
		}
	}
}

func TestSerialize_BGElementID_WrittenOnlyWhenNonzeroAndReparsed(t *testing.T) {
	var b strings.Builder
	s := Stage{Elements: []BGElement{{Name: "a", Type: BGElementNormal, ID: 4}, {Name: "b", Type: BGElementNormal}}}
	if err := Serialize(&b, s); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(strings.ToLower(b.String()), "\nid ="); got != 1 {
		t.Errorf("id lines = %d, want 1 (zero id must not be written) in:\n%s", got, b.String())
	}
	back, err := Parse(strings.NewReader(b.String()))
	if err != nil {
		t.Fatalf("re-parse: %v", err)
	}
	if len(back.Elements) != 2 || back.Elements[0].ID != 4 || back.Elements[1].ID != 0 {
		t.Errorf("re-parsed IDs = %+v, want [4 0]", back.Elements)
	}
}

func TestSerializeDef_BGElementID_ByteExactWhenUnchanged(t *testing.T) {
	data := readTestdataFile(t, "mugen-bgctrl-targeting.def")
	s := parseTargetingFixture(t)
	out, err := SerializeDef(data, s)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(data) {
		t.Errorf("SerializeDef changed an unedited document")
	}
}

func TestSerializeDef_RealStageWithBGIDs_ByteExactWhenUnchanged(t *testing.T) {
	data := readTestdataFile(t, "mugen-real-bgctrl-visible-stage.def")
	s, err := Parse(strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	out, err := SerializeDef(data, s)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(data) {
		t.Errorf("SerializeDef changed an unedited real stage")
	}
}

func TestResolveBGCtrlState_LoopingVisibleToggle(t *testing.T) {
	s := parseTargetingFixture(t)
	// Sky is id 1; Blink hides it for t in [30,120) of a 120-tick loop.
	cases := []struct {
		tick    int
		visible bool
	}{{0, true}, {29, true}, {30, false}, {119, false}, {120, true}, {130, true}, {150, false}, {239, false}}
	for _, c := range cases {
		got := ResolveBGCtrlState(s, c.tick)[0].Visible
		if got != c.visible {
			t.Errorf("tick %d: Sky.Visible = %v, want %v", c.tick, got, c.visible)
		}
	}
}

func TestResolveBGCtrlState_ReturnsOneStatePerElementWithName(t *testing.T) {
	got := ResolveBGCtrlState(parseTargetingFixture(t), 0)
	names := []string{"Sky", "Neon", "Free", "Plain"}
	if len(got) != 4 {
		t.Fatalf("len = %d, want 4", len(got))
	}
	for i, n := range names {
		if got[i].Name != n {
			t.Errorf("[%d].Name = %q, want %q", i, got[i].Name, n)
		}
		if !got[i].Visible || !got[i].Enabled || got[i].AnimAction != -1 || got[i].OffsetX != 0 || got[i].OffsetY != 0 {
			t.Errorf("[%d] at tick 0 = %+v, want defaults", i, got[i])
		}
	}
}

func TestResolveBGCtrlState_ZeroIDControllerTargetsAllElements(t *testing.T) {
	s := parseTargetingFixture(t)
	// Again (enabled=0 at t>=5 of loop 240) has no id anywhere: hits all four.
	for _, tc := range []struct {
		tick    int
		enabled bool
	}{{4, true}, {5, false}, {244, true}, {245, false}} {
		for i, st := range ResolveBGCtrlState(s, tc.tick) {
			if st.Enabled != tc.enabled {
				t.Errorf("tick %d layer %d: Enabled = %v, want %v", tc.tick, i, st.Enabled, tc.enabled)
			}
		}
	}
}

func TestResolveBGCtrlState_IDTargetingLeavesOtherElementsUntouched(t *testing.T) {
	s := parseTargetingFixture(t)
	got := ResolveBGCtrlState(s, 50)
	// Blink (id 1) hid only Sky; Switch/Move (id 2) touch only Neon; Bad
	// (ctrlID 0, blank value) hides only Plain, which has id 0.
	if got[0].Visible || got[3].Visible {
		t.Errorf("Sky and Plain should be hidden at tick 50")
	}
	for _, i := range []int{1, 2} {
		if !got[i].Visible {
			t.Errorf("layer %d should stay visible at tick 50", i)
		}
	}
	if got[1].AnimAction != 11 {
		t.Errorf("Neon.AnimAction = %d, want 11", got[1].AnimAction)
	}
	for _, i := range []int{0, 2, 3} {
		if got[i].AnimAction != -1 || got[i].OffsetX != 0 || got[i].OffsetY != 0 {
			t.Errorf("layer %d must have no anim/offset, got %+v", i, got[i])
		}
	}
}

func TestResolveBGCtrlState_PositionVelocityAndGroupIDInheritance(t *testing.T) {
	s := parseTargetingFixture(t)
	// Neon (id 2). Hand-derived: posset (5,-3) from t>=10; velset (2,1) from
	// 20, veladd (+1,0) from 40, so velocity (3,1) from 40. Nudge (+10,0) in
	// group Tail (ctrlID inherited, no loop) from tick>=15.
	cases := []struct {
		tick int
		x, y float64
		anim int
	}{
		{9, 0, 0, -1},
		{10, 5, -3, -1},
		{14, 5, -3, -1},
		{15, 15, -3, -1},
		{30, 5 + 20 + 10, -3 + 10, -1},          // 10 ticks at (2,1)
		{49, 5 + 40 + 27 + 10, -3 + 20 + 9, -1}, // 20*(2,1) + 9*(3,1)
		{50, 5 + 40 + 30 + 10, -3 + 20 + 10, 11},
		{240, 10, 0, -1},                          // loop 240 restarts; Tail has no loop and keeps Nudge
		{300, 5 + 40 + 60 + 10, -3 + 20 + 20, 11}, // t=60: 20*(2,1) + 20*(3,1)
	}
	for _, c := range cases {
		got := ResolveBGCtrlState(s, c.tick)[1]
		if got.OffsetX != c.x || got.OffsetY != c.y || got.AnimAction != c.anim {
			t.Errorf("tick %d: Neon = (%v,%v) anim %d, want (%v,%v) anim %d", c.tick, got.OffsetX, got.OffsetY, got.AnimAction, c.x, c.y, c.anim)
		}
	}
}

func TestResolveBGCtrlState_TimeListActiveOnlyInsideWindow(t *testing.T) {
	s := parseTargetingFixture(t)
	for _, c := range []struct {
		tick    int
		visible bool
	}{{99, true}, {100, false}, {109, false}, {110, true}, {340, false}, {350, true}} {
		if got := ResolveBGCtrlState(s, c.tick)[2].Visible; got != c.visible {
			t.Errorf("tick %d: Free.Visible = %v, want %v", c.tick, got, c.visible)
		}
	}
}

func TestResolveBGCtrlState_TimeListLoopRepeatsWindow(t *testing.T) {
	s := Stage{
		Elements: []BGElement{{Name: "e"}},
		BGCtrlDefs: []BGCtrlDef{{Controllers: []BGCtrl{{
			Type: "visible", Params: []BGCtrlParam{{Key: "time", Value: "2,4,10"}, {Key: "value", Value: "0"}},
		}}}},
	}
	for _, c := range []struct {
		tick    int
		visible bool
	}{{1, true}, {2, false}, {3, false}, {4, true}, {12, false}, {14, true}, {23, false}} {
		if got := ResolveBGCtrlState(s, c.tick)[0].Visible; got != c.visible {
			t.Errorf("tick %d: Visible = %v, want %v", c.tick, got, c.visible)
		}
	}
}

func TestResolveBGCtrlState_BlankValueAppliesZeroAndUnknownTypeIsIgnored(t *testing.T) {
	s := parseTargetingFixture(t)
	// Bad (ctrlID 0, so only Plain, blank value) hides Plain as Ikemen GO does
	// (v[0] stays 0, stage.go:1031-1032, 1860-1877 @ 54d4148a). Unknown (type
	// wobble, value 0, targets all) is ignored: nothing else touches Plain.
	got := ResolveBGCtrlState(s, 4)[3]
	want := BGLayerState{Name: "Plain", Visible: false, Enabled: true, AnimAction: -1}
	if got != want {
		t.Errorf("Plain = %+v, want %+v", got, want)
	}
	if len(s.BGCtrlDefs[1].Controllers) < 6 {
		t.Fatalf("fixture lost its controllers")
	}
}

func TestResolveBGCtrlState_NegativeTickIsTreatedAsZero(t *testing.T) {
	s := parseTargetingFixture(t)
	a, b := ResolveBGCtrlState(s, -50), ResolveBGCtrlState(s, 0)
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("layer %d: tick -50 = %+v, tick 0 = %+v", i, a[i], b[i])
		}
	}
}

func TestResolveBGCtrlState_HugeTickWrapsLikeItsRemainder(t *testing.T) {
	s := parseTargetingFixture(t)
	got := ResolveBGCtrlState(s, 240*1000000+50)[1]
	if got.OffsetX != 85 || got.OffsetY != 27 || got.AnimAction != 11 {
		t.Errorf("Neon = %+v, want offset (85,27) anim 11", got)
	}
}

func TestResolveBGCtrlState_GroupWithoutControllersChangesNothing(t *testing.T) {
	s := Stage{
		Elements:   []BGElement{{Name: "e", ID: 7}},
		BGCtrlDefs: []BGCtrlDef{{Name: "Empty", CtrlIDs: []int{7}, LoopTime: 5}},
	}
	got := ResolveBGCtrlState(s, 3)
	want := BGLayerState{Name: "e", Visible: true, Enabled: true, AnimAction: -1}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want [%+v]", got, want)
	}
}

func TestResolveBGCtrlState_LaterControllerOverridesEarlierInFileOrder(t *testing.T) {
	s := Stage{
		Elements: []BGElement{{Name: "e"}},
		BGCtrlDefs: []BGCtrlDef{{Controllers: []BGCtrl{
			{Type: "visible", Time: 0, Params: []BGCtrlParam{{Key: "value", Value: "0"}}},
			{Type: "visible", Time: 5, Params: []BGCtrlParam{{Key: "value", Value: "1"}}},
		}}},
	}
	if ResolveBGCtrlState(s, 4)[0].Visible {
		t.Errorf("tick 4: first controller should hide")
	}
	if !ResolveBGCtrlState(s, 5)[0].Visible {
		t.Errorf("tick 5: second controller should win")
	}
}

func TestResolveBGCtrlState_EmptyStageReturnsEmptySlice(t *testing.T) {
	got := ResolveBGCtrlState(Stage{}, 10)
	if got == nil || len(got) != 0 {
		t.Errorf("got %#v, want empty non-nil slice", got)
	}
}

func TestResolveBGCtrlState_ElementsWithoutControllersAreDefault(t *testing.T) {
	got := ResolveBGCtrlState(Stage{Elements: []BGElement{{Name: "x"}}}, 99)
	if len(got) != 1 || !got[0].Visible || !got[0].Enabled || got[0].AnimAction != -1 {
		t.Errorf("got %+v", got)
	}
}

func TestResolveBGCtrlState_EnableSpellingIsAcceptedLikeEnabled(t *testing.T) {
	for _, typ := range []string{"enabled", "enable"} {
		s := Stage{
			Elements:   []BGElement{{Name: "e"}},
			BGCtrlDefs: []BGCtrlDef{{Controllers: []BGCtrl{{Type: typ, Time: 3, Params: []BGCtrlParam{{Key: "value", Value: "0"}}}}}},
		}
		if !ResolveBGCtrlState(s, 2)[0].Enabled || ResolveBGCtrlState(s, 3)[0].Enabled {
			t.Errorf("type %q: want enabled at tick 2, disabled at tick 3", typ)
		}
	}
}

func TestResolveBGCtrlState_NonPositiveLoopTimeMeansNoLoop(t *testing.T) {
	for _, lt := range []int{0, -4} {
		s := Stage{
			Elements:   []BGElement{{Name: "e"}},
			BGCtrlDefs: []BGCtrlDef{{LoopTime: lt, Controllers: []BGCtrl{{Type: "visible", Time: 10, Params: []BGCtrlParam{{Key: "value", Value: "0"}}}}}},
		}
		if ResolveBGCtrlState(s, 1000)[0].Visible {
			t.Errorf("looptime %d: controller must persist at tick 1000", lt)
		}
	}
}

func TestResolveBGCtrlState_TimeListWithoutEndPersistsFromStart(t *testing.T) {
	s := Stage{
		Elements:   []BGElement{{Name: "e"}},
		BGCtrlDefs: []BGCtrlDef{{Controllers: []BGCtrl{{Type: "visible", Params: []BGCtrlParam{{Key: "time", Value: "7"}, {Key: "value", Value: "0"}}}}}},
	}
	if !ResolveBGCtrlState(s, 6)[0].Visible || ResolveBGCtrlState(s, 5000)[0].Visible {
		t.Errorf("time list with only a start must hide from tick 7 on")
	}
}

// ctrlStage builds a one-element stage with the given controllers in a
// single group without loop.
func ctrlStage(cs ...BGCtrl) Stage {
	return Stage{Elements: []BGElement{{Name: "e"}}, BGCtrlDefs: []BGCtrlDef{{Controllers: cs}}}
}

func params(kv ...string) []BGCtrlParam {
	var out []BGCtrlParam
	for i := 0; i+1 < len(kv); i += 2 {
		out = append(out, BGCtrlParam{Key: kv[i], Value: kv[i+1]})
	}
	return out
}

func TestResolveBGCtrlState_ChronologicalOrderBeatsFileOrder(t *testing.T) {
	// The controller that fired last wins, wherever it sits in the file.
	vis := ctrlStage(
		BGCtrl{Type: "visible", Time: 50, Params: params("value", "0")},
		BGCtrl{Type: "visible", Time: 10, Params: params("value", "1")},
	)
	if !ResolveBGCtrlState(vis, 30)[0].Visible {
		t.Errorf("tick 30: only the time=10 controller fired, want visible")
	}
	if ResolveBGCtrlState(vis, 60)[0].Visible {
		t.Errorf("tick 60: time=50 fired after time=10, want hidden")
	}
	anim := ctrlStage(
		BGCtrl{Type: "anim", Time: 50, Params: params("value", "3")},
		BGCtrl{Type: "anim", Time: 10, Params: params("value", "7")},
	)
	if got := ResolveBGCtrlState(anim, 30)[0].AnimAction; got != 7 {
		t.Errorf("tick 30: AnimAction = %d, want 7", got)
	}
	if got := ResolveBGCtrlState(anim, 60)[0].AnimAction; got != 3 {
		t.Errorf("tick 60: AnimAction = %d, want 3", got)
	}
	pos := ctrlStage(
		BGCtrl{Type: "posset", Time: 50, Params: params("x", "9")},
		BGCtrl{Type: "posset", Time: 10, Params: params("x", "4")},
		BGCtrl{Type: "posadd", Time: 20, Params: params("x", "1")},
	)
	// 10: x=4; 20: +1 = 5; 50: posset 9 replaces everything.
	if got := ResolveBGCtrlState(pos, 30)[0].OffsetX; got != 5 {
		t.Errorf("tick 30: OffsetX = %v, want 5", got)
	}
	if got := ResolveBGCtrlState(pos, 60)[0].OffsetX; got != 9 {
		t.Errorf("tick 60: OffsetX = %v, want 9", got)
	}
}

func TestResolveBGCtrlState_SameTimeControllersFallBackToFileOrder(t *testing.T) {
	s := ctrlStage(
		BGCtrl{Type: "visible", Time: 5, Params: params("value", "0")},
		BGCtrl{Type: "visible", Time: 5, Params: params("value", "1")},
	)
	if !ResolveBGCtrlState(s, 9)[0].Visible {
		t.Errorf("tie on time: the later one in the file must win")
	}
}

func TestResolveBGCtrlState_LoopedWindowCountsAsFiringAtItsCurrentPeriod(t *testing.T) {
	s := ctrlStage(
		BGCtrl{Type: "visible", Time: 3, Params: params("value", "0")},
		BGCtrl{Type: "visible", Params: params("time", "2,,10", "value", "1")},
	)
	// Tick 5: starts 3 (single) vs 2 (looped, period 0) -> single wins.
	if ResolveBGCtrlState(s, 5)[0].Visible {
		t.Errorf("tick 5: want hidden (time=3 fired after the looped start at 2)")
	}
	// Tick 13: looped window restarted at 12 > 3 -> looped wins.
	if !ResolveBGCtrlState(s, 13)[0].Visible {
		t.Errorf("tick 13: want visible (looped window re-fired at 12)")
	}
}

func TestResolveBGCtrlState_PosSetResetsAccumulatedVelocity(t *testing.T) {
	for _, c := range []struct {
		posX float64
		tick int
		want float64
	}{{0, 49, 49}, {0, 50, 0}, {0, 60, 10}, {7, 60, 17}} {
		s := ctrlStage(
			BGCtrl{Type: "velset", Time: 0, Params: params("x", "1")},
			BGCtrl{Type: "posset", Time: 50, Params: params("x", strconv.FormatFloat(c.posX, 'f', -1, 64))},
		)
		if got := ResolveBGCtrlState(s, c.tick)[0].OffsetX; got != c.want {
			t.Errorf("posset x=%v tick %d: OffsetX = %v, want %v", c.posX, c.tick, got, c.want)
		}
	}
}

func TestResolveBGCtrlState_VelocityTimeListLoopRepeatsWindow(t *testing.T) {
	s := ctrlStage(BGCtrl{Type: "velset", Params: params("time", "2,4,10", "x", "3")})
	// Velocity 3 on ticks u with u mod 10 in [2,4): 2,3,12,13,22,23.
	for _, c := range []struct {
		tick int
		want float64
	}{{2, 0}, {4, 6}, {12, 6}, {13, 9}, {25, 18}} {
		if got := ResolveBGCtrlState(s, c.tick)[0].OffsetX; got != c.want {
			t.Errorf("tick %d: OffsetX = %v, want %v", c.tick, got, c.want)
		}
	}
}

func TestResolveBGCtrlState_VelocityTimeListEndIsExclusive(t *testing.T) {
	s := ctrlStage(BGCtrl{Type: "velset", Params: params("time", "0,5", "x", "2")})
	for _, c := range []struct {
		tick int
		want float64
	}{{4, 8}, {5, 10}, {6, 10}, {100, 10}} {
		if got := ResolveBGCtrlState(s, c.tick)[0].OffsetX; got != c.want {
			t.Errorf("tick %d: OffsetX = %v, want %v", c.tick, got, c.want)
		}
	}
}

// Ikemen GO reads the time list with readI32ForStage and Atoi (stage.go:971,
// common.go:1150-1166 @ 54d4148a): a part with trailing text gives its leading
// number, so "5x, 10" is the window [5,10), and a part with no digit is 0.
func TestResolveBGCtrlState_TimeListWithTrailingText_ReadsLeadingNumbers(t *testing.T) {
	c := BGCtrl{Type: "visible", Params: params("time", "5x, 10", "value", "0")}
	for _, tc := range []struct {
		tick    int
		visible bool
	}{{4, true}, {5, false}, {9, false}, {10, true}} {
		if got := ResolveBGCtrlState(ctrlStage(c), tc.tick)[0].Visible; got != tc.visible {
			t.Errorf("tick %d: Visible = %v, want %v", tc.tick, got, tc.visible)
		}
	}
}

func TestResolveBGCtrlState_TimeListPartWithoutDigits_ReadsZero(t *testing.T) {
	// "5,10,q": loop time 0 means no loop, so the window [5,10) is not repeated.
	c := BGCtrl{Type: "visible", Params: params("time", "5,10,q", "value", "0")}
	if got := ResolveBGCtrlState(ctrlStage(c), 105)[0].Visible; !got {
		t.Errorf("tick 105: Visible = false, want true (no loop)")
	}
	// "abc": start 0 and no end, so the controller is in effect from tick 0.
	c = BGCtrl{Type: "visible", Params: params("time", "abc", "value", "0")}
	if got := ResolveBGCtrlState(ctrlStage(c), 100)[0].Visible; got {
		t.Errorf("tick 100: Visible = true, want false (start 0, no end)")
	}
}

func TestResolveBGCtrlState_ParamWithTrailingText_ReadsLeadingNumber(t *testing.T) {
	c := BGCtrl{Type: "posset", Params: params("x", "3.5px", "y", "-4 z")}
	got := ResolveBGCtrlState(ctrlStage(c), 100)[0]
	if got.OffsetX != 3.5 || got.OffsetY != -4 {
		t.Errorf("offset = %v,%v, want 3.5,-4", got.OffsetX, got.OffsetY)
	}
}

func TestResolveBGCtrlState_ControllerCtrlIDWinsOverNonzeroGroupCtrlID(t *testing.T) {
	s := Stage{
		Elements: []BGElement{{Name: "one", ID: 1}, {Name: "two", ID: 2}},
		BGCtrlDefs: []BGCtrlDef{{CtrlIDs: []int{1}, Controllers: []BGCtrl{
			{Type: "visible", CtrlIDs: []int{2}, Params: params("value", "0")},
		}}},
	}
	got := ResolveBGCtrlState(s, 1)
	if !got[0].Visible || got[1].Visible {
		t.Errorf("visible = [%v %v], want [true false] (controller ctrlID 2 overrides group ctrlID 1)", got[0].Visible, got[1].Visible)
	}
}

// parseRealVisibleStage parses the unmodified real community stage. Reading
// its text by hand: 50 BG elements carry "ID = 50" .. "ID = 1" (one each);
// 50 groups "[BGCtrlDef Back]" each have "ctrlid = N" and "looptime = 201"
// (N = 1..50), with two Visible controllers: "time = 4(N-1) value = 1" then
// "time = 4N value = 0" (group 50: 196 then 200).
func parseRealVisibleStage(t *testing.T) (Stage, map[int]int) {
	t.Helper()
	s, err := Parse(strings.NewReader(string(readTestdataFile(t, "mugen-real-bgctrl-visible-stage.def"))))
	if err != nil {
		t.Fatalf("parse real fixture: %v", err)
	}
	byID := map[int]int{}
	for i, el := range s.Elements {
		if el.ID != 0 {
			byID[el.ID] = i
		}
	}
	return s, byID
}

func TestParse_RealVisibleStage_ReadsIDsGroupsAndControllers(t *testing.T) {
	s, byID := parseRealVisibleStage(t)
	if len(byID) != 50 {
		t.Errorf("distinct element ids = %d, want 50", len(byID))
	}
	if len(s.BGCtrlDefs) != 50 {
		t.Fatalf("BGCtrlDefs = %d, want 50", len(s.BGCtrlDefs))
	}
	g := s.BGCtrlDefs[49]
	if g.Name != "Back" || !reflect.DeepEqual(g.CtrlIDs, []int{50}) || g.LoopTime != 201 || len(g.Controllers) != 2 {
		t.Errorf("last group = %+v, want Back ctrlid 50 looptime 201 with 2 controllers", g)
	}
	if c := g.Controllers[1]; c.Type != "visible" || c.Time != 200 || !reflect.DeepEqual(c.CtrlIDs, []int{50}) {
		t.Errorf("last controller = %+v, want visible time 200 ctrlid 50", c)
	}
}

func TestResolveBGCtrlState_RealVisibleStage_HidesEachIDInTurnAndWrapsAtLoopTime(t *testing.T) {
	s, byID := parseRealVisibleStage(t)
	// Hand-derived from the file: element id N is visible before time 4N of
	// the 201-tick loop and hidden from 4N on, until the wrap.
	cases := []struct {
		tick    int
		id      int
		visible bool
	}{
		{0, 1, true}, {3, 1, true}, {4, 1, false}, {5, 2, true}, {7, 2, true}, {8, 2, false},
		{100, 25, false}, {99, 25, true}, {100, 26, true}, {195, 49, true}, {196, 49, false}, {199, 50, true},
		{200, 50, false}, {200, 1, false},
		// 201 wraps to group tick 0: everything visible again.
		{201, 1, true}, {201, 50, true}, {204, 1, true}, {205, 1, false}, {206, 2, true},
		// 603 = 3*201: group tick 0; 803 = 3*201+200: group tick 200.
		{603, 50, true}, {803, 50, false}, {803, 49, false},
	}
	for _, c := range cases {
		got := ResolveBGCtrlState(s, c.tick)[byID[c.id]]
		if got.Visible != c.visible {
			t.Errorf("tick %d id %d: Visible = %v, want %v", c.tick, c.id, got.Visible, c.visible)
		}
	}
}

func TestResolveBGCtrlState_RealVisibleStage_HiddenCountAndUntargetedElements(t *testing.T) {
	s, _ := parseRealVisibleStage(t)
	// At group tick 100 ids 1..25 are hidden (4N <= 100); ids 26..50 and
	// every element without an id (not targeted by any group) stay visible.
	hidden := 0
	for _, st := range ResolveBGCtrlState(s, 100+201) {
		if !st.Visible {
			hidden++
		}
	}
	if hidden != 25 {
		t.Errorf("hidden at tick 301 = %d, want 25", hidden)
	}
	for i, st := range ResolveBGCtrlState(s, 150) {
		if s.Elements[i].ID == 0 && (!st.Visible || !st.Enabled || st.AnimAction != -1 || st.OffsetX != 0 || st.OffsetY != 0) {
			t.Fatalf("element %d (%s) without id changed: %+v", i, st.Name, st)
		}
	}
}

func TestResolveBGCtrlState_OverflowingOffsetStaysFinite(t *testing.T) {
	s := Stage{
		Elements: []BGElement{{Name: "a"}},
		BGCtrlDefs: []BGCtrlDef{{Controllers: []BGCtrl{
			{Type: "posadd", Time: 0, Params: []BGCtrlParam{{Key: "x", Value: "1e308"}}},
			{Type: "posadd", Time: 0, Params: []BGCtrlParam{{Key: "x", Value: "1e308"}}},
		}}},
	}
	got := ResolveBGCtrlState(s, 5)[0].OffsetX
	if math.IsInf(got, 0) || math.IsNaN(got) {
		t.Errorf("OffsetX = %v, want a finite value", got)
	}
	if got != math.MaxFloat64 {
		t.Errorf("OffsetX = %v, want it clamped to MaxFloat64", got)
	}
}

// hiddenFlags resolves s at tick 1 and returns, per element, whether it is hidden.
func hiddenFlags(s Stage) []bool {
	var hidden []bool
	for _, st := range ResolveBGCtrlState(s, 1) {
		hidden = append(hidden, !st.Visible)
	}
	return hidden
}

// targetingStage has elements with ids 1, 2, none (0) and 3, and one
// "visible value 0" controller in a group, the lists being the variable.
func targetingStage(group, own []int) Stage {
	return Stage{
		Elements: []BGElement{{Name: "a", ID: 1}, {Name: "b", ID: 2}, {Name: "c"}, {Name: "d", ID: 3}},
		BGCtrlDefs: []BGCtrlDef{{CtrlIDs: group, Controllers: []BGCtrl{
			{Type: "visible", CtrlIDs: own, Params: params("value", "0")},
		}}},
	}
}

func TestResolveBGCtrlState_Targeting(t *testing.T) {
	cases := map[string]struct {
		group, own []int
		want       []bool // hidden: a(1), b(2), c(no id), d(3)
	}{
		"list targets its members":                      {[]int{1, 3}, nil, []bool{true, false, false, true}},
		"minus one targets every element":               {[]int{-1}, nil, []bool{true, true, true, true}},
		"absent list targets every element":             {nil, nil, []bool{true, true, true, true}},
		"explicit zero targets id-0 elements":           {[]int{0}, nil, []bool{false, false, true, false}},
		"controller list overrides the group":           {[]int{1, 3}, []int{2}, []bool{false, true, false, false}},
		"controller minus one overrides group":          {[]int{1}, []int{-1}, []bool{true, true, true, true}},
		"group list inherited without own list":         {[]int{1}, nil, []bool{true, false, false, false}},
		"minus one inside a longer list is no wildcard": {[]int{-1, 2}, nil, []bool{false, true, false, false}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := hiddenFlags(targetingStage(c.group, c.own)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("hidden = %v, want %v", got, c.want)
			}
		})
	}
}

// sinStage has one element with id 1 and one with id 2, and a group
// targeting id 1 only.
func sinStage(loop int, cs ...BGCtrl) Stage {
	return Stage{
		Elements:   []BGElement{{Name: "one", ID: 1}, {Name: "two", ID: 2}},
		BGCtrlDefs: []BGCtrlDef{{CtrlIDs: []int{1}, LoopTime: loop, Controllers: cs}},
	}
}

func sinCtrl(typ string, time int, value string) BGCtrl {
	return BGCtrl{Type: typ, Time: time, Params: params("value", value)}
}

// wantOffsets fails unless the element's offsets at tick are (x, y) within 1e-6.
func wantOffsets(t *testing.T, s Stage, elem, tick int, x, y float64) {
	t.Helper()
	got := ResolveBGCtrlState(s, tick)[elem]
	if math.Abs(got.OffsetX-x) > 1e-6 || math.Abs(got.OffsetY-y) > 1e-6 {
		t.Errorf("tick %d: offset = (%v, %v), want (%v, %v)", tick, got.OffsetX, got.OffsetY, x, y)
	}
}

// Amplitude 8, period 420 (hand arithmetic: sin(2*pi*e/420) with e = 105 is
// sin(pi/2) = 1, e = 35 is sin(pi/6) = 0.5, e = 315 is sin(3*pi/2) = -1).
func TestResolveBGCtrlState_SinY_OscillatesFromItsFiringTick(t *testing.T) {
	s := sinStage(0, sinCtrl("siny", 10, "8,420,0"))
	wantOffsets(t, s, 0, 9, 0, 0)    // not fired yet
	wantOffsets(t, s, 0, 10, 0, 0)   // e = 0: sin(0)
	wantOffsets(t, s, 0, 45, 0, 4)   // e = 35
	wantOffsets(t, s, 0, 115, 0, 8)  // e = 105
	wantOffsets(t, s, 0, 325, 0, -8) // e = 315
	wantOffsets(t, s, 1, 115, 0, 0)  // element id 2 is not targeted
}

func TestResolveBGCtrlState_SinX_MovesOnlyOffsetX(t *testing.T) {
	s := sinStage(0, sinCtrl("sinx", 0, "6,360,0"))
	wantOffsets(t, s, 0, 90, 6, 0) // e = 90: 6*sin(pi/2)
}

// "10,100,25": time offset 25 of 100 gives start time 25. At the firing tick
// sin(2*pi*25/100) = sin(pi/2) = 1; 25 ticks later sintime = 50, sin(pi) = 0;
// 50 ticks later sintime = 75, sin(3*pi/2) = -1; 75 ticks later sintime
// wraps to 0.
func TestResolveBGCtrlState_SinX_StartsAtTheTimeOffset(t *testing.T) {
	s := sinStage(0, sinCtrl("sinx", 5, "10,100,25"))
	wantOffsets(t, s, 0, 5, 10, 0)
	wantOffsets(t, s, 0, 30, 0, 0)
	wantOffsets(t, s, 0, 55, -10, 0)
	wantOffsets(t, s, 0, 80, 0, 0)
	wantOffsets(t, s, 0, 105, 10, 0) // sintime wrapped back to 25
}

// A negative time offset -25 of 100: phase -0.25, start -25, plus the period
// gives 75; sin(2*pi*75/100) = sin(3*pi/2) = -1.
func TestResolveBGCtrlState_SinX_NegativeTimeOffsetWrapsIntoThePeriod(t *testing.T) {
	s := sinStage(0, sinCtrl("sinx", 0, "10,100,-25"))
	wantOffsets(t, s, 0, 0, -10, 0)
}

func TestResolveBGCtrlState_SinX_NoOffsetWhenPeriodIsZeroOrNegative(t *testing.T) {
	for _, value := range []string{"8,0,0", "8,-40,0", "8"} {
		s := sinStage(0, sinCtrl("sinx", 0, value))
		wantOffsets(t, s, 0, 10, 0, 0)
	}
}

// The int part of the first value is 0 ("0.5"), so the period is forced to 0
// (stage.go:1974-1976) although 0.5 is a nonzero amplitude.
func TestResolveBGCtrlState_SinX_ZeroIntegerAmplitudeForcesPeriodToZero(t *testing.T) {
	s := sinStage(0, sinCtrl("sinx", 0, "0.5,40,0"))
	wantOffsets(t, s, 0, 10, 0, 0)
}

// Group looptime 100 restarts the controller (time 0) at tick 100. Period 40:
// tick 110 has e = 10 after the restart, 8*sin(pi/2) = 8, whereas an
// unrestarted sine would be at sintime 110 mod 40 = 30, 8*sin(3*pi/2) = -8.
func TestResolveBGCtrlState_SinX_RestartsWithTheGroupLoop(t *testing.T) {
	s := sinStage(100, sinCtrl("sinx", 0, "8,40,0"))
	wantOffsets(t, s, 0, 10, 8, 0)
	wantOffsets(t, s, 0, 110, 8, 0)
}

// The later fired controller wins: at tick 30 the "3,40,0" one fired 10
// ticks ago, 3*sin(pi/2) = 3 (the first would give 8*sin(2*pi*25/40) != 3).
func TestResolveBGCtrlState_SinX_LatestFiredWins(t *testing.T) {
	s := sinStage(0, sinCtrl("sinx", 20, "3,40,0"), sinCtrl("sinx", 5, "8,40,0"))
	wantOffsets(t, s, 0, 30, 3, 0)
}

// A time list "10,12" is active on ticks 10 and 11, so the sine last
// restarted at tick 11: at tick 20, e = 9 and 8*sin(2*pi*9/40) = 8*sin(81 deg)
// = 8*0.9876883405951378.
func TestResolveBGCtrlState_SinX_TimeWindowRestartsOnEveryActiveTick(t *testing.T) {
	c := BGCtrl{Type: "sinx", Params: params("time", "10,12", "value", "8,40,0")}
	wantOffsets(t, sinStage(0, c), 0, 20, 7.901506724761102, 0)
}

func TestResolveBGCtrlState_SinX_AddsToThePositionOffset(t *testing.T) {
	s := sinStage(0,
		BGCtrl{Type: "posset", Params: params("x", "100")},
		sinCtrl("sinx", 10, "8,40,0"),
	)
	wantOffsets(t, s, 0, 20, 108, 0) // e = 10: 100 + 8*sin(pi/2)
}

// parseRealSinStage parses the unmodified real stage "Shield Helicarrier".
// Reading its text by hand, its first group is
//
//	[BGctrldef 1]            ctrlid = 7,8
//	[BGCtrl 1 air]           type = enable, time = 0,200,200, value = 1
//	[BGctrl 1 shake]         type = siny, value = 8,420,0   (no time: fires at tick 0)
//
// 33 elements (the first is "pos") carry "id=7", one carries "id=8".
func parseRealSinStage(t *testing.T) Stage {
	t.Helper()
	s, err := Parse(strings.NewReader(string(readTestdataFile(t, "mugen-real-bgctrl-ctrlid-list-sin-stage.def"))))
	if err != nil {
		t.Fatalf("parse real fixture: %v", err)
	}
	return s
}

func TestParse_RealCtrlIDListStage_ReadsTheListGroup(t *testing.T) {
	s := parseRealSinStage(t)
	g := s.BGCtrlDefs[0]
	if g.Name != "1" || !reflect.DeepEqual(g.CtrlIDs, []int{7, 8}) || len(g.Controllers) != 2 {
		t.Fatalf("first group = %+v, want name 1, ctrlid [7 8], 2 controllers", g)
	}
	if c := g.Controllers[1]; c.Type != "siny" || c.Time != 0 || c.CtrlIDs != nil {
		t.Errorf("second controller = %+v, want siny at time 0 without its own ctrlid", c)
	}
}

// siny value = 8,420,0: amplitude 8, period 420, start 0, fired at tick 0.
// Tick 35: sin(2*pi*35/420) = sin(pi/6) = 0.5, so 8*0.5 = 4.
// Tick 105: sin(2*pi*105/420) = sin(pi/2) = 1, so 8.
// Only the list group is kept, so no other group's velocity or position
// controller moves the elements.
func TestResolveBGCtrlState_RealCtrlIDListStage_ShakesOnlyListedElements(t *testing.T) {
	s := parseRealSinStage(t)
	s.BGCtrlDefs = s.BGCtrlDefs[:1]
	for _, c := range []struct {
		tick int
		want float64
	}{{0, 0}, {35, 4}, {105, 8}} {
		for i, st := range ResolveBGCtrlState(s, c.tick) {
			want := 0.0
			if id := s.Elements[i].ID; id == 7 || id == 8 {
				want = c.want
			}
			if math.Abs(st.OffsetY-want) > 1e-6 || st.OffsetX != 0 {
				t.Errorf("tick %d, element %q (id %d): offset = (%v, %v), want (0, %v)",
					c.tick, st.Name, s.Elements[i].ID, st.OffsetX, st.OffsetY, want)
			}
		}
	}
}

// Ikemen GO reads the integer fields of "value" with readI32ForStage, which
// stops after a piece containing whitespace (common.go:1150-1166). "5 ,60":
// the first piece "5 " ends the read, the period stays 0, so no offset.
// "5, 60 , 30": the period 60 is read but the piece " 60 " ends the read, so
// the time offset stays 0 and at e = 15 the offset is 5*sin(2*pi*15/60) = 5
// (reading 30 would start at 30 and give -5).
func TestResolveBGCtrlState_Sin_IntegerFieldsStopAfterWhitespace(t *testing.T) {
	wantOffsets(t, sinStage(0, sinCtrl("siny", 0, "5 ,60")), 0, 15, 0, 0)
	wantOffsets(t, sinStage(0, sinCtrl("siny", 0, "5, 60 , 30")), 0, 15, 0, 5)
}

// The amplitude is read as Ikemen GO's Atof (common.go:228-): "2.5x" is 2.5.
// Period 40, e = 10: sin(pi/2) = 1.
func TestResolveBGCtrlState_Sin_AmplitudeIsReadLeniently(t *testing.T) {
	wantOffsets(t, sinStage(0, sinCtrl("sinx", 0, "2.5x,40,0")), 0, 10, 2.5, 0)
}

// Group A's siny fired at tick 100, group B's (later in the file) at tick 10.
// At tick 150 A fired most recently: e = 50, sintime 10, 8*sin(pi/2) = 8.
// B would give e = 140, sintime 20, sin(pi) = 0.
func TestResolveBGCtrlState_Sin_MostRecentlyFiredGroupWins(t *testing.T) {
	s := Stage{
		Elements: []BGElement{{Name: "one", ID: 1}},
		BGCtrlDefs: []BGCtrlDef{
			{Controllers: []BGCtrl{sinCtrl("siny", 100, "8,40,0")}},
			{Controllers: []BGCtrl{sinCtrl("siny", 10, "3,40,0")}},
		},
	}
	wantOffsets(t, s, 0, 150, 0, 8)
}

// Both fire at tick 10: the later group wins the tie; at tick 20, e = 10,
// 3*sin(pi/2) = 3.
func TestResolveBGCtrlState_Sin_SameTickTieGoesToTheLaterGroup(t *testing.T) {
	s := Stage{
		Elements: []BGElement{{Name: "one", ID: 1}},
		BGCtrlDefs: []BGCtrlDef{
			{Controllers: []BGCtrl{sinCtrl("siny", 10, "8,40,0")}},
			{Controllers: []BGCtrl{sinCtrl("siny", 10, "3,40,0")}},
		},
	}
	wantOffsets(t, s, 0, 20, 0, 3)
}

// sinx 6,360 and siny 8,420 at tick 105: 6*sin(105 deg) = 6*0.9659258263 =
// 5.795554958 and 8*sin(pi/2) = 8.
func TestResolveBGCtrlState_SinXAndSinY_ShareAnElement(t *testing.T) {
	s := sinStage(0, sinCtrl("sinx", 0, "6,360,0"), sinCtrl("siny", 0, "8,420,0"))
	wantOffsets(t, s, 0, 105, 5.795554958, 8)
}

func TestResolveBGCtrlState_SinX_WithoutValueGivesNoOffset(t *testing.T) {
	wantOffsets(t, sinStage(0, BGCtrl{Type: "sinx"}), 0, 10, 0, 0)
}

// getBg ignores negative ids (stage.go:1776-1785): elements with id -1 / -2
// are never targeted by a list, only by an absent list or exactly [-1].
func TestResolveBGCtrlState_Targeting_NegativeElementIDsMatchNoList(t *testing.T) {
	s := targetingStage([]int{-1, 2}, nil)
	s.Elements = []BGElement{{Name: "m1", ID: -1}, {Name: "m2", ID: -2}, {Name: "two", ID: 2}}
	if got, want := hiddenFlags(s), []bool{false, false, true}; !reflect.DeepEqual(got, want) {
		t.Errorf("[-1 2]: hidden = %v, want %v", got, want)
	}
	s = targetingStage([]int{-2}, nil)
	s.Elements = []BGElement{{Name: "m2", ID: -2}, {Name: "zero"}}
	if got, want := hiddenFlags(s), []bool{false, false}; !reflect.DeepEqual(got, want) {
		t.Errorf("[-2]: hidden = %v, want %v", got, want)
	}
}

// Ikemen GO keeps the first occurrence of a repeated key (common.go:1085-1088):
// "value = 8,40,10" then "value = 3" is amplitude 8, period 40, offset 10.
// Offset 10 of 40 gives start 10; at e = 0, 8*sin(2*pi*10/40) = 8.
func TestResolveBGCtrlState_Sin_FirstValueKeyWins(t *testing.T) {
	c := BGCtrl{Type: "sinx", Params: params("value", "8,40,10", "value", "3")}
	wantOffsets(t, sinStage(0, c), 0, 0, 8, 0)
}

// Ikemen GO reads a visible/enable/anim value as an integer, the first piece of
// readI32ForStage (stage.go:1032, 1861-1877 @ 54d4148a): "0.5" is 0, "1e2" is 1.
func TestResolveBGCtrlState_VisibleValueDecimal_ReadsWholePart(t *testing.T) {
	c := BGCtrl{Type: "visible", Params: params("value", "0.5")}
	if got := ResolveBGCtrlState(ctrlStage(c), 1)[0].Visible; got {
		t.Errorf("Visible = true, want false (Atoi(\"0.5\") is 0)")
	}
}

func TestResolveBGCtrlState_AnimValueWithExponent_StopsAtTheE(t *testing.T) {
	c := BGCtrl{Type: "anim", Params: params("value", "1e2")}
	if got := ResolveBGCtrlState(ctrlStage(c), 1)[0].AnimAction; got != 1 {
		t.Errorf("AnimAction = %d, want 1 (Atoi(\"1e2\") is 1)", got)
	}
}

// Ikemen GO keeps the first occurrence of a key even when it is empty
// (common.go:1085-1088 @ 54d4148a) and reads nothing from it.
func TestResolveBGCtrlState_BlankFirstOccurrenceOfAKey_HidesALaterOne(t *testing.T) {
	c := BGCtrl{Type: "posadd", Params: params("x", "", "x", "5")}
	if got := ResolveBGCtrlState(ctrlStage(c), 1)[0].OffsetX; got != 0 {
		t.Errorf("OffsetX = %v, want 0 (the later x = 5 is a repeat)", got)
	}
}

// With a blank or missing value, Ikemen GO still runs visible, enable and anim
// with v[0] = 0 (stage.go:1031-1032, 1860-1877 @ 54d4148a).
func TestResolveBGCtrlState_BlankOrMissingValue_AppliesZero(t *testing.T) {
	for _, p := range [][]BGCtrlParam{params("value", ""), params("value", "", "value", "1"), nil} {
		st := ResolveBGCtrlState(ctrlStage(BGCtrl{Type: "visible", Params: p}), 1)[0]
		if st.Visible {
			t.Errorf("visible %v: Visible = true, want false", p)
		}
		st = ResolveBGCtrlState(ctrlStage(BGCtrl{Type: "enable", Params: p}), 1)[0]
		if st.Enabled {
			t.Errorf("enable %v: Enabled = true, want false", p)
		}
		st = ResolveBGCtrlState(ctrlStage(BGCtrl{Type: "anim", Params: p}), 1)[0]
		if st.AnimAction != 0 {
			t.Errorf("anim %v: AnimAction = %d, want 0", p, st.AnimAction)
		}
	}
}
