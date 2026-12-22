package stage

import (
	"strings"
	"testing"
)

// model3DStage is a model stage with the placement of the Marvel vs Capcom 2
// stages of the corpus: offset 0,-0.15,-0.7 and no camera key, and a written
// zoffset Ikemen GO ignores.
const model3DStage = "[StageInfo]\nzoffset = 7\n[BGdef]\nmodel = s.glb\n[Model]\noffset = 0,-0.15,-0.7\n"

func TestParse_ModelStage_ResolvedZOffsetIsTheOneWorkedOutFromTheModel(t *testing.T) {
	// Worked by hand, H = 240: tan(20 deg) = 0.36397, posMul = 0.36397*0.7/120
	// = 0.0021232, zoffset = 120 + 0.15/0.0021232 = 190.65, truncated to 190.
	s := mustParseString(t, model3DStage)
	if s.BGdef.ResolvedZOffset != 190 {
		t.Errorf("ResolvedZOffset = %d, want 190", s.BGdef.ResolvedZOffset)
	}
	if s.BGdef.ZOffset != 7 {
		t.Errorf("ZOffset = %d, want the written 7", s.BGdef.ZOffset)
	}
}

func TestParse_ModelStage_YShiftFovAndLocalCoordMoveTheGround(t *testing.T) {
	// yshift 0.5 takes 0.5*120 = 60 off 190.65: 130.65 -> 130.
	shifted := mustParseString(t, "[Camera]\nyshift = 0.5\n"+model3DStage)
	if shifted.BGdef.ResolvedZOffset != 130 {
		t.Errorf("yshift 0.5: ResolvedZOffset = %d, want 130", shifted.BGdef.ResolvedZOffset)
	}
	// fov 30: tan(15 deg) = 0.267949, posMul = 0.0015630, 120 + 95.97 = 215.97 -> 215.
	narrow := mustParseString(t, "[Camera]\nfov = 30\n"+model3DStage)
	if narrow.BGdef.ResolvedZOffset != 215 {
		t.Errorf("fov 30: ResolvedZOffset = %d, want 215", narrow.BGdef.ResolvedZOffset)
	}
	// localcoord height 480 doubles H: 240 + 0.15/(0.36397*0.7/240) = 240 + 141.30 = 381.
	tall := mustParseString(t, "[StageInfo]\nlocalcoord = 640,480\n"+strings.TrimPrefix(model3DStage, "[StageInfo]\n"))
	if tall.BGdef.ResolvedZOffset != 381 {
		t.Errorf("localcoord 640,480: ResolvedZOffset = %d, want 381", tall.BGdef.ResolvedZOffset)
	}
}

func TestParse_ModelStage_HiresAndScaleDoNotChangeTheModelGround(t *testing.T) {
	src := strings.Replace(model3DStage, "zoffset = 7\n", "zoffset = 7\nhires = 1\nxscale = 0.5\nyscale = 0.5\n", 1)
	s := mustParseString(t, src)
	if s.BGdef.ResolvedZOffset != 190 {
		t.Errorf("ResolvedZOffset = %d, want 190", s.BGdef.ResolvedZOffset)
	}
}

func TestParse_ModelStage_ZOffsetLinkAddsToTheModelGround(t *testing.T) {
	src := "[StageInfo]\nzoffsetlink = 3\n" + strings.TrimPrefix(model3DStage, "[StageInfo]\n") +
		"[BG floor]\ntype = normal\nid = 3\nstart = 0,10\n"
	s := mustParseString(t, src)
	if s.BGdef.ResolvedZOffset != 200 {
		t.Errorf("ResolvedZOffset = %d, want 190 + 10", s.BGdef.ResolvedZOffset)
	}
}

func TestParse_ModelFileWithoutModelSection_KeepsTheWrittenZOffset(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nzoffset = 7\n[BGdef]\nmodel = s.glb\n")
	if s.BGdef.ResolvedZOffset != 7 {
		t.Errorf("ResolvedZOffset = %d, want the written 7", s.BGdef.ResolvedZOffset)
	}
}

func TestParse_ModelSectionWithoutModelFile_KeepsTheWrittenZOffset(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nzoffset = 7\n[Model]\noffset = 0,-0.15,-0.7\n")
	if s.BGdef.ResolvedZOffset != 7 {
		t.Errorf("ResolvedZOffset = %d, want the written 7", s.BGdef.ResolvedZOffset)
	}
}

func TestParse_ModelStageWithNoDepthOffset_KeepsTheWrittenZOffset(t *testing.T) {
	// offset z 0 divides by zero in Ikemen GO's formula, which has no integer.
	s := mustParseString(t, "[StageInfo]\nzoffset = 7\n[BGdef]\nmodel = s.glb\n[Model]\n")
	if s.BGdef.ResolvedZOffset != 7 {
		t.Errorf("ResolvedZOffset = %d, want the written 7", s.BGdef.ResolvedZOffset)
	}
}

func TestParse_2DStage_KeepsItsZOffsetAndHasNo3DDefaults(t *testing.T) {
	s := mustParseString(t, "[StageInfo]\nzoffset = 200\n[BGdef]\nspr = s.sff\n")
	if s.BGdef.ResolvedZOffset != 200 {
		t.Errorf("ResolvedZOffset = %d, want 200", s.BGdef.ResolvedZOffset)
	}
	if s.BGdef.FOV != 0 || s.BGdef.Near != 0 || s.BGdef.Far != 0 || s.Model.ScaleX != 0 {
		t.Errorf("a 2D stage got 3D defaults: %+v %+v", s.BGdef, s.Model)
	}
}

func TestParse_ModelStage_AbsentKeysTakeIkemenGOsDefaults(t *testing.T) {
	s := mustParseString(t, "[BGdef]\nmodel = s.glb\n")
	if s.BGdef.FOV != 40 || s.BGdef.Near != 0.1 || s.BGdef.Far != 10000 || s.BGdef.YShift != 0 {
		t.Errorf("fov, near, far, yshift = %v, %v, %v, %v, want 40, 0.1, 10000, 0", s.BGdef.FOV, s.BGdef.Near, s.BGdef.Far, s.BGdef.YShift)
	}
	if s.Model.ScaleX != 1 || s.Model.ScaleY != 1 || s.Model.ScaleZ != 1 {
		t.Errorf("scale = %v,%v,%v, want 1,1,1", s.Model.ScaleX, s.Model.ScaleY, s.Model.ScaleZ)
	}
	if s.Written3D != (Written3DKeys{}) {
		t.Errorf("Written3D = %+v, want nothing written", s.Written3D)
	}
}

func TestParse_ModelStage_WrittenKeysKeepTheirValuesZeroIncluded(t *testing.T) {
	src := "[Camera]\nfov = 0\nnear = 2\nfar = 0\nyshift = 0\n[BGdef]\nmodel = s.glb\n[Model]\nscale = 3,4,5\noffset = 0,0,0\n"
	s := mustParseString(t, src)
	if s.BGdef.FOV != 0 || s.BGdef.Near != 2 || s.BGdef.Far != 0 || s.Model.ScaleX != 3 || s.Model.ScaleZ != 5 {
		t.Errorf("written values lost: %+v %+v", s.BGdef, s.Model)
	}
	want := Written3DKeys{ModelSection: true, ModelOffset: true, ModelScale: true, Near: true, Far: true, FOV: true, YShift: true}
	if s.Written3D != want {
		t.Errorf("Written3D = %+v, want %+v", s.Written3D, want)
	}
}

// hasKey tells whether a line of text starts with the key, as "key = value".
func hasKey(text, key string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, key+" =") {
			return true
		}
	}
	return false
}

func TestSerialize_ModelStageRead_WritesNoKeyThatWasAbsent(t *testing.T) {
	out := serializeToString(t, mustParseString(t, "[BGdef]\nmodel = s.glb\n"))
	if strings.Contains(out, "[Model]") {
		t.Errorf("output holds a [Model] section, which was absent:\n%s", out)
	}
	for _, unwanted := range []string{"near", "far", "fov", "yshift", "offset", "scale"} {
		if hasKey(out, unwanted) {
			t.Errorf("output holds %q, which was absent:\n%s", unwanted, out)
		}
	}
}

func TestSerialize_ModelStageRead_KeepsWhatWasWrittenAndTheResolvedGround(t *testing.T) {
	src := "[StageInfo]\nzoffset = 7\n[Camera]\nfov = 40\n[BGdef]\nmodel = s.glb\n[Model]\noffset = 0,-0.15,-0.7\n"
	out := serializeToString(t, mustParseString(t, src))
	for _, wanted := range []string{"zoffset = 7", "fov = 40", "[Model]", "offset = 0,-0.15,-0.7"} {
		if !strings.Contains(out, wanted) {
			t.Errorf("output lacks %q:\n%s", wanted, out)
		}
	}
	for _, unwanted := range []string{"near", "far", "yshift", "scale"} {
		if hasKey(out, unwanted) {
			t.Errorf("output holds %q, which was absent:\n%s", unwanted, out)
		}
	}
	again := mustParseString(t, out)
	if again.BGdef.ResolvedZOffset != 190 {
		t.Errorf("ResolvedZOffset after a save = %d, want 190", again.BGdef.ResolvedZOffset)
	}
}

func TestSerialize_ModelStageEditedOffDefault_WritesTheEditedKey(t *testing.T) {
	s := mustParseString(t, "[BGdef]\nmodel = s.glb\n")
	s.BGdef.FOV = 50
	s.Model.ScaleX, s.Model.ScaleY, s.Model.ScaleZ = 2, 2, 2
	out := serializeToString(t, s)
	for _, wanted := range []string{"fov = 50", "scale = 2,2,2"} {
		if !strings.Contains(out, wanted) {
			t.Errorf("output lacks %q:\n%s", wanted, out)
		}
	}
	if hasKey(out, "near") || hasKey(out, "yshift") {
		t.Errorf("output holds an unedited absent key:\n%s", out)
	}
}

func TestSerializeDef_ModelStage_UneditedIsIdenticalAndEditedKeepsTheWrittenZOffset(t *testing.T) {
	src := model3DStage
	unedited := mustParseString(t, src)
	got, err := SerializeDef([]byte(src), unedited)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != src {
		t.Errorf("unedited save changed the file:\n%s", got)
	}
	edited := unedited
	edited.Name = "Renamed"
	got, err = SerializeDef([]byte(src), edited)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if !strings.Contains(text, "zoffset = 7") {
		t.Errorf("edited save lost the written zoffset:\n%s", text)
	}
	for _, unwanted := range []string{"near", "far", "fov", "yshift", "scale"} {
		if hasKey(text, unwanted) {
			t.Errorf("edited save wrote %q, which was absent:\n%s", unwanted, text)
		}
	}
}
