package stage

import (
	"strings"

	"github.com/openkakutou/stage/internal/textbom"
)

// sectionKind says how a section is read.
type sectionKind int

const (
	kindNamed   sectionKind = iota // the first section of a name: [Info], [Camera]...
	kindElement                    // [BG <name>]
	kindCtrlDef                    // [BGCtrlDef <name>]
	kindCtrl                       // [BGCtrl <n>]
	kindAction                     // [Begin Action N]
	kindIgnored                    // a broken header, a name nobody reads, or a later section of a name
)

// sectionHeader is what a header line says: the kind of its section, and its
// name (lower case for kindNamed, the text after the keyword for an element or
// a controller group) or its action number.
type sectionHeader struct {
	kind   sectionKind
	name   string
	action int
}

// sectionName is Ikemen GO's SectionName (src/common.go:862-881 @ 54d4148a):
// the name of a header line in lower case, up to its first space, that space
// kept ("[Info ]" is "info ", which nobody asks for), and the text after the
// space. The header ends at its first "]". Both are empty for a broken header,
// one that does not end with "]" once its comment is cut.
func sectionName(line string) (name, rest string) {
	line = stripStageComment(line)
	if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
		return "", ""
	}
	inner, _, _ := strings.Cut(line[1:], "]")
	space := strings.IndexByte(inner, ' ')
	if space < 0 {
		return strings.ToLower(inner), ""
	}
	return strings.ToLower(inner[:space+1]), inner[space+1:]
}

// headerReader tells what the headers of one file are, in order: it remembers
// the named sections met, since Ikemen GO reads the first of a name only
// (src/stage.go:1206-1214 @ 54d4148a).
type headerReader struct {
	// background is the name of the background read, lower case ("bg" for a
	// stage).
	background string
	seen       map[string]bool
}

func newHeaderReader(background string) *headerReader {
	return &headerReader{background: background, seen: map[string]bool{}}
}

// read classifies a line that starts with "[", as Ikemen GO's stage loader
// does: the elements are the sections whose name, up to a space or a tab, is
// the background's (src/stage.go:1190-1197), the controllers are found by the
// name without its last space (src/stage.go:1684-1688), an action by "begin "
// then "action " (src/anim.go:568-592), any other section by its whole name
// (all @ 54d4148a).
func (h *headerReader) read(line string) sectionHeader {
	name, rest := sectionName(line)
	if name == "" {
		return sectionHeader{kind: kindIgnored}
	}
	if name == "begin " {
		return actionHeader(rest)
	}
	blank := strings.IndexAny(name, " \t")
	if name == h.background || (blank >= 0 && name[:blank] == h.background) {
		return sectionHeader{kind: kindElement, name: elementName(line, h.background)}
	}
	switch strings.TrimSuffix(name, " ") {
	case h.background + "ctrldef":
		return sectionHeader{kind: kindCtrlDef, name: strings.TrimSpace(rest)}
	case h.background + "ctrl":
		return sectionHeader{kind: kindCtrl}
	}
	if blank >= 0 || h.seen[name] {
		return sectionHeader{kind: kindIgnored}
	}
	h.seen[name] = true
	return sectionHeader{kind: kindNamed, name: name}
}

// elementName is the text after the background's name in an element's header,
// as written.
func elementName(line, background string) string {
	inner, _, _ := strings.Cut(stripStageComment(line)[1:], "]")
	return strings.TrimSpace(inner[len(background):])
}

// actionHeader reads what follows "[Begin " in a header.
func actionHeader(rest string) sectionHeader {
	word, number, found := strings.Cut(rest, " ")
	if !found || !strings.EqualFold(word, "action") {
		return sectionHeader{kind: kindIgnored}
	}
	return sectionHeader{kind: kindAction, action: atoi(number)}
}

// HasBGDef reports whether the .def text def has a [BGDef] section, which every
// stage has and a character's, a lifebar's or a storyboard's .def has not. It
// finds the section as Parse does.
func HasBGDef(def []byte) bool {
	_, text := textbom.Split(def)
	headers := newHeaderReader(stageBackgroundName)
	lines := textbom.Lines(text)
	for lines.Scan() {
		line := stripStageComment(lines.Text())
		if !strings.HasPrefix(line, "[") {
			continue
		}
		header := headers.read(line)
		if header.kind == kindNamed && header.name == "bgdef" {
			return true
		}
	}
	return false
}
