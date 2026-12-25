package stage

import (
	"reflect"
	"testing"
)

func TestSectionSources_GivesTheLinesOfWhatParseReads(t *testing.T) {
	src := byteOrderMark + `[Info] ; one
name = "a"
name = "b"

; about the sky
[BG sky]
type = normal
Start = 1,2

[Oops
[BGCtrl 0]
type = null
[BGCtrlDef g]
[BGCtrl 1]
type = posset
x = 1
[BG sky]
type = normal
[Begin Action 5]
0,0, 0,0, 1
[Begin Action 5]
0,1, 0,0, 1
[Info]
author = x`
	got := SectionSources([]byte(src))
	want := []SectionSource{
		{"named", "info", 0, 1, 3, []KeySource{{"name", 2}}},
		{"element", "sky", 0, 6, 8, []KeySource{{"type", 7}, {"start", 8}}},
		{"ctrl", "", 0, 11, 12, []KeySource{{"type", 12}}},
		{"ctrldef", "g", 1, 13, 13, []KeySource{}},
		{"ctrl", "", 1, 14, 16, []KeySource{{"type", 15}, {"x", 16}}},
		{"element", "sky", 1, 17, 18, []KeySource{{"type", 18}}},
		{"action", "", 5, 19, 20, []KeySource{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
	if none := SectionSources(nil); none == nil || len(none) != 0 {
		t.Errorf("SectionSources(nil) = %v; want an empty list", none)
	}
}
