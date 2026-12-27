package stage

import (
	"bytes"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/openkakutou/stage/internal/textbom"
)

// This file saves an edited Stage into the bytes of the file it was read from
// by changing the lines of the edited keys only (decision 019).
//
// Serialize already says which text each model value becomes. So the model
// is not compared with the file by a second table of keys: Serialize is run
// on the model read from the file (the baseline) and on the model asked for
// (the edited one), and the two texts are compared key by key. A key whose
// text differs is changed in the original on the line Parse reads it from; a
// key only the edited text has is added to its section; a key only the
// baseline text has is removed. Elements, BGCtrl controllers and groups are
// matched between the two texts, so one added, removed or moved is one
// section added, removed or moved. [Begin Action N] blocks are compared as the
// model holds them. The result is parsed again and must give the model asked
// for.

// keyLine is a key line Parse reads.
type keyLine struct {
	id   string // the key within its section: lower case, "key#n" for the nth BGCtrl parameter of that name
	key  string // as written
	raw  string // the text after the first "=", comment cut, trimmed
	line int
}

// textSection is a section of a text, found the way Parse finds it.
type textSection struct {
	kind     sectionKind
	name     string // kindNamed: lower case; kindElement, kindCtrlDef: the name
	action   int    // kindAction: the number
	group    int    // kindCtrlDef, kindCtrl: the group it belongs to
	begin    int    // first line: the comment lines right above the header belong to the section
	header   int
	end      int // after the last line
	last     int // last key line, the header when there is none
	keyCount int // key lines of every kind, read or not
	keys     []keyLine
}

// scanSections finds the sections of lines with the rules of Parse: which
// section of a name is read, which line of a key is read.
func scanSections(lines []string) []textSection {
	var sections []textSection
	headers := newHeaderReader(stageBackgroundName)
	groups := -1
	current := -1
	seen := map[string]bool{}
	params := map[string]int{}
	for i, raw := range lines {
		line := stripStageComment(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			header := headers.read(line)
			startsGroup := header.kind == kindCtrlDef || (header.kind == kindCtrl && groups < 0)
			if startsGroup {
				groups++
			}
			sec := textSection{kind: header.kind, name: header.name, action: header.action, group: groups}
			sec.header, sec.begin, sec.last = i, i, i
			sections = append(sections, sec)
			current = len(sections) - 1
			seen = map[string]bool{}
			params = map[string]int{}
			continue
		}
		if current < 0 {
			continue
		}
		name, value, ok := splitStageLine(line)
		if !ok {
			continue
		}
		sec := &sections[current]
		sec.keyCount++
		sec.last = i
		if id, read := keyIdentity(sec.kind, strings.ToLower(name), unquoteStage(value), seen, params); read {
			sec.keys = append(sec.keys, keyLine{id: id, key: name, raw: value, line: i})
		}
	}
	for k := range sections {
		if k+1 == len(sections) {
			sections[k].end = len(lines)
			break
		}
		next := sections[k+1].header
		for next > sections[k].header+1 && isCommentLine(lines[next-1]) {
			next--
		}
		sections[k].end = next
		sections[k+1].begin = next
	}
	return sections
}

// isCommentLine reports whether a line holds a comment and nothing else.
func isCommentLine(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), ";")
}

// keyIdentity says whether Parse reads a key line of a section of this kind,
// and the id of the key if it does. seen holds the keys met in the section and
// params how many parameters of each name a BGCtrl has had.
func keyIdentity(kind sectionKind, lower, value string, seen map[string]bool, params map[string]int) (string, bool) {
	switch kind {
	case kindNamed, kindElement:
		return lower, isFirstOccurrence(seen, lower)
	case kindCtrlDef:
		if lower != "ctrlid" && lower != "looptime" {
			return "", false
		}
		return lower, isFirstOccurrence(seen, lower)
	case kindCtrl:
		if isBGCtrlTypedKey(lower) && !isFirstOccurrence(seen, lower) {
			return "", false
		}
		if lower == "type" || lower == "ctrlid" {
			return lower, true
		}
		if lower == "time" && !strings.Contains(value, ",") {
			return lower, true
		}
		id := lower + "#" + strconv.Itoa(params[lower])
		params[lower]++
		return id, true
	}
	return "", false
}

func splitLines(s string) []string {
	lines := strings.SplitAfter(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func lineEOL(line string) string {
	switch {
	case strings.HasSuffix(line, "\r\n"):
		return "\r\n"
	case strings.HasSuffix(line, "\n"):
		return "\n"
	}
	return ""
}

// replaceText swaps the value of a "key = value ; comment" line for text,
// keeping the key as written, the spacing around the value, the comment and
// the line end.
func replaceText(line, text string) string {
	eol := lineEOL(line)
	body := strings.TrimSuffix(line, eol)
	comment := ""
	if i := strings.IndexByte(body, ';'); i != -1 {
		body, comment = body[:i], body[i:]
	}
	eq := strings.IndexByte(body, '=')
	if eq < 0 {
		// A line with no '=' ("value 1") is its name with an empty value:
		// the text after the name is replaced by "= value".
		name := strings.TrimRight(body[:strings.IndexAny(body+" ", " \t")], " \t")
		gap := ""
		if comment != "" {
			gap = " "
		}
		return name + " = " + text + gap + comment + eol
	}
	region := body[eq+1:]
	trimmed := strings.TrimSpace(region)
	lead := region[:len(region)-len(strings.TrimLeft(region, " \t"))]
	trail := ""
	if trimmed != "" {
		trail = region[len(lead)+len(trimmed):]
	}
	if lead == "" && trimmed == "" {
		lead = " "
	}
	return body[:eq+1] + lead + text + trail + comment + eol
}

// renameHeader gives the section a new name, keeping the keyword, the spacing
// and the comment of its header line.
func renameHeader(line, name string) string {
	eol := lineEOL(line)
	body := strings.TrimSuffix(line, eol)
	comment := ""
	if i := strings.IndexByte(body, ';'); i != -1 {
		body, comment = body[:i], body[i:]
	}
	open := strings.IndexByte(body, '[')
	closing := open + strings.IndexByte(body[open:], ']')
	inner := body[open+1 : closing]
	rest := strings.TrimLeft(inner, " \t")
	lead := inner[:len(inner)-len(rest)]
	keywordEnd := strings.IndexAny(rest, " \t")
	if keywordEnd < 0 {
		keywordEnd = len(rest)
	}
	keyword := rest[:keywordEnd]
	afterKeyword := rest[keywordEnd:]
	oldName := strings.TrimSpace(afterKeyword)
	gap := afterKeyword[:len(afterKeyword)-len(strings.TrimLeft(afterKeyword, " \t"))]
	trail := ""
	if oldName != "" {
		trail = afterKeyword[len(gap)+len(oldName):]
	}
	if gap == "" {
		gap = " "
	}
	if name == "" {
		gap = ""
	}
	return body[:open+1] + lead + keyword + gap + name + trail + body[closing:] + comment + eol
}

// lossy is s as a JSON round trip leaves it: each byte of invalid UTF-8
// becomes U+FFFD. A WASM host hands SerializeDef a stage that went through
// JSON, so text is compared in this form and written as the caller gave it.
func lossy(s string) string {
	return string([]rune(s))
}

func sameText(a, b string) bool {
	return a == b || lossy(a) == lossy(b)
}

func isQuoted(s string) bool {
	return len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"'
}

// valueText is the text to write for a value Serialize writes as newRaw, on a
// line whose value is now origRaw. A value that is a list keeps the parts that
// are the baseline's own (baseRaw, when the key is in the baseline text) as
// the original wrote them, spacing included. A value in quotes stays in quotes.
func valueText(origRaw, baseRaw string, inBase bool, newRaw string) string {
	if inBase && !isQuoted(origRaw) && !isQuoted(newRaw) {
		merged, ok := mergeList(origRaw, baseRaw, newRaw)
		if ok {
			return merged
		}
	}
	if isQuoted(origRaw) {
		if isQuoted(newRaw) {
			return newRaw
		}
		return `"` + newRaw + `"`
	}
	if isQuoted(newRaw) {
		inner := newRaw[1 : len(newRaw)-1]
		needsQuotes := inner != strings.TrimSpace(inner) || isQuoted(inner)
		if !needsQuotes {
			return inner
		}
	}
	return newRaw
}

// mergeList writes the parts of newRaw that are not the baseline's over the
// parts of the original; ok is false unless the three have the same number of
// parts, more than one.
func mergeList(origRaw, baseRaw, newRaw string) (string, bool) {
	orig := strings.Split(origRaw, ",")
	base := strings.Split(baseRaw, ",")
	parts := strings.Split(newRaw, ",")
	if len(parts) < 2 || len(orig) != len(parts) || len(base) != len(parts) {
		return "", false
	}
	for i := range parts {
		if sameText(strings.TrimSpace(base[i]), strings.TrimSpace(parts[i])) {
			parts[i] = orig[i]
			continue
		}
		core := strings.TrimSpace(orig[i])
		if core == "" {
			parts[i] = strings.TrimSpace(parts[i])
			continue
		}
		lead := orig[i][:strings.Index(orig[i], core)]
		trail := orig[i][len(lead)+len(core):]
		parts[i] = lead + strings.TrimSpace(parts[i]) + trail
	}
	return strings.Join(parts, ","), true
}

// patcher collects what changes in the lines and sections of the original.
type patcher struct {
	lines    []string
	sections []textSection
	eol      string // the line end of the text written new
	keep     bool   // no key line is removed

	text   map[int]string   // key line -> the text of its new value
	remove map[int]bool     // key line removed
	after  map[int][]string // key lines added after a line
	rename map[int]string   // header line -> the new name

	drop   map[int]bool     // section removed
	swap   map[int]int      // section -> the section whose text is written in its place
	block  map[int]string   // section -> the text written in its place
	insert map[int][]string // section (-1: before the first) -> texts written after it
}

func newPatcher(original []byte) *patcher {
	p := &patcher{
		lines:  splitLines(string(original)),
		eol:    "\n",
		text:   map[int]string{},
		remove: map[int]bool{},
		after:  map[int][]string{},
		rename: map[int]string{},
		drop:   map[int]bool{},
		swap:   map[int]int{},
		block:  map[int]string{},
		insert: map[int][]string{},
	}
	p.sections = scanSections(p.lines)
	if bytes.Contains(original, []byte("\r\n")) {
		p.eol = "\r\n"
	}
	return p
}

// oracle is the text Serialize writes for a stage, and its sections.
type oracle struct {
	lines    []string
	sections []textSection
}

func newOracle(s Stage) (oracle, error) {
	var buf bytes.Buffer
	if err := writeStage(&buf, s); err != nil {
		return oracle{}, fmt.Errorf("stage: writing the stage to compare it: %w", err)
	}
	lines := splitLines(buf.String())
	return oracle{lines: lines, sections: scanSections(lines)}, nil
}

// text is the lines of a section of the oracle, written with the original's
// line ends.
func (o oracle) text(sec textSection, p *patcher) string {
	text := strings.Join(o.lines[sec.begin:sec.end], "")
	if p.eol == "\r\n" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

// body is the key lines of a section, without its header: what tells two
// controllers apart whatever their number.
func (o oracle) body(sec textSection) string {
	return lossy(strings.Join(o.lines[sec.header+1:sec.end], ""))
}

func indexesOf(sections []textSection, kind sectionKind) []int {
	var out []int
	for i, sec := range sections {
		if sec.kind == kind {
			out = append(out, i)
		}
	}
	return out
}

// diffKeys records the changes turning the baseline's keys of a section into
// the edited ones, in the section of the original (orig). It returns how many
// key lines of the original it removes.
func (p *patcher) diffKeys(orig textSection, base, edited []keyLine) int {
	live := map[string]keyLine{}
	for _, k := range orig.keys {
		live[k.id] = k
	}
	baseBy := map[string]keyLine{}
	for _, k := range base {
		baseBy[k.id] = k
	}
	editedBy := map[string]bool{}
	for _, k := range edited {
		editedBy[k.id] = true
		b, inBase := baseBy[k.id]
		if inBase && sameText(b.raw, k.raw) {
			continue
		}
		if line, ok := live[k.id]; ok {
			p.text[line.line] = valueText(line.raw, b.raw, inBase, k.raw)
			continue
		}
		p.after[orig.last] = append(p.after[orig.last], k.key+" = "+k.raw)
	}
	removed := 0
	for _, k := range base {
		if editedBy[k.id] {
			continue
		}
		if line, ok := live[k.id]; ok && !p.keep {
			p.remove[line.line] = true
			removed++
		}
	}
	return removed
}

// diffPair records the changes of a section of the original that is the
// baseline's section b and becomes the edited section e.
func (p *patcher) diffPair(orig textSection, b, e textSection) {
	if orig.kind != kindCtrl && !sameText(b.name, e.name) {
		p.rename[orig.header] = e.name
	}
	p.diffKeys(orig, b.keys, e.keys)
}

func keysDiffer(base, edited []keyLine) bool {
	if len(base) != len(edited) {
		return true
	}
	for i := range base {
		if base[i].id != edited[i].id || !sameText(base[i].raw, edited[i].raw) {
			return true
		}
	}
	return false
}

// patchNamed handles the sections found by name: [Info], [Camera], [Shadow]...
func (p *patcher) patchNamed(base, edited oracle) {
	original := map[string]int{}
	for _, i := range indexesOf(p.sections, kindNamed) {
		original[p.sections[i].name] = i
	}
	baseBy := map[string]textSection{}
	for _, i := range indexesOf(base.sections, kindNamed) {
		baseBy[base.sections[i].name] = base.sections[i]
	}
	editedBy := map[string]bool{}
	anchor := -1
	for _, i := range indexesOf(edited.sections, kindNamed) {
		sec := edited.sections[i]
		editedBy[sec.name] = true
		b, inBase := baseBy[sec.name]
		at, inOriginal := original[sec.name]
		if inOriginal {
			anchor = at
			p.diffKeys(p.sections[at], b.keys, sec.keys)
			continue
		}
		if !inBase || keysDiffer(b.keys, sec.keys) {
			p.insert[anchor] = append(p.insert[anchor], edited.text(sec, p))
		}
	}
	for _, i := range indexesOf(base.sections, kindNamed) {
		sec := base.sections[i]
		at, inOriginal := original[sec.name]
		if editedBy[sec.name] || !inOriginal {
			continue
		}
		removed := p.diffKeys(p.sections[at], sec.keys, nil)
		if removed > 0 && removed == p.sections[at].keyCount {
			p.drop[at] = true
		}
	}
}

// unit is what is matched between the baseline and the edited text: the
// sections of one element, one controller or one group.
type unit struct {
	body  string // what the unit holds, without its header
	title string // its name
}

// matchUnits pairs the units of the baseline with those of the edited text and
// returns, for each edited unit, the baseline unit it is or -1. Units equal in
// both texts in the same order come first, then (when units may move) equal
// ones out of order and ones with the same title, then the ones left between
// two such units are paired in order: an edit in place. When editing the units
// where they are explains the difference as well (see editedInPlace), each is
// itself.
func matchUnits(base, edited []unit, canMove bool) []int {
	from := make([]int, len(edited))
	for j := range from {
		from[j] = -1
	}
	used := make([]bool, len(base))
	anchors := longestCommon(base, edited)
	if editedInPlace(base, edited, len(anchors)) {
		for j := range from {
			from[j] = j
		}
		return from
	}
	for _, a := range anchors {
		from[a[1]] = a[0]
		used[a[0]] = true
	}
	if canMove {
		for _, equal := range []func(b, e unit) bool{
			func(b, e unit) bool { return b.body == e.body && b.title == e.title },
			func(b, e unit) bool { return b.title == e.title },
		} {
			for j, e := range edited {
				if from[j] >= 0 {
					continue
				}
				for i, b := range base {
					if !used[i] && equal(b, e) {
						from[j], used[i] = i, true
						break
					}
				}
			}
		}
	}
	// Pair in order what is left between two anchors.
	previousBase, previousEdited := -1, -1
	closing := append(append([][2]int{}, anchors...), [2]int{len(base), len(edited)})
	for _, a := range closing {
		var freeBase, freeEdited []int
		for i := previousBase + 1; i < a[0]; i++ {
			if !used[i] {
				freeBase = append(freeBase, i)
			}
		}
		for j := previousEdited + 1; j < a[1]; j++ {
			if from[j] < 0 {
				freeEdited = append(freeEdited, j)
			}
		}
		for k := 0; k < len(freeBase) && k < len(freeEdited); k++ {
			from[freeEdited[k]] = freeBase[k]
			used[freeBase[k]] = true
		}
		previousBase, previousEdited = a[0], a[1]
	}
	return from
}

// editedInPlace reports whether the edited units are the baseline's, in their
// places, some of them edited: there are as many, no fewer are equal place by
// place than the common units in order, and it is not the same units in another
// order. An edit that makes a unit equal to its neighbour would otherwise read as
// one removed and one added.
func editedInPlace(base, edited []unit, common int) bool {
	if len(base) != len(edited) {
		return false
	}
	equal := 0
	count := map[unit]int{}
	for i := range base {
		if base[i] == edited[i] {
			equal++
		}
		count[base[i]]++
		count[edited[i]]--
	}
	if equal < common {
		return false
	}
	for _, n := range count {
		if n != 0 {
			return true
		}
	}
	return equal == len(base)
}

// longestCommon returns the longest run of units equal in both lists, in
// order, as pairs of indexes.
func longestCommon(base, edited []unit) [][2]int {
	n, m := len(base), len(edited)
	table := make([][]int, n+1)
	for i := range table {
		table[i] = make([]int, m+1)
	}
	same := func(i, j int) bool { return base[i].body == edited[j].body && base[i].title == edited[j].title }
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			switch {
			case same(i, j):
				table[i][j] = table[i+1][j+1] + 1
			case table[i+1][j] >= table[i][j+1]:
				table[i][j] = table[i+1][j]
			default:
				table[i][j] = table[i][j+1]
			}
		}
	}
	var pairs [][2]int
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case same(i, j):
			pairs = append(pairs, [2]int{i, j})
			i++
			j++
		case table[i+1][j] >= table[i][j+1]:
			i++
		default:
			j++
		}
	}
	return pairs
}

// placeUnits records where the units go. slots holds the sections of each unit
// of the original, in file order; from, what matchUnits returned; texts, what
// is written for each edited unit that is new; fallback is the section a new
// unit follows when there is no unit in the original to follow. A unit that is
// kept takes the place of the kept unit with the same rank in the edited
// order, so a unit that moved is the only one whose text goes elsewhere.
func (p *patcher) placeUnits(slots [][]int, from []int, texts []string, fallback int) {
	used := make([]bool, len(slots))
	var keptEdited []int
	for j, i := range from {
		if i >= 0 {
			used[i] = true
			keptEdited = append(keptEdited, j)
		}
	}
	var keptBase []int
	for i, sections := range slots {
		if used[i] {
			keptBase = append(keptBase, i)
			continue
		}
		for _, s := range sections {
			p.drop[s] = true
		}
	}
	slotOf := map[int]int{} // edited unit -> the unit of the original whose place it takes
	for rank, j := range keptEdited {
		slot := keptBase[rank]
		slotOf[j] = slot
		if slot != from[j] {
			p.swap[slots[slot][0]] = slots[from[j]][0]
		}
	}
	previous := -1
	for j := range from {
		if from[j] >= 0 {
			previous = j
			continue
		}
		anchor := p.anchorFor(slots, slotOf, keptEdited, previous, j, fallback)
		p.insert[anchor] = append(p.insert[anchor], texts[j])
	}
}

// anchorFor is the section a new unit j is written after: the last section of
// the kept unit before it, else the section before the kept unit after it,
// else the first unit of the original (all are removed), else fallback.
func (p *patcher) anchorFor(slots [][]int, slotOf map[int]int, keptEdited []int, previous, j, fallback int) int {
	if previous >= 0 {
		sections := slots[slotOf[previous]]
		return sections[len(sections)-1]
	}
	for _, k := range keptEdited {
		if k > j {
			return slots[slotOf[k]][0] - 1
		}
	}
	if len(slots) > 0 {
		sections := slots[0]
		return sections[len(sections)-1]
	}
	return fallback
}

// patchElements handles the [BG <name>] sections.
func (p *patcher) patchElements(base, edited oracle) error {
	original := indexesOf(p.sections, kindElement)
	baseElements := indexesOf(base.sections, kindElement)
	editedElements := indexesOf(edited.sections, kindElement)
	if len(original) != len(baseElements) {
		return fmt.Errorf("stage: the file has %d element sections, Parse read %d", len(original), len(baseElements))
	}
	baseUnits := make([]unit, len(baseElements))
	for i, at := range baseElements {
		sec := base.sections[at]
		baseUnits[i] = unit{body: base.body(sec), title: lossy(sec.name)}
	}
	editedUnits := make([]unit, len(editedElements))
	texts := make([]string, len(editedElements))
	for j, at := range editedElements {
		sec := edited.sections[at]
		editedUnits[j] = unit{body: edited.body(sec), title: lossy(sec.name)}
		texts[j] = edited.text(sec, p)
	}
	from := matchUnits(baseUnits, editedUnits, true)
	slots := make([][]int, len(original))
	for i, at := range original {
		slots[i] = []int{at}
	}
	p.placeUnits(slots, from, texts, p.lastNamed())
	for j, i := range from {
		if i >= 0 {
			p.diffPair(p.sections[original[i]], base.sections[baseElements[i]], edited.sections[editedElements[j]])
		}
	}
	return nil
}

// lastNamed is the last section of the original read by name, -1 when none.
func (p *patcher) lastNamed() int {
	named := indexesOf(p.sections, kindNamed)
	if len(named) == 0 {
		return -1
	}
	return named[len(named)-1]
}

// group is a [BGCtrlDef] section and the [BGCtrl] sections after it. def is -1
// for the controllers before any [BGCtrlDef] (BGCtrlDef.NoHeader).
type group struct {
	def   int
	ctrls []int
}

func groupsOf(sections []textSection) []group {
	var groups []group
	for i, sec := range sections {
		switch sec.kind {
		case kindCtrlDef:
			groups = append(groups, group{def: i})
		case kindCtrl:
			if len(groups) == 0 {
				groups = append(groups, group{def: -1})
			}
			groups[sec.group].ctrls = append(groups[sec.group].ctrls, i)
		}
	}
	return groups
}

func (g group) sections() []int {
	if g.def < 0 {
		return g.ctrls
	}
	return append([]int{g.def}, g.ctrls...)
}

// title is the name of a group, "" without a header.
func (o oracle) title(g group) string {
	if g.def < 0 {
		return ""
	}
	return lossy(o.sections[g.def].name)
}

func (o oracle) groupBody(g group) string {
	var b strings.Builder
	if g.def >= 0 {
		b.WriteString(o.body(o.sections[g.def]))
	}
	for _, c := range g.ctrls {
		b.WriteString("\n[BGCtrl]\n")
		b.WriteString(o.body(o.sections[c]))
	}
	return b.String()
}

func (o oracle) groupText(g group, p *patcher) string {
	var b strings.Builder
	for _, i := range g.sections() {
		b.WriteString(o.text(o.sections[i], p))
	}
	return b.String()
}

// patchGroups handles the [BGCtrlDef] sections and their [BGCtrl] sections.
func (p *patcher) patchGroups(base, edited oracle) error {
	original := groupsOf(p.sections)
	baseGroups := groupsOf(base.sections)
	editedGroups := groupsOf(edited.sections)
	if len(original) != len(baseGroups) {
		return fmt.Errorf("stage: the file has %d BGCtrlDef sections, Parse read %d", len(original), len(baseGroups))
	}
	baseUnits := make([]unit, len(baseGroups))
	for i, g := range baseGroups {
		baseUnits[i] = unit{body: base.groupBody(g), title: base.title(g)}
	}
	editedUnits := make([]unit, len(editedGroups))
	texts := make([]string, len(editedGroups))
	for j, g := range editedGroups {
		editedUnits[j] = unit{body: edited.groupBody(g), title: edited.title(g)}
		texts[j] = edited.groupText(g, p)
	}
	from := matchUnits(baseUnits, editedUnits, false)
	slots := make([][]int, len(original))
	for i, g := range original {
		slots[i] = g.sections()
	}
	p.placeUnits(slots, from, texts, len(p.sections)-1)
	for j, i := range from {
		if i >= 0 {
			p.patchGroup(original[i], base, baseGroups[i], edited, editedGroups[j])
		}
	}
	return nil
}

// patchGroup handles one group kept: its own keys and its controllers.
func (p *patcher) patchGroup(orig group, base oracle, b group, edited oracle, e group) {
	if orig.def >= 0 && b.def >= 0 && e.def >= 0 {
		p.diffPair(p.sections[orig.def], base.sections[b.def], edited.sections[e.def])
	}
	baseUnits := make([]unit, len(b.ctrls))
	for i, at := range b.ctrls {
		baseUnits[i] = unit{body: base.body(base.sections[at])}
	}
	editedUnits := make([]unit, len(e.ctrls))
	texts := make([]string, len(e.ctrls))
	for j, at := range e.ctrls {
		editedUnits[j] = unit{body: edited.body(edited.sections[at])}
		texts[j] = edited.text(edited.sections[at], p)
	}
	from := matchUnits(baseUnits, editedUnits, true)
	slots := make([][]int, len(orig.ctrls))
	for i, at := range orig.ctrls {
		slots[i] = []int{at}
	}
	p.placeUnits(slots, from, texts, orig.def)
	for j, i := range from {
		if i >= 0 {
			p.diffPair(p.sections[orig.ctrls[i]], base.sections[b.ctrls[i]], edited.sections[e.ctrls[j]])
		}
	}
}

// patchAnimations handles the [Begin Action N] blocks: the first block of a
// number is the one Parse reads.
func (p *patcher) patchAnimations(base, edited map[int]BGAnimation) {
	blocks := map[int][]int{}
	for i, sec := range p.sections {
		if sec.kind == kindAction {
			blocks[sec.action] = append(blocks[sec.action], i)
		}
	}
	var numbers []int
	for n := range base {
		numbers = append(numbers, n)
	}
	for n := range edited {
		if _, inBase := base[n]; !inBase {
			numbers = append(numbers, n)
		}
	}
	sort.Ints(numbers)
	for _, n := range numbers {
		b, inBase := base[n]
		e, inEdited := edited[n]
		if inBase && inEdited && reflect.DeepEqual(b, e) {
			continue
		}
		at := blocks[n]
		switch {
		case !inEdited:
			for _, i := range at {
				p.drop[i] = true
			}
		case len(at) > 0 && inBase:
			p.block[at[0]] = p.editedBlock(at[0], n, b, e)
		case len(at) > 0:
			p.block[at[0]] = p.animationText(n, e)
		default:
			last := len(p.sections) - 1
			p.insert[last] = append(p.insert[last], p.animationText(n, e))
		}
	}
}

// editedBlock is the text of block i with the frames edited changed on their
// own lines; the block written whole when that does not read back as edited.
func (p *patcher) editedBlock(i, n int, base, edited BGAnimation) string {
	sec := p.sections[i]
	if text, ok := editBlock(p.lines[sec.begin:sec.end], n, base, edited, p.eol); ok {
		return text
	}
	return p.animationText(n, edited)
}

func (p *patcher) animationText(n int, anim BGAnimation) string {
	var buf bytes.Buffer
	if err := writeBGAnimationBlock(&buf, n, anim); err != nil {
		return ""
	}
	text := buf.String()
	if p.eol == "\r\n" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}

// closeLine ends the last line of out when it has no line end.
func (p *patcher) closeLine(out *strings.Builder) {
	if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
		out.WriteString(p.eol)
	}
}

// emit appends text to out, after a line end if out does not end with one.
func (p *patcher) emit(out *strings.Builder, text string) {
	if text == "" {
		return
	}
	p.closeLine(out)
	out.WriteString(text)
}

// blankLine makes out end with a blank line, unless it is empty.
func (p *patcher) blankLine(out *strings.Builder) {
	p.closeLine(out)
	if out.Len() > 0 && !endsWithBlankLine(out.String()) {
		out.WriteString(p.eol)
	}
}

// emitSeparated is emit for a section written after another: a blank line
// separates them when the text before does not end with one.
func (p *patcher) emitSeparated(out *strings.Builder, text string) {
	p.blankLine(out)
	p.emit(out, text)
}

func endsWithBlankLine(text string) bool {
	return strings.HasSuffix(text, "\n\n") || strings.HasSuffix(text, "\n\r\n")
}

// emitLines appends lines [from, to) with their changes.
func (p *patcher) emitLines(out *strings.Builder, from, to int) {
	for i := from; i < to; i++ {
		line := p.lines[i]
		original := line
		if name, ok := p.rename[i]; ok {
			line = renameHeader(line, name)
		}
		if text, ok := p.text[i]; ok {
			line = replaceText(line, text)
		}
		extra := p.after[i]
		eol := lineEOL(original)
		if eol == "" {
			eol = p.eol
		}
		if !p.remove[i] {
			p.emit(out, line)
		}
		for _, added := range extra {
			p.emit(out, added+eol)
		}
	}
}

func (p *patcher) emitInserts(out *strings.Builder, after int) {
	for _, text := range p.insert[after] {
		p.emitSeparated(out, text)
	}
}

// render writes the original with every change.
func (p *patcher) render() string {
	var out strings.Builder
	first := len(p.lines)
	if len(p.sections) > 0 {
		first = p.sections[0].begin
	}
	p.emitLines(&out, 0, first)
	p.emitInserts(&out, -1)
	for i, sec := range p.sections {
		switch {
		case p.drop[i]:
		case p.hasBlock(i):
			p.emit(&out, p.block[i])
		default:
			source := sec
			if from, moved := p.swap[i]; moved {
				source = p.sections[from]
			}
			p.emitLines(&out, source.begin, source.end)
			if source.header != sec.header {
				p.blankLine(&out)
			}
		}
		p.emitInserts(&out, i)
	}
	return out.String()
}

func (p *patcher) hasBlock(i int) bool {
	_, ok := p.block[i]
	return ok
}

// patchOriginal edits original so that it reads as edited, changing the lines
// of the keys edited from baseline (the stage read from original) and no
// other. A key the edited text no longer has loses its line; if the text made
// does not read back as edited (a key Serialize leaves out because of another
// field, a sprite next to an action, may still be needed), it is made again
// with every line kept, then with the camera rounding written. When no text reads
// back as edited, the error names the first field that differs in the first.
// The byte order mark is no part of the text: it is put back.
func patchOriginal(source []byte, baseline, edited Stage) ([]byte, error) {
	mark, original := textbom.Split(source)
	base, err := newOracle(baseline)
	if err != nil {
		return nil, err
	}
	wanted, err := newOracle(edited)
	if err != nil {
		return nil, err
	}
	patched, err := buildPatch(original, baseline, edited, base, wanted, false)
	if err == nil {
		return withMark(mark, patched), nil
	}
	patched, again := buildPatch(original, baseline, edited, base, wanted, true)
	if again == nil {
		return withMark(mark, patched), nil
	}
	// A file without [Info] does not floor the camera; given one by the edit, it
	// needs a [BGDef] "roundpos" to say so, which the baseline text then lacks.
	unrounded := baseline
	unrounded.BGdef.RoundPos = oldMugenStage(baseline)
	base, again = newOracle(unrounded)
	if again != nil {
		return nil, err
	}
	patched, again = buildPatch(original, baseline, edited, base, wanted, false)
	if again != nil {
		return nil, err
	}
	return withMark(mark, patched), nil
}

func withMark(mark, text []byte) []byte {
	return append(append([]byte{}, mark...), text...)
}

func buildPatch(original []byte, baseline, edited Stage, base, wanted oracle, keep bool) ([]byte, error) {
	p := newPatcher(original)
	p.keep = keep
	p.patchNamed(base, wanted)
	if err := p.patchElements(base, wanted); err != nil {
		return nil, err
	}
	if err := p.patchGroups(base, wanted); err != nil {
		return nil, err
	}
	p.patchAnimations(baseline.Animations, edited.Animations)

	text := p.render()
	if !bytes.HasSuffix(original, []byte("\n")) {
		text = strings.TrimRight(text, "\r\n")
	}
	patched := []byte(text)
	if err := checkReadBack(patched, edited); err != nil {
		return nil, err
	}
	return patched, nil
}

// checkReadBack parses text and returns an error unless it gives the stage
// asked for, the ground line Parse works out aside. The error names the first
// field that differs.
func checkReadBack(text []byte, asked Stage) error {
	got, err := Parse(bytes.NewReader(text))
	if err != nil {
		return fmt.Errorf("stage: the edit cannot be saved: the saved text does not parse: %w", err)
	}
	normalizeStageForJSON(&got)
	got.BGdef.ResolvedZOffset = asked.BGdef.ResolvedZOffset
	got.Animations, asked.Animations = withoutInterpolation(got.Animations), withoutInterpolation(asked.Animations)
	asked.Elements = append([]BGElement(nil), asked.Elements...)
	for i := range asked.Elements {
		// A sprite or an action given to an element read without is written,
		// whether or not the caller cleared the flag (see writesSprite).
		el := &asked.Elements[i]
		if el.NoSprite && el.Sprite != (SpriteRef{}) {
			el.NoSprite = false
		}
		if el.NoAction && el.ActionNumber != 0 {
			el.NoAction = false
		}
	}
	if sameAsJSON(got, asked) {
		return nil
	}
	readBack, ok := throughJSON(got)
	want, wantOK := throughJSON(asked)
	if !ok || !wantOK {
		return fmt.Errorf("stage: the edit cannot be saved: the stage cannot be compared with its saved text")
	}
	path, gotValue, wantValue := firstDifference(reflect.ValueOf(readBack), reflect.ValueOf(want), "")
	return fmt.Errorf("stage: the edit cannot be saved without changing other lines: the saved text reads back with %s = %v, not %v", path, gotValue, wantValue)
}

// withoutInterpolation is a copy of the animations without the lists of their
// Interpolate lines, which an edit leaves where they are.
func withoutInterpolation(animations map[int]BGAnimation) map[int]BGAnimation {
	if animations == nil {
		return nil
	}
	out := make(map[int]BGAnimation, len(animations))
	for number, anim := range animations {
		out[number] = BGAnimation{Frames: anim.Frames, LoopStart: anim.LoopStart}
	}
	return out
}

// firstDifference walks two values of the same type and returns the path of
// the first field that differs, with the two values.
func firstDifference(a, b reflect.Value, path string) (string, any, any) {
	switch a.Kind() {
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			name := a.Type().Field(i).Name
			if path != "" {
				name = path + "." + name
			}
			if p, x, y := firstDifference(a.Field(i), b.Field(i), name); p != "" {
				return p, x, y
			}
		}
	case reflect.Slice, reflect.Array:
		if a.Len() != b.Len() {
			return path + " (length)", a.Len(), b.Len()
		}
		for i := 0; i < a.Len(); i++ {
			if p, x, y := firstDifference(a.Index(i), b.Index(i), fmt.Sprintf("%s[%d]", path, i)); p != "" {
				return p, x, y
			}
		}
	case reflect.Map:
		if a.Len() != b.Len() {
			return path + " (length)", a.Len(), b.Len()
		}
		for _, key := range sortedKeys(a) {
			if !b.MapIndex(key).IsValid() {
				return fmt.Sprintf("%s[%v]", path, key), "present", "absent"
			}
			if p, x, y := firstDifference(a.MapIndex(key), b.MapIndex(key), fmt.Sprintf("%s[%v]", path, key)); p != "" {
				return p, x, y
			}
		}
	case reflect.Ptr:
		if a.IsNil() != b.IsNil() {
			return path, describePointer(a), describePointer(b)
		}
		if !a.IsNil() {
			return firstDifference(a.Elem(), b.Elem(), path)
		}
	default:
		if !reflect.DeepEqual(a.Interface(), b.Interface()) {
			return path, a.Interface(), b.Interface()
		}
	}
	return "", nil, nil
}

func describePointer(v reflect.Value) any {
	if v.IsNil() {
		return "absent"
	}
	return v.Elem().Interface()
}

func sortedKeys(m reflect.Value) []reflect.Value {
	keys := m.MapKeys()
	sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
	return keys
}
