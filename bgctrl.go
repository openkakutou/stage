package stage

import (
	"strconv"
	"strings"
)

// BGCtrlDef is one "[BGCtrlDef <name>]" group of a stage .def file: a named
// set of background controllers sharing a loop time, followed in the file by
// its "[BGCtrl <n>]" blocks. Names are reused in real files, so a controller
// belongs to the group that precedes it by position, never by name.
type BGCtrlDef struct {
	// Name is the text after "BGCtrlDef" in the section header (may be empty).
	Name string `json:"name"`
	// CtrlIDs is the group's "ctrlID" key, a comma-separated list of the
	// BG element ids its controllers target; nil when the key is absent or
	// empty. Read as Ikemen GO does (see parseCtrlIDs); how a list selects
	// elements is documented on ResolveBGCtrlState.
	CtrlIDs []int `json:"ctrlIds"`
	// LoopTime is the group's "looptime" key; 0 when absent.
	LoopTime int `json:"loopTime"`
	// ZeroLoopTime is true when the file gives "looptime = 0" explicitly: in
	// Ikemen GO that group's controllers never fire (stage.go:1832 @
	// 54d4148a), while an absent looptime means no loop. It only means
	// something while LoopTime is 0: a nonzero LoopTime wins.
	ZeroLoopTime bool `json:"zeroLoopTime"`
	// Controllers are the group's "[BGCtrl <n>]" blocks, in file order.
	Controllers []BGCtrl `json:"controllers"`
}

// BGCtrl is one "[BGCtrl <n>]" block of a stage .def file.
type BGCtrl struct {
	// Type is the block's "type" key, lowercased ("visible", "palfx", ...).
	// Unknown types are kept as-is, never dropped.
	Type string `json:"type"`
	// CtrlIDs is the block's "ctrlID" key, parsed like BGCtrlDef.CtrlIDs;
	// nil when absent or empty. A non-empty list replaces the group's.
	CtrlIDs []int `json:"ctrlIds"`
	// Time is the block's "time" key; 0 when absent, or when written as a
	// comma-separated list (kept raw in Params under "time").
	Time int `json:"time"`
	// Params are every other key of the block, in file order.
	Params []BGCtrlParam `json:"params"`
}

// BGCtrlParam is one raw key=value pair of a "[BGCtrl <n>]" block other than
// type/time/ctrlID.
type BGCtrlParam struct {
	// Key is the key, lowercased.
	Key string `json:"key"`
	// Value is the raw value text, unquoted, not interpreted.
	Value string `json:"value"`
}

// Section kinds returned by bgCtrlHeader.
const (
	sectionBGCtrlDef = "bgctrldef"
	sectionBGCtrl    = "bgctrl"
)

// bgCtrlHeader reports whether raw (a section header's trimmed inner text)
// opens a controller group or a controller of the background called
// background (lower case): "<background>CtrlDef" or "<background>Ctrl",
// case-insensitively. It returns the section kind (sectionBGCtrlDef or
// sectionBGCtrl) and the optional trailing name.
func bgCtrlHeader(raw, background string) (kind, name string, ok bool) {
	word := raw
	rest := ""
	if i := strings.IndexAny(raw, " \t"); i != -1 {
		word, rest = raw[:i], strings.TrimSpace(raw[i+1:])
	}
	switch strings.ToLower(word) {
	case background + "ctrldef":
		return sectionBGCtrlDef, rest, true
	case background + "ctrl":
		return sectionBGCtrl, rest, true
	}
	return "", "", false
}

// parseCtrlIDs reads a "ctrlID" value as Ikemen GO's readI32CsvForStage
// (common.go:1211-1223): split on commas, drop leading whitespace, skip
// empty pieces, read each with atoi, and stop after the
// first piece that contains whitespace. It never fails; an empty result is
// nil.
// shortcut: no cap on the number of ids (Ikemen GO has none, MUGEN documents
// 10), see decision 014.
func parseCtrlIDs(value string) []int {
	var ids []int
	for _, piece := range piecesForStage(value) {
		if piece != "" {
			ids = append(ids, atoi(piece))
		}
	}
	return ids
}

// formatCtrlIDs renders a ctrlID list comma-separated, as written for a
// changed list; empty for nil.
func formatCtrlIDs(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return strings.Join(parts, ", ")
}

// isFirstOccurrence reports whether lower is met for the first time in the
// section whose keys seen records, and records it. Ikemen GO keeps the first
// occurrence of a repeated key (IniSection.Parse, src/common.go:1085-1088 @
// 54d4148a), so a later typed key is skipped, even when invalid.
func isFirstOccurrence(seen map[string]bool, lower string) bool {
	if seen[lower] {
		return false
	}
	seen[lower] = true
	return true
}

// parseBGCtrlDefKey applies one key=value pair of a "[BGCtrlDef]" section;
// seen holds the section's typed keys met so far.
func parseBGCtrlDefKey(def *BGCtrlDef, seen map[string]bool, key, value string) {
	lower := strings.ToLower(key)
	if (lower == "looptime" || lower == "ctrlid") && !isFirstOccurrence(seen, lower) {
		return
	}
	switch lower {
	case "looptime":
		readInts(value, &def.LoopTime)
		def.ZeroLoopTime = def.LoopTime == 0 && strings.TrimSpace(strings.SplitN(value, ",", 2)[0]) != ""
	case "ctrlid":
		def.CtrlIDs = parseCtrlIDs(value)
	}
}

// parseBGCtrlKey applies one key=value pair of a "[BGCtrl]" section. A "time"
// written as Ikemen's comma-separated list is not interpreted: Time stays 0
// and the raw text is kept in Params under "time". seen holds the section's
// typed keys met so far; other keys are all kept, in file order.
func parseBGCtrlKey(c *BGCtrl, seen map[string]bool, key, value string) {
	lower := strings.ToLower(key)
	if isBGCtrlTypedKey(lower) && !isFirstOccurrence(seen, lower) {
		return
	}
	switch lower {
	case "type":
		c.Type = strings.ToLower(strings.TrimSpace(value))
	case "time":
		if strings.Contains(value, ",") {
			c.Params = append(c.Params, BGCtrlParam{Key: lower, Value: value})
			return
		}
		readInts(value, &c.Time)
	case "ctrlid":
		c.CtrlIDs = parseCtrlIDs(value)
	default:
		c.Params = append(c.Params, BGCtrlParam{Key: lower, Value: value})
	}
}

// isBGCtrlTypedKey reports whether lower is a key of a "[BGCtrl]" section
// read into its own BGCtrl field rather than kept in Params.
func isBGCtrlTypedKey(lower string) bool {
	return lower == "type" || lower == "time" || lower == "ctrlid"
}
