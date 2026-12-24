package stage

import (
	"strings"
	"testing"
)

func TestScaling_ZeroValue_AllFieldsZero(t *testing.T) {
	var sc Scaling

	if sc.DepthToScreen != 0 || sc.TopZ != 0 || sc.BottomZ != 0 || sc.TopScale != 0 || sc.BottomScale != 0 {
		t.Errorf("expected zero-value Scaling to have all fields at 0, got %+v", sc)
	}
}

func TestScaling_WithValues_PreservesAssignedFieldValues(t *testing.T) {
	// topz/topscale and botz/botscale are deliberately asymmetric (0/1 vs.
	// 50/1.2) so a field-swap bug between the top and bottom pair would be
	// caught rather than passing by coincidence.
	sc := Scaling{
		DepthToScreen: 0.5,
		TopZ:          0,
		BottomZ:       50,
		TopScale:      1,
		BottomScale:   1.2,
	}

	if sc.DepthToScreen != 0.5 {
		t.Errorf("expected DepthToScreen 0.5, got %v", sc.DepthToScreen)
	}
	if sc.TopZ != 0 {
		t.Errorf("expected TopZ 0, got %v", sc.TopZ)
	}
	if sc.BottomZ != 50 {
		t.Errorf("expected BottomZ 50, got %v", sc.BottomZ)
	}
	if sc.TopScale != 1 {
		t.Errorf("expected TopScale 1, got %v", sc.TopScale)
	}
	if sc.BottomScale != 1.2 {
		t.Errorf("expected BottomScale 1.2, got %v", sc.BottomScale)
	}
}

// Ikemen GO reads an absent [Scaling] as depthtoscreen 1, topscale 1, botscale 1
// (camera.go:90 @ 54d4148a); a stage given a model by an editor, with zeros there,
// was black in the real program. A save writes the section only when it holds
// something else.
func TestScaling_AbsentIsIkemenGODefaults_AndASaveOmitsTheDefaults(t *testing.T) {
	if got := mustParseString(t, "[BGdef]\nmodel = a.glb\n").Scaling; got != DefaultScaling() {
		t.Fatalf("absent [Scaling] read as %+v", got)
	}
	stage := mustParseString(t, "[BGdef]\nmodel = a.glb\n")
	var out strings.Builder
	if err := Serialize(&out, stage); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "[Scaling]") {
		t.Errorf("the default scaling was written:\n%s", out.String())
	}

	stage.Scaling.TopScale = 0.5
	out.Reset()
	if err := Serialize(&out, stage); err != nil {
		t.Fatal(err)
	}
	back := mustParseString(t, out.String())
	if !strings.Contains(out.String(), "[Scaling]") || back.Scaling != stage.Scaling {
		t.Errorf("a chosen scaling did not survive:\n%s\n%+v", out.String(), back.Scaling)
	}
}
