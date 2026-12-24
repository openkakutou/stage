package stage

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// cvs2london is the shape of the real stage Cvs2 London: its [Info] names a
// stage file for each round.
const cvs2londonInfo = "[Info]\nname = \"Cvs2 London\"\n\nround1def = stages/cvs2london1.def\nround2def = stages/cvs2london2.def\n"

func TestParse_RoundDefsInInfo_ListsEachRoundAndItsFileInOrder(t *testing.T) {
	s := mustParseString(t, cvs2londonInfo)
	want := []RoundDef{{Round: 1, File: "stages/cvs2london1.def"}, {Round: 2, File: "stages/cvs2london2.def"}}
	if !reflect.DeepEqual(s.RoundDefs, want) {
		t.Errorf("RoundDefs = %+v, want %+v", s.RoundDefs, want)
	}
}

func TestParse_RoundDefKey_IsMatchedAsIkemenMatchesIt(t *testing.T) {
	src := "[Info]\nRound3Def = 'quoted.def'\nround10def = \"double.def\"\nround02def = zero.def\n" +
		"rounddef = no-number.def\nround1xdef = bad.def\nxround4def = bad.def\nround5def x = spaced.def\nround6def = \n"
	got := mustParseString(t, src).RoundDefs
	want := []RoundDef{{3, "quoted.def"}, {10, "double.def"}, {2, "zero.def"}, {5, "spaced.def"}, {6, ""}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("RoundDefs = %+v, want %+v", got, want)
	}
}

func TestParse_RoundDefKeyOutsideInfo_IsNotRead(t *testing.T) {
	s := mustParseString(t, "[Info]\nname = a\n[Camera]\nround1def = x.def\n[StageInfo]\nround2def = y.def\n")
	if len(s.RoundDefs) != 0 {
		t.Errorf("RoundDefs = %+v, want none", s.RoundDefs)
	}
}

func TestParse_RoundDefWrittenTwice_KeepsTheFirstLine(t *testing.T) {
	s := mustParseString(t, "[Info]\nround2def = first.def\nround2def = second.def\n")
	want := []RoundDef{{Round: 2, File: "first.def"}}
	if !reflect.DeepEqual(s.RoundDefs, want) {
		t.Errorf("RoundDefs = %+v, want %+v", s.RoundDefs, want)
	}
}

func TestParse_RoundLoop_IsReadAsABoolean(t *testing.T) {
	if !mustParseString(t, "[Info]\nroundloop = 1\n").RoundLoop {
		t.Error("roundloop = 1 not read")
	}
	if mustParseString(t, "[Info]\nroundloop = 0\n").RoundLoop {
		t.Error("roundloop = 0 read as true")
	}
	if mustParseString(t, "[Info]\nname = a\n").RoundLoop {
		t.Error("an absent roundloop read as true")
	}
}

func TestSerialize_RoundDefs_WritesPinnedLinesAndReparses(t *testing.T) {
	s := Stage{Name: "x", RoundDefs: []RoundDef{{1, "a.def"}, {3, "b/c.def"}}, RoundLoop: true}
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatal(err)
	}
	want := "[Info]\nname = \"x\"\nround1def = a.def\nround3def = b/c.def\nroundloop = 1\nmugenversion = 1.1\n\n"
	if !strings.HasPrefix(buf.String(), want) {
		t.Fatalf("output starts:\n%s\nwant prefix:\n%s", buf.String(), want)
	}
	got := mustParseBytes(t, buf.Bytes())
	if !reflect.DeepEqual(got.RoundDefs, s.RoundDefs) || !got.RoundLoop {
		t.Errorf("reparsed RoundDefs/RoundLoop = %+v/%v", got.RoundDefs, got.RoundLoop)
	}
}

func TestSerializeDef_StageWithRoundDefs_UnmodifiedSaveIsByteExact(t *testing.T) {
	src := cvs2londonInfo + "\n[BGDef]\nspr = a.sff\n"
	out, err := SerializeDef([]byte(src), mustParseString(t, src))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != src {
		t.Errorf("got %q, want %q", out, src)
	}
}
