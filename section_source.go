package stage

import (
	"strings"

	"github.com/openkakutou/stage/internal/textbom"
)

// SectionSource says where a section Parse reads stands in the text of a .def.
type SectionSource struct {
	// Kind is "named" ([Info], [Camera]...), "element" ([BG <name>]), "ctrldef",
	// "ctrl" or "action".
	Kind string `json:"kind"`
	// Name is the lower case name of a named section, or the text after the
	// keyword of an element or a controller group.
	Name string `json:"name"`
	// Index is the element's place in Stage.Elements, the group's in
	// Stage.BGCtrlDefs, the controller's among those of every group in file
	// order, or the action's number; 0 for a named section.
	Index int `json:"index"`
	// FirstLine is the header's line, counted from 1, and LastLine the last
	// line of the section that is not blank.
	FirstLine int `json:"firstLine"`
	LastLine  int `json:"lastLine"`
	// Keys are the key lines Parse reads, in file order: not a repeated key,
	// whose first line only counts. An action has none.
	Keys []KeySource `json:"keys"`
}

// KeySource is the line of a key, counted from 1. Key is lower case.
type KeySource struct {
	Key  string `json:"key"`
	Line int    `json:"line"`
}

var sourceKinds = map[sectionKind]string{
	kindNamed: "named", kindElement: "element", kindCtrlDef: "ctrldef", kindCtrl: "ctrl", kindAction: "action",
}

// SectionSources lists the sections of a stage's .def that Parse reads, in file
// order, so that an application can show the line a value comes from. A broken
// header, a section nobody reads and a later action of the same number are left
// out.
func SectionSources(def []byte) []SectionSource {
	_, text := textbom.Split(def)
	lines := splitLines(string(text))
	sources := []SectionSource{}
	counts := map[sectionKind]int{}
	actions := map[int]bool{}
	for _, sec := range scanSections(lines) {
		kind, isRead := sourceKinds[sec.kind]
		if !isRead {
			continue
		}
		source := SectionSource{Kind: kind, Name: sec.name, Index: counts[sec.kind], FirstLine: sec.header + 1, Keys: []KeySource{}}
		counts[sec.kind]++
		switch sec.kind {
		case kindNamed:
			source.Index = 0
		case kindAction:
			if actions[sec.action] {
				continue
			}
			actions[sec.action] = true
			source.Index = sec.action
		case kindCtrlDef:
			// The group's own number: one without a header comes before.
			source.Index = sec.group
		}
		source.LastLine = lastFilledLine(lines, sec) + 1
		for _, key := range sec.keys {
			source.Keys = append(source.Keys, KeySource{Key: strings.ToLower(key.key), Line: key.line + 1})
		}
		sources = append(sources, source)
	}
	return sources
}

// lastFilledLine is the index of the last line of sec that is not blank.
func lastFilledLine(lines []string, sec textSection) int {
	last := sec.end - 1
	for last > sec.header && strings.TrimSpace(lines[last]) == "" {
		last--
	}
	return last
}
