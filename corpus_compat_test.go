package stage

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// stageCorpusDirEnv names the environment variable a caller sets to point
// at a local, machine-specific corpus of real .def stage files to scan —
// see .vibe/fixture-sources.md's "Local real-stage corpus" section. Never
// hardcode that path itself here: the corpus scan below is entirely
// skipped when this variable is unset, so this package's normal test run
// (CI included) never depends on it. Mirrors the identical convention the
// sibling `sff` repo's own corpus_compat_test.go established.
const stageCorpusDirEnv = "STAGE_CORPUS_DIR"

// TestCorpusCompat_RealDefFiles_ParseSuccessRate is the fixture-driven
// compatibility scan backlog item 007 asks for: every real, unmodified
// .def stage file under STAGE_CORPUS_DIR is parsed, then checked for two
// separate round-trip guarantees an unmodified real file must satisfy —
// Document's byte-exact preservation and SerializeDef's byte-exact save of
// an unedited stage. Any failure in any of the three checks fails the test
// loudly instead of being silently ignored, so a corpus file that hits a
// gap is caught here rather than shipping quietly broken.
//
// Skipped by default: this depends on a local, machine-specific corpus
// (see .vibe/fixture-sources.md) that is never vendored into this repo or
// available in CI.
func TestCorpusCompat_RealDefFiles_ParseSuccessRate(t *testing.T) {
	corpusDir := os.Getenv(stageCorpusDirEnv)
	if corpusDir == "" {
		t.Skipf("%s not set — skipping real-file corpus compatibility scan (see .vibe/fixture-sources.md)", stageCorpusDirEnv)
	}

	var files []string
	err := filepath.WalkDir(corpusDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".def") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking corpus directory %q: %v", corpusDir, err)
	}
	if len(files) == 0 {
		t.Fatalf("no .def files found under %q", corpusDir)
	}

	var parseFailures, docFailures, serializeFailures []string
	parsed := 0
	ctrlTypeCounts := map[string]int{}
	ctrlDefCount, ctrlCount := 0, 0
	trailingTextFiles := map[string]int{}
	transCounts := map[string]int{}
	var blendFailures []string
	imageKeyCounts := map[string]int{}

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			parseFailures = append(parseFailures, fmt.Sprintf("%s: reading: %v", path, err))
			continue
		}

		for key := range keysWithTrailingText(data) {
			trailingTextFiles[key]++
		}

		s, err := Parse(bytes.NewReader(data))
		if err != nil {
			parseFailures = append(parseFailures, fmt.Sprintf("%s: %v", path, err))
			continue
		}
		parsed++
		for key := range imageSectionKeys(data) {
			imageKeyCounts[key]++
		}
		for _, el := range s.Elements {
			if el.Trans != nil {
				transCounts[strings.ToLower(*el.Trans)]++
			}
			blend := ResolveBGBlend(el, s.Animations[el.ActionNumber], 0)
			outOfRange := blend.Src < 0 || blend.Src > 255 || blend.Dst < 0 || blend.Dst > 255
			if outOfRange || blend.Src+blend.Dst == 256 {
				blendFailures = append(blendFailures, fmt.Sprintf("%s: layer %s resolves to %d,%d", path, el.Name, blend.Src, blend.Dst))
			}
		}
		for _, def := range s.BGCtrlDefs {
			ctrlDefCount++
			for _, c := range def.Controllers {
				ctrlCount++
				ctrlTypeCounts[c.Type]++
			}
		}

		doc, err := ParseDocument(bytes.NewReader(data))
		if err != nil {
			docFailures = append(docFailures, fmt.Sprintf("%s: %v", path, err))
		} else {
			var buf bytes.Buffer
			if err := doc.Serialize(&buf); err != nil {
				docFailures = append(docFailures, fmt.Sprintf("%s: serializing: %v", path, err))
			} else if !bytes.Equal(buf.Bytes(), data) {
				docFailures = append(docFailures, fmt.Sprintf("%s: not byte-exact (got %d bytes, want %d)", path, buf.Len(), len(data)))
			}
		}

		out, err := SerializeDef(data, s)
		if err != nil {
			serializeFailures = append(serializeFailures, fmt.Sprintf("%s: %v", path, err))
		} else if !bytes.Equal(out, data) {
			serializeFailures = append(serializeFailures, fmt.Sprintf("%s: not byte-exact on an unmodified save (got %d bytes, want %d)", path, len(out), len(data)))
		}

		if s.BGdef.ModelFile != "" {
			serializeFailures = append(serializeFailures, freshSaveChangesModelStage(path, s)...)
		}
	}

	successRate := 0.0
	if len(files) > 0 {
		successRate = 100 * float64(parsed) / float64(len(files))
	}
	t.Logf("corpus scan: %d files under %s — %d parsed (%.1f%%), %d parse failures, %d Document round-trip failures, %d SerializeDef round-trip failures",
		len(files), corpusDir, parsed, successRate, len(parseFailures), len(docFailures), len(serializeFailures))

	t.Logf("corpus BGCtrl: %d BGCtrlDef groups, %d BGCtrl blocks, per type: %v", ctrlDefCount, ctrlCount, ctrlTypeCounts)

	t.Logf("corpus [Shadow] and [Reflection] sections and keys, name -> file count: %s", formatCounts(imageKeyCounts))

	t.Logf("corpus layers per trans word: %s", formatCounts(transCounts))

	t.Logf("corpus numbers with trailing text, key -> file count: %s", formatCounts(trailingTextFiles))

	report := func(label string, failures []string) {
		if len(failures) == 0 {
			return
		}
		max := len(failures)
		if max > 20 {
			max = 20
		}
		t.Errorf("%d %s (showing up to %d):\n%s", len(failures), label, max, strings.Join(failures[:max], "\n"))
	}
	report("layer(s) resolved to blend factors Ikemen GO cannot hold", blendFailures)
	report("file(s) failed to parse with an undocumented error", parseFailures)
	report("file(s) failed the Document byte-exact round trip", docFailures)
	report("file(s) failed the SerializeDef byte-exact round trip on an unmodified save", serializeFailures)
}

// numericKeys are the keys Parse reads as numbers, lower-cased: the keys of
// parseCameraKey, parseBoundKey, parsePlayerInfoKey, parseScalingKey,
// parseModelKey, parseBGElementKey, parseBGCtrlDefKey and parseBGCtrlKey, plus
// the BGCtrl parameters ResolveBGCtrlState reads. Keep them in step.
var numericKeys = map[string]bool{
	"zoffset": true, "zoffsetlink": true, "localcoord": true, "xscale": true, "yscale": true,
	"boundleft": true, "boundright": true, "boundhigh": true, "boundlow": true,
	"startx": true, "starty": true, "tension": true, "verticalfollow": true, "floortension": true, "tensionlow": true, "tensionhigh": true,
	"overdrawhigh": true, "overdrawlow": true, "cuthigh": true, "cutlow": true, "yscrollspeed": true,
	"startzoom": true, "zoomindelay": true, "zoominspeed": true, "zoomoutspeed": true, "boundhighzoomdelta": true,
	"verticalfollowzoomdelta": true, "tensionvel": true, "autocenter": true, "partnerspacing": true,
	"lowestcap": true, "zboundtop": true, "zboundbot": true, "autozoom": true, "zoomout": true, "zoomin": true,
	"near": true, "far": true, "fov": true, "yshift": true,
	"screenleft": true, "screenright": true, "leftbound": true, "rightbound": true,
	"topbound": true, "botbound": true, "p1startz": true, "p2startz": true,
	"p3startz": true, "p4startz": true, "p5startz": true, "p6startz": true,
	"p7startz": true, "p8startz": true, "environmentintensity": true,
	"depthtoscreen": true, "topz": true, "botz": true, "topscale": true, "botscale": true,
	"id": true, "spriteno": true, "actionno": true, "layerno": true, "start": true,
	"delta": true, "tile": true, "tilespacing": true, "scalestart": true, "scaledelta": true,
	"yscalestart": true, "yscaledelta": true, "alpha": true, "mask": true, "window": true, "maskwindow": true, "windowdelta": true, "positionlink": true,
	"bgclearcolor": true, "debugbg": true,
	"looptime": true, "time": true, "ctrlid": true, "value": true, "x": true, "y": true,
}

func init() {
	for player := 1; player <= 8; player++ {
		for _, key := range []string{"startx", "starty", "facing"} {
			numericKeys[fmt.Sprintf("p%d%s", player, key)] = true
		}
	}
}

// leadingNumber matches the number a comma part starts with. A non-empty part
// without one ("A1") reads as 0, which counts as trailing text too.
var leadingNumber = regexp.MustCompile(`^[-+]?(\d+\.?\d*|\.\d+)`)

// keysWithTrailingText returns the numeric keys of the .def text in data
// that carry at least one part with text after its number.
func keysWithTrailingText(data []byte) map[string]bool {
	found := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := parseStageKeyValueLine(stripStageComment(line))
		if !ok {
			continue
		}
		key = strings.ToLower(key)
		if !numericKeys[key] {
			continue
		}
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			number := leadingNumber.FindString(part)
			if part != "" && strings.TrimSpace(part[len(number):]) != "" {
				found[key] = true
			}
		}
	}
	return found
}

// formatCounts renders counts as "key=n" pairs sorted by key.
func formatCounts(counts map[string]int) string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, len(keys))
	for i, key := range keys {
		pairs[i] = fmt.Sprintf("%s=%d", key, counts[key])
	}
	return strings.Join(pairs, " ")
}

// freshSaveChangesModelStage writes s afresh (Serialize), reads it back and
// reports what the save changed on a model stage: the ground line Ikemen GO
// uses, or which 3D keys the file writes (a save must add none).
func freshSaveChangesModelStage(path string, s Stage) []string {
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		return []string{fmt.Sprintf("%s: serializing a model stage: %v", path, err)}
	}
	again, err := Parse(&buf)
	if err != nil {
		return []string{fmt.Sprintf("%s: parsing a model stage's fresh save: %v", path, err)}
	}
	var failures []string
	if again.BGdef.ResolvedZOffset != s.BGdef.ResolvedZOffset {
		failures = append(failures, fmt.Sprintf("%s: a fresh save moves the ground line from %d to %d", path, s.BGdef.ResolvedZOffset, again.BGdef.ResolvedZOffset))
	}
	if again.Written3D != s.Written3D {
		failures = append(failures, fmt.Sprintf("%s: a fresh save changes the 3D keys written: %+v, was %+v", path, again.Written3D, s.Written3D))
	}
	return failures
}

// imageSectionKeys returns the "[Shadow]" and "[Reflection]" sections of the
// .def text in data, and their keys as "section.key", all lower case: the
// first section of each name, as Parse reads it.
func imageSectionKeys(data []byte) map[string]bool {
	found := map[string]bool{}
	seen := map[string]bool{}
	section := ""
	for _, line := range strings.Split(string(data), "\n") {
		line = stripStageComment(line)
		if strings.HasPrefix(line, "[") {
			section = strings.ToLower(strings.TrimSpace(strings.Trim(line, "[]")))
			if section != "shadow" && section != "reflection" {
				section = ""
				continue
			}
			if seen[section] {
				section = ""
				continue
			}
			seen[section] = true
			found["["+section+"]"] = true
			continue
		}
		key, _, ok := parseStageKeyValueLine(line)
		if section != "" && ok {
			found[section+"."+strings.ToLower(key)] = true
		}
	}
	return found
}
