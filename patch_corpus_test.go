package stage

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// corpusEdit is one kind of edit of the acceptance criteria, applied to a real
// stage. apply returns false when the stage has nothing to edit (no element,
// no sprite to change...).
type corpusEdit struct {
	name  string
	keys  []string // the keys whose lines may change, lower case; empty for a section edit
	added int      // how many of those lines may be added
	apply func(*Stage) bool
	check func(before, after []string, original Stage) string
}

// firstTyped returns the index of the first element whose keys Ikemen GO reads.
func firstTyped(s Stage, wants func(BGElement) bool) int {
	for i, el := range s.Elements {
		if el.Type != BGElementUntyped && wants(el) {
			return i
		}
	}
	return -1
}

func anyElement(BGElement) bool { return true }

func elementKeyEdit(name, key string, wants func(BGElement) bool, change func(*BGElement)) corpusEdit {
	return corpusEdit{name: name, keys: []string{key}, added: 1, apply: func(s *Stage) bool {
		i := firstTyped(*s, wants)
		if i < 0 {
			return false
		}
		change(&s.Elements[i])
		return true
	}}
}

func stageKeyEdit(name, key string, change func(*Stage)) corpusEdit {
	return corpusEdit{name: name, keys: []string{key}, added: 1, apply: func(s *Stage) bool {
		change(s)
		return true
	}}
}

func corpusEdits() []corpusEdit {
	return []corpusEdit{
		stageKeyEdit("camera bound", "boundleft", func(s *Stage) { s.CameraBounds.Left -= 10 }),
		stageKeyEdit("camera bound high", "boundhigh", func(s *Stage) { s.CameraBounds.High -= 10 }),
		stageKeyEdit("stage bound", "rightbound", func(s *Stage) { s.StageBoundaries.Right += 5 }),
		// Players 3, 5 and 7 start from player 1's place unless they have their own line.
		{name: "player start", keys: []string{"p1startx", "p3startx", "p5startx", "p7startx"}, added: 4, apply: func(s *Stage) bool {
			s.PlayerStarts.Players[0].X += 3
			return true
		}},
		stageKeyEdit("info", "name", func(s *Stage) { s.Name = s.Name + "Zz" }),
		elementKeyEdit("element position", "start", anyElement, func(e *BGElement) { e.StartX += 7 }),
		elementKeyEdit("element sprite", "spriteno", func(e BGElement) bool { return writesSprite(e) }, func(e *BGElement) { e.Sprite.Image++ }),
		elementKeyEdit("element velocity", "velocity", anyElement, func(e *BGElement) { e.VelocityX += 0.5 }),
		elementKeyEdit("element tile", "tile", anyElement, func(e *BGElement) { e.TileX++ }),
		elementKeyEdit("element window", "window", anyElement, func(e *BGElement) { e.Window = &[4]int{1, 2, 3, 4} }),
		elementKeyEdit("element blend", "trans", anyElement, func(e *BGElement) {
			word := "add"
			if e.Trans != nil && *e.Trans == "add" {
				word = "sub"
			}
			e.Trans = &word
		}),
		{name: "element added", apply: func(s *Stage) bool {
			i := firstTyped(*s, anyElement)
			if i < 0 {
				return false
			}
			el := s.Elements[i]
			el.Name = "added by the test"
			s.Elements = append(s.Elements, el)
			return true
		}, check: checkElementAdded},
		{name: "element removed", apply: func(s *Stage) bool {
			if len(s.Elements) < 2 {
				return false
			}
			middle := len(s.Elements) / 2
			s.Elements = append(append([]BGElement{}, s.Elements[:middle]...), s.Elements[middle+1:]...)
			return true
		}, check: checkElementRemoved},
		{name: "element moved", apply: func(s *Stage) bool {
			last := len(s.Elements) - 1
			if last < 1 {
				return false
			}
			moved := append([]BGElement{s.Elements[last]}, s.Elements[:last]...)
			s.Elements = moved
			return true
		}, check: checkElementMoved},
	}
}

// lineKey is the lower-case key a line sets, "" for a blank or comment line,
// and the line itself for a section header.
func lineKey(line string) string {
	text := strings.TrimSpace(line)
	if strings.HasPrefix(text, ";") || text == "" {
		return ""
	}
	if strings.HasPrefix(text, "[") {
		return text
	}
	end := strings.IndexAny(text, "= \t")
	if end < 0 {
		end = len(text)
	}
	return strings.ToLower(text[:end])
}

// multisetDifference returns the lines of a that b has fewer of, in a's order.
func multisetDifference(a, b []string) []string {
	count := map[string]int{}
	for _, line := range b {
		count[line]++
	}
	var out []string
	for _, line := range a {
		if count[line] > 0 {
			count[line]--
			continue
		}
		out = append(out, line)
	}
	return out
}

// withoutLines is lines minus one occurrence of each line of drop.
func withoutLines(lines, drop []string) []string {
	count := map[string]int{}
	for _, line := range drop {
		count[line]++
	}
	var out []string
	for _, line := range lines {
		if count[line] > 0 {
			count[line]--
			continue
		}
		out = append(out, line)
	}
	return out
}

// linesOf cuts text into lines, line ends included. A last line without a line
// end is given one: a line written after it gives it one.
func linesOf(text string) []string {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	lines := strings.SplitAfter(text, "\n")
	return lines[:len(lines)-1]
}

// diffLines compares two lists of lines: the lines each has that the other
// lacks, and whether the lines they share come in the same order in both.
func diffLines(a, b []string) (removed, added []string, sameOrder bool) {
	removed = multisetDifference(a, b)
	added = multisetDifference(b, a)
	return removed, added, reflect.DeepEqual(withoutLines(a, removed), withoutLines(b, added))
}

// commonEnds returns how many lines a and b share at their start, and at their
// end beyond that start.
func commonEnds(a, b []string) (prefix, suffix int) {
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}
	return prefix, suffix
}

// sectionLines returns the lines of the n-th "[BG ...]" section of the lines
// of the original: the comment lines right above its header, the header, and
// what follows up to the comment lines right above the next header.
func sectionLines(lines []string, n int) []string {
	seen := -1
	start := -1
	for i, line := range lines {
		text := strings.ToLower(strings.TrimSpace(line))
		isHeader := strings.HasPrefix(text, "[")
		isBG := strings.HasPrefix(text, "[bg ") || strings.HasPrefix(text, "[bg\t") || strings.HasPrefix(text, "[bg]")
		if start >= 0 && isHeader {
			return lines[start:attachedFrom(lines, i)]
		}
		if isBG {
			seen++
			if seen == n {
				start = attachedFrom(lines, i)
			}
		}
	}
	if start >= 0 {
		return lines[start:]
	}
	return nil
}

// attachedFrom is the first of the comment lines right above lines[header].
func attachedFrom(lines []string, header int) int {
	first := header
	for first > 0 && strings.HasPrefix(strings.TrimSpace(lines[first-1]), ";") {
		first--
	}
	return first
}

// checkElementAdded: every line of the file is still there, in order, and one
// block was written in it that holds the new element's header.
func checkElementAdded(before, after []string, _ Stage) string {
	prefix, suffix := commonEnds(before, after)
	if prefix+suffix < len(before) {
		return "an added element changed lines that were there"
	}
	block := after[prefix : len(after)-suffix]
	if len(block) == 0 || len(block) > 80 {
		return fmt.Sprintf("an added element wrote %d lines", len(block))
	}
	if !strings.Contains(strings.Join(block, ""), "[BG added by the test]") {
		return "the written lines do not hold the new element's header"
	}
	return ""
}

// checkElementRemoved: every line that remains is in its place, and the lines
// that went are the element's section.
func checkElementRemoved(before, after []string, original Stage) string {
	prefix, suffix := commonEnds(before, after)
	if prefix+suffix < len(after) {
		return "a removed element changed lines that remain"
	}
	block := before[prefix : len(before)-suffix]
	section := sectionLines(before, len(original.Elements)/2)
	if len(multisetDifference(block, section)) != 0 {
		return "a removed element took lines from outside its section"
	}
	for _, line := range section {
		if lineKey(line) != "" && len(multisetDifference([]string{line}, block)) != 0 {
			return fmt.Sprintf("a removed element left its line %q", strings.TrimSpace(line))
		}
	}
	return ""
}

// checkElementMoved: no line changed but the blank lines that separate sections.
func checkElementMoved(before, after []string, _ Stage) string {
	removed, added, _ := diffLines(before, after)
	for _, line := range append(removed, added...) {
		if strings.TrimSpace(line) != "" {
			return fmt.Sprintf("a moved element changed the line %q", strings.TrimSpace(line))
		}
	}
	if len(removed)+len(added) > 2 {
		return fmt.Sprintf("a moved element changed %d lines", len(removed)+len(added))
	}
	return ""
}

// checkKeyEdit applies the expectations of a one-key edit: at most one line
// goes and one comes, the lines carry the edited key, nothing else moves.
func checkKeyEdit(edit corpusEdit, removed, added []string, sameOrder bool) string {
	if !sameOrder {
		return "other lines moved"
	}
	wantsKey := map[string]bool{}
	for _, key := range edit.keys {
		wantsKey[key] = true
	}
	for _, line := range removed {
		if !wantsKey[lineKey(line)] {
			return fmt.Sprintf("removed the line %q", strings.TrimSpace(line))
		}
	}
	keys := 0
	for _, line := range added {
		key := lineKey(line)
		if key == "" || strings.HasPrefix(key, "[") {
			continue // the blank line and the header of a section that was not there
		}
		keys++
		if !wantsKey[key] {
			return fmt.Sprintf("added the line %q", strings.TrimSpace(line))
		}
	}
	if len(removed) > 1 || keys > edit.added {
		return fmt.Sprintf("%d lines removed, %d key lines added", len(removed), keys)
	}
	return ""
}

// sameModelAsAsked compares a stage read back with the one asked for, as the
// save does: a stage that went through JSON, and without the ground line Parse
// works out from the other fields.
func sameModelAsAsked(got, want Stage) bool {
	got.BGdef.ResolvedZOffset = want.BGdef.ResolvedZOffset
	return sameAsJSON(got, want)
}

// TestPatchCorpus_EachKindOfEdit_ChangesTheLinesOfTheEditedKeysOnly saves each
// real stage of the collection with each kind of edit of the acceptance
// criteria, and checks that only the lines expected changed and that the saved
// file read again gives the stage asked for.
func TestPatchCorpus_EachKindOfEdit_ChangesTheLinesOfTheEditedKeysOnly(t *testing.T) {
	corpusDir := os.Getenv(stageCorpusDirEnv)
	if corpusDir == "" {
		t.Skipf("%s not set: skipping the real-collection save scan (see .vibe/fixture-sources.md)", stageCorpusDirEnv)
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
		t.Fatalf("walking %q: %v", corpusDir, err)
	}
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatalf("no .def files found under %q", corpusDir)
	}

	edits := corpusEdits()
	done, skipped := 0, 0
	madeByKind := map[string]int{}
	maxKeyEdit, maxElementEdit := 0, 0
	var failures []string
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: reading: %v", path, err))
			continue
		}
		original, err := Parse(bytes.NewReader(data))
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: parsing: %v", path, err))
			continue
		}
		name := filepath.Base(filepath.Dir(path)) + "/" + filepath.Base(path)
		for _, edit := range edits {
			asked := original
			normalizeStageForJSON(&asked) // a copy of its own: the edits change elements in place
			if !edit.apply(&asked) {
				skipped++
				continue
			}
			done++
			madeByKind[edit.name]++
			out, err := SerializeDef(data, asked)
			if err != nil {
				failures = append(failures, fmt.Sprintf("%s, %s: %v", name, edit.name, err))
				continue
			}
			again, err := Parse(bytes.NewReader(out))
			if err != nil {
				failures = append(failures, fmt.Sprintf("%s, %s: the saved file does not parse: %v", name, edit.name, err))
				continue
			}
			if !sameModelAsAsked(again, asked) {
				failures = append(failures, fmt.Sprintf("%s, %s: the saved file reads as another stage", name, edit.name))
				continue
			}
			before, after := linesOf(string(data)), linesOf(string(out))
			removed, added, sameOrder := diffLines(before, after)
			problem := ""
			if edit.check != nil {
				problem = edit.check(before, after, original)
			} else {
				problem = checkKeyEdit(edit, removed, added, sameOrder)
			}
			if problem != "" {
				failures = append(failures, fmt.Sprintf("%s, %s: %s", name, edit.name, problem))
			}
			changed := len(removed) + len(added)
			if edit.check != nil && changed > maxElementEdit {
				maxElementEdit = changed
			}
			if edit.check == nil && changed > maxKeyEdit {
				maxKeyEdit = changed
			}
		}
	}
	t.Logf("save scan: %d files, %d edits made (%d not applicable), lines changed at most: %d for a key edit, %d for an element added, removed or moved, %d failures",
		len(files), done, skipped, maxKeyEdit, maxElementEdit, len(failures))
	t.Logf("edits made, by kind: %s", formatCounts(madeByKind))
	if len(failures) > 0 {
		shown := failures
		if len(shown) > 25 {
			shown = shown[:25]
		}
		t.Errorf("%d edit(s) changed more than expected (showing up to 25):\n%s", len(failures), strings.Join(shown, "\n"))
	}
}
