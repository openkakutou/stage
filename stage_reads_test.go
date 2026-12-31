package stage

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestParse_WhatACharacterReadsOfTheStage(t *testing.T) {
	st, err := Parse(strings.NewReader("[StageInfo]\nautoturn = 0\nresetbg = 2\n[Constants]\nSlowDown = 1.5\nslowdown = 7\nother = x\n"))
	if err != nil {
		t.Fatal(err)
	}
	if st.BGdef.AutoTurn == nil || *st.BGdef.AutoTurn || st.BGdef.ResetBG == nil || !*st.BGdef.ResetBG {
		t.Errorf("autoturn, resetbg = %v, %v, want false, true", st.BGdef.AutoTurn, st.BGdef.ResetBG)
	}
	if want := map[string]float64{"slowdown": 1.5, "other": 0}; !reflect.DeepEqual(st.Constants, want) {
		t.Errorf("constants = %v, want %v", st.Constants, want)
	}
	var out bytes.Buffer
	if err := Serialize(&out, st); err != nil {
		t.Fatal(err)
	}
	again, err := Parse(&out)
	if err != nil || !reflect.DeepEqual(again.Constants, st.Constants) || *again.BGdef.AutoTurn || !*again.BGdef.ResetBG {
		t.Errorf("written and read again: %v, %+v (%v)", again.Constants, again.BGdef, err)
	}
}

func TestParse_WithoutTheKeys_LeavesThemOut(t *testing.T) {
	st, err := Parse(strings.NewReader("[StageInfo]\nautoturn =\n"))
	if err != nil || st.BGdef.AutoTurn != nil || st.BGdef.ResetBG != nil || st.Constants != nil {
		t.Errorf("= %v, %v, %v (%v), want none", st.BGdef.AutoTurn, st.BGdef.ResetBG, st.Constants, err)
	}
}
