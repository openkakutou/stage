package stage

import (
	"strconv"
	"strings"
)

// Versions reads MugenVersion and IkemenVersion as Ikemen GO does
// (src/common.go:931-965 @ 54d4148a): mugen is {1, 0}, {1, 1}, or {0, 5} for
// any other text and none; ikemen is the numbers of the first three parts, up to
// the first that is not one, {0, 0, 0} for none.
//
// Ikemen GO then changes them with the files the stage names, which are not read
// here: a sprite sheet of version 2.01 makes mugen {1, 1}, and a 3D model makes
// an ikemen of 0.0 {1, 0} (src/stage.go:1471-1505).
func (s Stage) Versions() (mugen [2]int, ikemen [3]int) {
	return readMugenVersion(s.MugenVersion), readIkemenVersion(s.IkemenVersion)
}

func readMugenVersion(text string) [2]int {
	other := [2]int{0, 5}
	var version [2]int
	for i, part := range strings.Split(text, ".") {
		if i >= len(version) {
			break
		}
		n, ok := versionPart(part)
		if !ok {
			return other
		}
		version[i] = n
	}
	if version != [2]int{1, 0} && version != [2]int{1, 1} {
		return other
	}
	return version
}

func readIkemenVersion(text string) [3]int {
	var version [3]int
	for i, part := range strings.Split(text, ".") {
		if i >= len(version) {
			break
		}
		n, ok := versionPart(part)
		if !ok {
			break
		}
		version[i] = n
	}
	return version
}

func versionPart(text string) (n int, ok bool) {
	parsed, err := strconv.ParseUint(strings.TrimSpace(text), 10, 16)
	if err != nil {
		return 0, false
	}
	return int(parsed), true
}

// oldMugenStage is whether a stage's [Info] versions make Ikemen GO floor the
// camera for its layers by default (src/stage.go:1233-1237 @ 54d4148a).
func oldMugenStage(s Stage) bool {
	mugen, ikemen := s.Versions()
	return ikemen[0] == 0 && ikemen[1] == 0 && mugen[0] != 1
}

// ResolveScaling is the [Scaling] in effect: Ikemen GO reads the section only
// for a stage whose mugenversion is neither 1.0 nor 1.1, or whose ikemenversion
// is 1.0 or more, and keeps its defaults for the others (src/stage.go:1330-1338
// @ 54d4148a). Stage.Scaling holds what the file writes.
func ResolveScaling(s Stage) Scaling {
	mugen, ikemen := s.Versions()
	if mugen[0] == 1 && ikemen[0] < 1 {
		return DefaultScaling()
	}
	return s.Scaling
}
