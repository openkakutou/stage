package stage

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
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
// opens a "BGCtrlDef" or "BGCtrl" section, case-insensitively, returning the
// section kind (sectionBGCtrlDef or sectionBGCtrl) and the optional trailing
// name.
func bgCtrlHeader(raw string) (kind, name string, ok bool) {
	word := raw
	rest := ""
	if i := strings.IndexAny(raw, " \t"); i != -1 {
		word, rest = raw[:i], strings.TrimSpace(raw[i+1:])
	}
	switch strings.ToLower(word) {
	case sectionBGCtrlDef:
		return sectionBGCtrlDef, rest, true
	case sectionBGCtrl:
		return sectionBGCtrl, rest, true
	}
	return "", "", false
}

// parseBGCtrlInt strictly parses the integer value of a BGCtrl key, wrapping
// a failure in a line-numbered error.
func parseBGCtrlInt(key, value string, lineNumber int) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("stage: line %d: invalid %s %q: %w", lineNumber, key, value, err)
	}
	return n, nil
}

// parseCtrlIDs reads a "ctrlID" value as Ikemen GO's readI32CsvForStage
// (common.go:1211-1223): split on commas, drop leading whitespace, skip
// empty pieces, read each with the lenient atoiLenient, and stop after the
// first piece that contains whitespace. It never fails; an empty result is
// nil.
// shortcut: no cap on the number of ids (Ikemen GO has none, MUGEN documents
// 10), see decision 014.
func parseCtrlIDs(value string) []int {
	var ids []int
	for _, piece := range csvPieces(value) {
		if piece != "" {
			ids = append(ids, atoiLenient(piece))
		}
	}
	return ids
}

// csvPieces splits value on commas the way Ikemen GO reads integer lists
// (readI32CsvForStage, readI32ForStage; common.go:1150-1166, 1211-1223):
// leading whitespace of each piece is dropped, empty pieces are kept so
// positions hold, and the list ends after the first piece that contains
// whitespace.
func csvPieces(value string) []string {
	var pieces []string
	for _, piece := range strings.Split(value, ",") {
		piece = strings.TrimLeftFunc(piece, unicode.IsSpace)
		pieces = append(pieces, piece)
		if strings.IndexFunc(piece, unicode.IsSpace) >= 0 {
			break
		}
	}
	return pieces
}

// atofLenient mirrors Ikemen GO's Atof (common.go:228-): an optional sign,
// then leading digits with at most one decimal point; anything else stops
// the read, so "2.5x" is 2.5 and "abc" is 0.
// shortcut: an exponent ("1e2") is not read, upgrade if a real stage uses one.
func atofLenient(s string) float64 {
	s = strings.TrimSpace(s)
	end := 0
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		end = 1
	}
	dot := false
	for end < len(s) && (s[end] >= '0' && s[end] <= '9' || (s[end] == '.' && !dot)) {
		dot = dot || s[end] == '.'
		end++
	}
	f, err := strconv.ParseFloat(s[:end], 64)
	if err != nil {
		return 0
	}
	return f
}

// atoiLenient mirrors Ikemen GO's Atoi (common.go:191-): an optional sign,
// then leading digits; anything else stops the read, so "3x" is 3 and "abc"
// is 0. Unlike Ikemen GO the result is not clamped to the int32 range.
// shortcut: digits beyond int overflow wrap, upgrade if a real file needs it.
func atoiLenient(s string) int {
	s = strings.TrimSpace(s)
	negative := strings.HasPrefix(s, "-")
	if negative || strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	if negative {
		return -n
	}
	return n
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
func parseBGCtrlDefKey(def *BGCtrlDef, seen map[string]bool, key, value string, lineNumber int) error {
	lower := strings.ToLower(key)
	if (lower == "looptime" || lower == "ctrlid") && !isFirstOccurrence(seen, lower) {
		return nil
	}
	switch lower {
	case "looptime":
		n, err := parseBGCtrlInt(lower, value, lineNumber)
		if err != nil {
			return err
		}
		def.LoopTime = n
	case "ctrlid":
		def.CtrlIDs = parseCtrlIDs(value)
	}
	return nil
}

// parseBGCtrlKey applies one key=value pair of a "[BGCtrl]" section. A "time"
// written as Ikemen's comma-separated list is not interpreted: Time stays 0
// and the raw text is kept in Params under "time". seen holds the section's
// typed keys met so far; other keys are all kept, in file order.
func parseBGCtrlKey(c *BGCtrl, seen map[string]bool, key, value string, lineNumber int) error {
	lower := strings.ToLower(key)
	if isBGCtrlTypedKey(lower) && !isFirstOccurrence(seen, lower) {
		return nil
	}
	switch lower {
	case "type":
		c.Type = strings.ToLower(strings.TrimSpace(value))
	case "time":
		if strings.Contains(value, ",") {
			c.Params = append(c.Params, BGCtrlParam{Key: lower, Value: value})
			return nil
		}
		n, err := parseBGCtrlInt(lower, value, lineNumber)
		if err != nil {
			return err
		}
		c.Time = n
	case "ctrlid":
		c.CtrlIDs = parseCtrlIDs(value)
	default:
		c.Params = append(c.Params, BGCtrlParam{Key: lower, Value: value})
	}
	return nil
}

// isBGCtrlTypedKey reports whether lower is a key of a "[BGCtrl]" section
// read into its own BGCtrl field rather than kept in Params.
func isBGCtrlTypedKey(lower string) bool {
	return lower == "type" || lower == "time" || lower == "ctrlid"
}
