package stage

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestParse_BGCtrlDef_ParsesGroupAndOrderedControllers(t *testing.T) {
	src := `[BGCtrlDef intro]
looptime = 120
ctrlID = 7

[BGCtrl a]
type = Visible
time = 10
ctrlID = 3
value = 0
foo = "bar"

[BGCtrl b]
type = PalFX
time = 20
add = 10, 20, 30
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []BGCtrlDef{{
		Name: "intro", CtrlIDs: []int{7}, LoopTime: 120,
		Controllers: []BGCtrl{
			{Type: "visible", CtrlIDs: []int{3}, Time: 10, Params: []BGCtrlParam{{Key: "value", Value: "0"}, {Key: "foo", Value: "bar"}}},
			{Type: "palfx", Time: 20, Params: []BGCtrlParam{{Key: "add", Value: "10, 20, 30"}}},
		},
	}}
	if !reflect.DeepEqual(s.BGCtrlDefs, want) {
		t.Errorf("BGCtrlDefs = %+v, want %+v", s.BGCtrlDefs, want)
	}
}

func TestParse_BGCtrl_MixedCaseHeadersAndKeys_ReusedNamesBelongByPosition(t *testing.T) {
	src := `[BGctrldef first]
LoopTime = 5
[bgctrl 1]
TYPE = visible
Time = 1
Visible = 0
[BGCTRLDEF second]
[BGCtrl 1]
type = VISIBLE
CTRLID = 2
visible = 1
`
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.BGCtrlDefs) != 2 {
		t.Fatalf("got %d defs, want 2: %+v", len(s.BGCtrlDefs), s.BGCtrlDefs)
	}
	a, b := s.BGCtrlDefs[0], s.BGCtrlDefs[1]
	if a.Name != "first" || a.LoopTime != 5 || len(a.Controllers) != 1 || a.Controllers[0].Type != "visible" ||
		a.Controllers[0].Params[0] != (BGCtrlParam{Key: "visible", Value: "0"}) {
		t.Errorf("first def wrong: %+v", a)
	}
	if b.Name != "second" || len(b.Controllers) != 1 || !reflect.DeepEqual(b.Controllers[0].CtrlIDs, []int{2}) || b.Controllers[0].Type != "visible" {
		t.Errorf("second def wrong: %+v", b)
	}
	if len(s.Elements) != 0 {
		t.Errorf("BGCtrl headers must not become BG elements: %+v", s.Elements)
	}
}

func TestParse_BGCtrl_UnknownTypeKeptRaw(t *testing.T) {
	src := "[BGCtrlDef x]\n[BGCtrl 1]\ntype = Weird\ntime = 3\nspam = a,b\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c := s.BGCtrlDefs[0].Controllers[0]
	if c.Type != "weird" || c.Time != 3 || !reflect.DeepEqual(c.Params, []BGCtrlParam{{Key: "spam", Value: "a,b"}}) {
		t.Errorf("unexpected controller %+v", c)
	}
}

func TestParse_NoBGCtrl_LeavesBGCtrlDefsNil(t *testing.T) {
	s, err := Parse(strings.NewReader("[Info]\nname = x\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.BGCtrlDefs != nil {
		t.Errorf("expected nil, got %+v", s.BGCtrlDefs)
	}
}

// The real stage MKIII_The_Pit has one: Ikemen GO runs it on the ids it names
// (src/stage.go:1682-1712 @ 54d4148a).
func TestParse_BGCtrlBeforeAnyBGCtrlDef_IsAGroupWithoutHeader(t *testing.T) {
	src := "[BGCtrl 1]\ntype = Visible\ntime = notanumber\n[BG floor]\ntype = normal\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []BGCtrlDef{{NoHeader: true, Controllers: []BGCtrl{{Type: "visible"}}}}
	if !reflect.DeepEqual(s.BGCtrlDefs, want) {
		t.Errorf("got %+v, want %+v", s.BGCtrlDefs, want)
	}
	if len(s.Elements) != 1 {
		t.Errorf("BG element lost: %+v", s.Elements)
	}
}

func TestResolveBGCtrlState_ControllerWithoutGroup_MovesTheIdsItNamesOnly(t *testing.T) {
	elements := "[BG a]\ntype = normal\nid = 1\n[BG b]\ntype = normal\n"
	named := mustParseString(t, "[BGCtrl 1]\ntype = PosSet\ny = -9\nctrlID = 1\n"+elements)
	states := ResolveBGCtrlState(named, 0)
	if states[0].OffsetY != -9 || states[1].OffsetY != 0 {
		t.Errorf("offsets %v, %v; want -9, 0", states[0].OffsetY, states[1].OffsetY)
	}
	unnamed := mustParseString(t, "[BGCtrl 1]\ntype = PosSet\ny = -9\n"+elements)
	states = ResolveBGCtrlState(unnamed, 0)
	if states[0].OffsetY != 0 || states[1].OffsetY != 0 {
		t.Errorf("without ids: offsets %v, %v; want none", states[0].OffsetY, states[1].OffsetY)
	}
}

func TestSerializeDef_ControllerWithoutGroup_IsEditedAddedToAndRemovedInPlace(t *testing.T) {
	src := "[Info]\nname = \"x\"\n\n; first\n[BGCtrl 1]\ntype = PosSet\ny = -9 ; up\nctrlID = 1\n\n[BGCtrlDef g]\n[BGCtrl 1]\ntype = visible\nvalue = 1\n"
	s := mustParseString(t, src)
	s.BGCtrlDefs[0].Controllers[0].Params[0].Value = "-8"
	out, err := SerializeDef([]byte(src), s)
	want := strings.Replace(src, "y = -9 ; up", "y = -8 ; up", 1)
	if err != nil || string(out) != want {
		t.Errorf("edited: %q, %v; want %q", out, err, want)
	}

	s = mustParseString(t, src)
	s.BGCtrlDefs[0].Controllers = append(s.BGCtrlDefs[0].Controllers, BGCtrl{Type: "null", CtrlIDs: []int{1}})
	out, err = SerializeDef([]byte(src), s)
	want = strings.Replace(src, "[BGCtrlDef g]", "[BGCtrl 2]\ntype = null\nctrlID = 1\n\n[BGCtrlDef g]", 1)
	if err != nil || string(out) != want {
		t.Errorf("added: %q, %v; want %q", out, err, want)
	}

	s = mustParseString(t, src)
	s.BGCtrlDefs[0].Controllers = nil
	out, err = SerializeDef([]byte(src), s)
	want = strings.Replace(src, "; first\n[BGCtrl 1]\ntype = PosSet\ny = -9 ; up\nctrlID = 1\n\n", "", 1)
	if err != nil || string(out) != want {
		t.Errorf("removed: %q, %v; want %q", out, err, want)
	}
}

func TestSerialize_ControllerWithoutGroup_ReadsBack(t *testing.T) {
	s := mustParseString(t, "[BGCtrl 1]\ntype = null\nctrlID = 1\n[BGCtrlDef g]\n[BGCtrl 1]\ntype = null\n")
	var out strings.Builder
	err := Serialize(&out, s)
	if err != nil {
		t.Fatal(err)
	}
	again := mustParseString(t, out.String())
	if !reflect.DeepEqual(again.BGCtrlDefs, s.BGCtrlDefs) {
		t.Errorf("read back %+v, want %+v", again.BGCtrlDefs, s.BGCtrlDefs)
	}
}

func TestSerializeDef_UnmodifiedStageWithBGCtrl_ByteExactAfterJSONRoundTrip(t *testing.T) {
	withCtrl := "[Info]\nname = x\n\n[BGCtrlDef a]\nlooptime = 4\n[BGCtrl 1]\ntype = Visible\ntime = 1\nvisible = 0\n"
	without := "[Info]\nname = x\n"
	for name, src := range map[string]string{"with": withCtrl, "without": without} {
		t.Run(name, func(t *testing.T) {
			doc, err := ParseDocument(strings.NewReader(src))
			if err != nil {
				t.Fatal(err)
			}
			back := emptyNonNil(doc.Stage)
			out, err := SerializeDef([]byte(src), back)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out, []byte(src)) {
				t.Errorf("not byte-exact:\n%q\nwant\n%q", out, src)
			}
		})
	}
}

func TestParse_BGCtrl_TimeList_KeptRawInParams_StageStillParses(t *testing.T) {
	src := "[BGCtrlDef x]\n[BGCtrl 1]\ntype = Visible\ntime = 0, 30, 60\nvisible = 1\n[BG floor]\ntype = normal\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := BGCtrl{Type: "visible", Time: 0, Params: []BGCtrlParam{{Key: "time", Value: "0, 30, 60"}, {Key: "visible", Value: "1"}}}
	if len(s.BGCtrlDefs) != 1 || len(s.BGCtrlDefs[0].Controllers) != 1 || !reflect.DeepEqual(s.BGCtrlDefs[0].Controllers[0], want) {
		t.Errorf("got %+v, want controller %+v", s.BGCtrlDefs, want)
	}
	if len(s.Elements) != 1 {
		t.Errorf("BG element lost: %+v", s.Elements)
	}
}

// A tab does not end the name of a controller's header (src/common.go:870-880,
// src/stage.go:1684-1688 @ 54d4148a), so the second group is not one.
func TestParse_BGCtrlDef_NamelessAndTabSeparatedHeaders(t *testing.T) {
	s, err := Parse(strings.NewReader("[BGCtrlDef]\nlooptime = 3\n[BGCtrlDef\tTabbed]\nlooptime = 5\n[BGCtrl\t7]\ntype = visible\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.BGCtrlDefs) != 1 || s.BGCtrlDefs[0].Name != "" || s.BGCtrlDefs[0].LoopTime != 3 || len(s.BGCtrlDefs[0].Controllers) != 0 {
		t.Errorf("got %+v", s.BGCtrlDefs)
	}
}

func TestParse_BGBlockAfterBGCtrl_DoesNotLeakKeysIntoParams(t *testing.T) {
	s, err := Parse(strings.NewReader("[BGCtrlDef x]\n[BGCtrl 1]\ntype = visible\n[BG floor]\ntype = normal\nvisible = 0\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := s.BGCtrlDefs[0].Controllers[0].Params; len(got) != 0 {
		t.Errorf("params leaked: %+v", got)
	}
}

func TestSerializeDef_HandWrittenEmptyJSONLists_ByteExact(t *testing.T) {
	withCtrl := "[Info]\nname = x\n\n[BGCtrlDef a]\nlooptime = 4\n[BGCtrl 1]\ntype = Visible\ntime = 1\n\n[BGCtrlDef b]\nlooptime = 2\n"
	without := "[Info]\nname = x\n"
	for name, src := range map[string]string{"with": withCtrl, "without": without} {
		t.Run(name, func(t *testing.T) {
			doc, err := ParseDocument(strings.NewReader(src))
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(doc.Stage)
			if err != nil {
				t.Fatal(err)
			}
			var generic map[string]any
			if err := json.Unmarshal(raw, &generic); err != nil {
				t.Fatal(err)
			}
			generic["elements"] = []any{}
			if defs, ok := generic["bgCtrlDefs"].([]any); ok {
				for _, d := range defs {
					dm := d.(map[string]any)
					if cs, ok := dm["controllers"].([]any); ok {
						for _, c := range cs {
							c.(map[string]any)["params"] = []any{}
						}
					}
					if cs, _ := dm["controllers"].([]any); len(cs) == 0 {
						dm["controllers"] = []any{}
					}
				}
			} else {
				generic["bgCtrlDefs"] = []any{}
			}
			raw, _ = json.Marshal(generic)
			var back Stage
			if err := json.Unmarshal(raw, &back); err != nil {
				t.Fatal(err)
			}
			out, err := SerializeDef([]byte(src), back)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out, []byte(src)) {
				t.Errorf("not byte-exact:\n%q\nwant\n%q", out, src)
			}
		})
	}
}

// emptyNonNil returns a deep copy of s with every nil slice/map reachable
// from it replaced by an empty non-nil one (built by reflection, so a new
// collection field is covered automatically).
func emptyNonNil(s Stage) Stage {
	var fill func(v reflect.Value)
	fill = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Slice:
			if v.IsNil() {
				v.Set(reflect.MakeSlice(v.Type(), 0, 0))
			}
			for i := 0; i < v.Len(); i++ {
				fill(v.Index(i))
			}
		case reflect.Map:
			if v.IsNil() {
				v.Set(reflect.MakeMap(v.Type()))
			}
			for _, k := range v.MapKeys() {
				e := reflect.New(v.Type().Elem()).Elem()
				e.Set(v.MapIndex(k))
				fill(e)
				v.SetMapIndex(k, e)
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Field(i).CanSet() {
					fill(v.Field(i))
				}
			}
		}
	}
	// deep copy through the normalizer's inverse-free path: copy, then fill.
	cp := reflect.New(reflect.TypeOf(s)).Elem()
	copyDeep(cp, reflect.ValueOf(s))
	fill(cp)
	return cp.Interface().(Stage)
}

func copyDeep(dst, src reflect.Value) {
	switch src.Kind() {
	case reflect.Slice:
		if src.IsNil() {
			return
		}
		n := reflect.MakeSlice(src.Type(), src.Len(), src.Len())
		for i := 0; i < src.Len(); i++ {
			copyDeep(n.Index(i), src.Index(i))
		}
		dst.Set(n)
	case reflect.Map:
		if src.IsNil() {
			return
		}
		n := reflect.MakeMap(src.Type())
		for _, k := range src.MapKeys() {
			e := reflect.New(src.Type().Elem()).Elem()
			copyDeep(e, src.MapIndex(k))
			n.SetMapIndex(k, e)
		}
		dst.Set(n)
	case reflect.Struct:
		for i := 0; i < src.NumField(); i++ {
			if dst.Field(i).CanSet() {
				copyDeep(dst.Field(i), src.Field(i))
			}
		}
	default:
		dst.Set(src)
	}
}

const allCollectionsSrc = "[Info]\nname = x\n\n[BGdef]\nspr = a.sff\n\n[BG bg1]\ntype = normal\nspriteno = 0, 0\n\n[Begin Action 5]\n\n[BGCtrlDef a]\nlooptime = 4\n\n[BGCtrlDef b]\nlooptime = 2\n[BGCtrl 1]\ntype = Visible\ntime = 1\n\n[BGCtrl 2]\ntype = Null\n"

func TestSerializeDef_AllNilCollectionsEmpty_ByteExact(t *testing.T) {
	doc, err := ParseDocument(strings.NewReader(allCollectionsSrc))
	if err != nil {
		t.Fatal(err)
	}
	st := emptyNonNil(doc.Stage)
	if reflect.DeepEqual(st, doc.Stage) {
		t.Fatal("fixture has no nil collection; test is vacuous")
	}
	out, err := SerializeDef([]byte(allCollectionsSrc), st)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, []byte(allCollectionsSrc)) {
		t.Errorf("not byte-exact:\n%q\nwant\n%q", out, allCollectionsSrc)
	}
}

func TestSerializeDef_DoesNotMutateCallerStage(t *testing.T) {
	s, err := Parse(strings.NewReader(allCollectionsSrc))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SerializeDef([]byte(allCollectionsSrc), s); err != nil {
		t.Fatal(err)
	}
	want, _ := Parse(strings.NewReader(allCollectionsSrc))
	if !reflect.DeepEqual(s, want) {
		t.Errorf("caller Stage mutated:\n%+v\nwant\n%+v", s, want)
	}
}

// ctrlIDsOf parses a one-group, one-controller stage whose group and
// controller both carry "ctrlID = <value>", returning both parsed lists.
func ctrlIDsOf(t *testing.T, value string) (group, ctrl []int) {
	t.Helper()
	s, err := Parse(strings.NewReader("[BGCtrlDef g]\nctrlID = " + value + "\n[BGCtrl 1]\ntype = visible\nctrlID = " + value + "\n"))
	if err != nil {
		t.Fatalf("ctrlID = %q must never fail parsing, got %v", value, err)
	}
	return s.BGCtrlDefs[0].CtrlIDs, s.BGCtrlDefs[0].Controllers[0].CtrlIDs
}

// Expected lists follow Ikemen GO's readI32CsvForStage + Atoi (common.go).
func TestParse_BGCtrlCtrlIDs_ReadsLenientCommaList(t *testing.T) {
	cases := map[string]struct {
		value string
		want  []int
	}{
		"single":                 {"7", []int{7}},
		"pair":                   {"7,8", []int{7, 8}},
		"spaces after commas":    {"1, 2, 3", []int{1, 2, 3}},
		"minus one":              {"-1", []int{-1}},
		"explicit plus sign":     {"+4", []int{4}},
		"trailing garbage":       {"3x", []int{3}},
		"not a number":           {"abc", []int{0}},
		"empty pieces skipped":   {"1,,2", []int{1, 2}},
		"stops after whitespace": {"1, 2 3, 4", []int{1, 2}},
		"space before comma":     {"3 , 4", []int{3}},
		"more than ten":          {"1,2,3,4,5,6,7,8,9,10,11,12", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			group, ctrl := ctrlIDsOf(t, c.value)
			if !reflect.DeepEqual(group, c.want) {
				t.Errorf("group CtrlIDs = %#v, want %#v", group, c.want)
			}
			if !reflect.DeepEqual(ctrl, c.want) {
				t.Errorf("controller CtrlIDs = %#v, want %#v", ctrl, c.want)
			}
		})
	}
}

func TestParse_BGCtrlCtrlIDs_AbsentOrEmptyIsNil(t *testing.T) {
	for _, value := range []string{"", " , ,"} {
		group, ctrl := ctrlIDsOf(t, value)
		if group != nil || ctrl != nil {
			t.Errorf("ctrlID = %q: got %#v and %#v, want nil", value, group, ctrl)
		}
	}
	s, err := Parse(strings.NewReader("[BGCtrlDef g]\nlooptime = 5\n[BGCtrl 1]\ntype = visible\n"))
	if err != nil {
		t.Fatal(err)
	}
	if s.BGCtrlDefs[0].CtrlIDs != nil || s.BGCtrlDefs[0].Controllers[0].CtrlIDs != nil {
		t.Errorf("absent key must leave CtrlIDs nil, got %+v", s.BGCtrlDefs[0])
	}
}

func TestParse_BGCtrlCtrlIDs_SignAloneOrSpacedReadsZero(t *testing.T) {
	for value, want := range map[string][]int{"-": {0}, "- 3": {0}} {
		group, _ := ctrlIDsOf(t, value)
		if !reflect.DeepEqual(group, want) {
			t.Errorf("ctrlID = %q: got %#v, want %#v", value, group, want)
		}
	}
}

func TestBGCtrl_JSON_CtrlIDsKeyIsAnArrayOrNull(t *testing.T) {
	out, err := json.Marshal(BGCtrlDef{CtrlIDs: []int{7, 8}, Controllers: []BGCtrl{{Type: "visible"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"ctrlIds":[7,8]`, `"ctrlIds":null`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("%s missing from %s", want, out)
		}
	}
}

// repeatedKeysStage repeats every typed key of a [BGCtrlDef] and a [BGCtrl]
// section. Ikemen GO keeps the first occurrence of a key in a section
// (IniSection.Parse, src/common.go:1085-1088 @ 54d4148a).
const repeatedKeysStage = `[BGCtrlDef Door]
ctrlID = 1
looptime = 10
ctrlID = 2
looptime = 20

[BGCtrl Open]
type = Visible
time = 5
ctrlID = 3
value = 0
type = Enable
time = 1, 2, 3
ctrlID =
time = oops
value = 1
`

func TestParse_BGCtrlRepeatedKeys_FirstOccurrenceWins(t *testing.T) {
	s := mustParseBytes(t, []byte(repeatedKeysStage))

	def := s.BGCtrlDefs[0]
	if !reflect.DeepEqual(def.CtrlIDs, []int{1}) || def.LoopTime != 10 {
		t.Errorf("group: expected ctrlIDs [1] and looptime 10, got %v and %d", def.CtrlIDs, def.LoopTime)
	}
	c := def.Controllers[0]
	if c.Type != "visible" || c.Time != 5 || !reflect.DeepEqual(c.CtrlIDs, []int{3}) {
		t.Errorf("controller: expected type visible, time 5, ctrlIDs [3], got %q, %d, %v", c.Type, c.Time, c.CtrlIDs)
	}
	want := []BGCtrlParam{{Key: "value", Value: "0"}, {Key: "value", Value: "1"}}
	if !reflect.DeepEqual(c.Params, want) {
		t.Errorf("params: expected %v (no later time list), got %v", want, c.Params)
	}
}

func TestParse_BGCtrlFirstTimeIsAList_LaterSingleTimeIgnored(t *testing.T) {
	s := mustParseBytes(t, []byte("[BGCtrlDef]\n[BGCtrl]\ntype = visible\ntime = 1, 2, 3\ntime = 9\n"))

	c := s.BGCtrlDefs[0].Controllers[0]
	want := []BGCtrlParam{{Key: "time", Value: "1, 2, 3"}}
	if c.Time != 0 || !reflect.DeepEqual(c.Params, want) {
		t.Errorf("expected Time 0 and the list kept in Params, got %d and %v", c.Time, c.Params)
	}
}

// Ikemen GO reads time and looptime with Atoi, which stops at the '.'
// (src/common.go:191-224 @ 54d4148a).
func TestParse_BGCtrlDecimalTimes_ReadWholePart(t *testing.T) {
	s, err := Parse(strings.NewReader("[BGCtrlDef x]\nlooptime = 10.5\n[BGCtrl 1]\ntime = 7.9\n"))
	if err != nil {
		t.Fatal(err)
	}
	def := s.BGCtrlDefs[0]
	if def.LoopTime != 10 || def.Controllers[0].Time != 7 {
		t.Errorf("LoopTime/Time = %d/%d, want 10/7", def.LoopTime, def.Controllers[0].Time)
	}
}

// An explicit "looptime = 0" is not a missing key: Ikemen GO keeps the
// controllers of such a group from ever firing (stage.go:1832 @ 54d4148a).
func TestParse_BGCtrlDefLoopTime_TellsAnExplicitZeroFromNoKey(t *testing.T) {
	src := "[BGCtrlDef a]\nlooptime = 0\n[BGCtrlDef b]\n[BGCtrlDef c]\nlooptime =\n[BGCtrlDef d]\nlooptime = 7\n[BGCtrlDef e]\nlooptime = abc\n"
	s, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		loop int
		zero bool
	}{{0, true}, {0, false}, {0, false}, {7, false}, {0, true}}
	for i, w := range want {
		if g := s.BGCtrlDefs[i]; g.LoopTime != w.loop || g.ZeroLoopTime != w.zero {
			t.Errorf("group %d: LoopTime %d, ZeroLoopTime %v; want %d, %v", i, g.LoopTime, g.ZeroLoopTime, w.loop, w.zero)
		}
	}
}
