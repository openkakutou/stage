package guard

import (
	"errors"
	"strings"
	"testing"
)

func failure(err error) any { return map[string]any{"error": err.Error()} }

func TestRecover_PanicBecomesFailureNamingCallAndValue(t *testing.T) {
	got := Recover("placeBGElements", failure, func() any { panic("boom") })

	obj, ok := got.(map[string]any)
	if !ok {
		t.Fatalf("got %T, want the failure shape", got)
	}
	msg, _ := obj["error"].(string)
	want := "OpenKakutouStage.placeBGElements: internal panic: boom"
	if msg != want {
		t.Errorf("error = %q, want %q", msg, want)
	}
}

func TestRecover_ErrorPanicValueIsKept(t *testing.T) {
	got := Recover("load", failure, func() any { panic(errors.New("index out of range")) })

	msg, _ := got.(map[string]any)["error"].(string)
	if !strings.Contains(msg, "index out of range") {
		t.Errorf("error = %q, want the panic error text", msg)
	}
}

func TestRecover_NormalResultIsReturnedUnchanged(t *testing.T) {
	want := map[string]any{"stage": "{}", "error": nil}
	got := Recover("load", failure, func() any { return want })

	obj, ok := got.(map[string]any)
	if !ok || obj["stage"] != "{}" || obj["error"] != nil {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRecover_FailureShapeIsTheCallsOwn(t *testing.T) {
	arrayFailure := func(err error) any { return []any{map[string]any{"pixels": nil, "error": err.Error()}} }
	got := Recover("resolveSprites", arrayFailure, func() any { panic("boom") })

	rows, ok := got.([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("got %v, want the call's own array shape", got)
	}
}
