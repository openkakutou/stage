package stage

import "testing"

// Expected values are derived by hand from Ikemen GO's Atoi and Atof
// (src/common.go:191-270 @ 54d4148a).

func TestAtoi_ReadsLeadingDigitsLikeIkemenAtoi(t *testing.T) {
	cases := map[string]int{
		"":                        0,
		"abc":                     0,
		"  42  ":                  42,
		"+7":                      7,
		"-7":                      -7,
		"3x":                      3,
		"-":                       0,
		"12.9":                    12,
		"222\x81\x40\x81\x40":     222,
		"2147483647":              2147483647,
		"2147483648":              2147483647,
		"99999999999999999999999": 2147483647,
		"-2147483648":             -2147483648,
		"-2147483649":             -2147483648,
	}
	for in, want := range cases {
		if got := atoi(in); got != want {
			t.Errorf("atoi(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestAtof_ReadsLeadingNumberLikeIkemenAtof(t *testing.T) {
	cases := map[string]float64{
		"":          0,
		"abc":       0,
		" 2.5 ":     2.5,
		"2.5x":      2.5,
		"1.2.3":     1.2,
		".5":        0.5,
		"-0.25":     -0.25,
		"+3":        3,
		"1e2":       100,
		"1E2":       100,
		"25e-1":     2.5,
		"2e+1":      20,
		"1e":        1,
		"1e+":       1,
		"1ex":       1,
		"1.5e1x":    15,
		"3\x81\x40": 3,
	}
	for in, want := range cases {
		if got := atof(in); got != want {
			t.Errorf("atof(%q) = %v, want %v", in, got, want)
		}
	}
}

// Decision 015 point 6 records both gaps from Ikemen GO.
func TestAtof_KnownGapsFromIkemenGO_PinnedByDecision015(t *testing.T) {
	// Ikemen GO reads "-1e-2" as -100 (it takes the exponent's sign from the
	// wrong byte); atof reads -0.01.
	if got := atof("-1e-2"); got != -0.01 {
		t.Errorf("atof(-1e-2) = %v, want -0.01", got)
	}
	// Ikemen GO reads an overflow as +Inf; atof reads 0.
	if got := atof("1e999"); got != 0 {
		t.Errorf("atof(1e999) = %v, want 0", got)
	}
}

func TestReadInts_SkipsBlankPartsAndIgnoresExtraOnes(t *testing.T) {
	a, b := 1, 2
	readInts(" 5x , ,9", &a, &b)
	if a != 5 || b != 2 {
		t.Errorf("a,b = %d,%d, want 5,2", a, b)
	}
}

func TestReadIntsForStage_StopsAfterAPartWithInnerWhitespace(t *testing.T) {
	a, b, c := 1, 2, 3
	readIntsForStage("  4 , 5,6", &a, &b, &c)
	if a != 4 || b != 2 || c != 3 {
		t.Errorf("a,b,c = %d,%d,%d, want 4,2,3 (the list stops after \"4 \")", a, b, c)
	}
}

func TestReadIntsForStage_KeepsFieldOfEmptyPart(t *testing.T) {
	a, b, c := 1, 2, 3
	readIntsForStage("0,8,,A1", &a, &b, &c)
	if a != 0 || b != 8 || c != 3 {
		t.Errorf("a,b,c = %d,%d,%d, want 0,8,3", a, b, c)
	}
}

func TestReadFloatsForStage_StopsAfterAPartWithInnerWhitespace(t *testing.T) {
	a, b := 1.0, 2.0
	readFloatsForStage("0.5 , 7", &a, &b)
	if a != 0.5 || b != 2 {
		t.Errorf("a,b = %v,%v, want 0.5,2", a, b)
	}
}
