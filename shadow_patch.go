package stage

import (
	"bytes"
	"reflect"
	"strings"
)

// imageFileSection is where the keys of the first "[Shadow]" or "[Reflection]"
// section of the original text are, the one Parse reads.
type imageFileSection struct {
	last int            // line index of the last key line, the header when none
	keys map[string]int // lower case key -> line index of its first occurrence
}

// scanImageSections finds the first section of each name the way Parse does.
func scanImageSections(lines []string) map[string]*imageFileSection {
	found := map[string]*imageFileSection{}
	var current *imageFileSection
	for i, raw := range lines {
		line := stripStageComment(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			current = nil
			name := strings.ToLower(strings.TrimSpace(strings.Trim(line, "[]")))
			if (name == "shadow" || name == "reflection") && found[name] == nil {
				current = &imageFileSection{last: i, keys: map[string]int{}}
				found[name] = current
			}
			continue
		}
		if current == nil {
			continue
		}
		key, _, ok := parseStageKeyValueLine(line)
		if !ok {
			continue
		}
		current.last = i
		lower := strings.ToLower(key)
		if _, seen := current.keys[lower]; !seen {
			current.keys[lower] = i
		}
	}
	return found
}

// patchImageSections edits original in place so it reflects edited's Shadow
// and Reflection, provided edited differs from baseline (both normalized) only
// there. ok is false when it cannot be patched safely, including when the
// patched text does not parse back to edited.
func patchImageSections(original []byte, baseline, edited Stage) ([]byte, bool) {
	b, e := baseline, edited
	b.Shadow, e.Shadow = FighterImage{}, FighterImage{}
	b.Reflection, e.Reflection = Reflection{}, Reflection{}
	if !reflect.DeepEqual(b, e) {
		return nil, false
	}

	crlf := bytes.Contains(original, []byte("\r\n"))
	lines := splitLines(string(original))
	found := scanImageSections(lines)
	edits := &lineEdits{replace: map[int]string{}, remove: map[int]bool{}, after: map[int][]string{}, text: map[int]string{}}
	baseSections := imageSections(baseline)
	var appended []imageSection
	for i, sec := range imageSections(edited) {
		if i >= len(baseSections) || baseSections[i].header != sec.header {
			return nil, false
		}
		place := found[strings.ToLower(sec.header)]
		if place == nil {
			appended = append(appended, imageSection{header: sec.header, keys: changedKeys(baseSections[i], sec)})
			continue
		}
		for _, k := range changedKeys(baseSections[i], sec) {
			if line, ok := place.keys[k.key]; ok {
				edits.text[line] = k.value
				continue
			}
			edits.after[place.last] = append(edits.after[place.last], k.key+" = "+k.value)
		}
	}

	text := edits.apply(lines, crlf)
	eol := "\n"
	if crlf {
		eol = "\r\n"
	}
	for _, sec := range appended {
		if len(sec.keys) == 0 {
			continue
		}
		if !strings.HasSuffix(text, "\n") {
			text += eol
		}
		text += eol + "[" + sec.header + "]" + eol
		for _, k := range sec.keys {
			text += k.key + " = " + k.value + eol
		}
	}
	patched := []byte(text)
	if !parsesTo(patched, edited) {
		return nil, false
	}
	return patched, true
}

// changedKeys lists the keys of edited whose value is not the baseline's.
func changedKeys(baseline, edited imageSection) []keyText {
	var out []keyText
	for i, k := range edited.keys {
		if k.value != baseline.keys[i].value {
			out = append(out, k)
		}
	}
	return out
}
