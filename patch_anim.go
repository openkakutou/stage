package stage

import (
	"fmt"
	"slices"
	"strings"
)

// An edited [Begin Action N] block is changed frame by frame, as character
// does for .air (decision 020): a frame kept stays as written, a frame changed
// is written again on its own line (its comment kept), a frame added or removed
// is one line added or removed, and comments, Clsn lines, blank lines and
// every other line stay where they are. The block read back must give the
// animation asked for; when it does not, the block is written whole (the old
// behaviour, comments lost).

// frameOpKind says what happens to a frame between the baseline animation and
// the edited one.
type frameOpKind int

const (
	frameKeep frameOpKind = iota
	frameModify
	frameRemove
	frameInsert
)

type frameOp struct {
	kind frameOpKind
	from int // index in the baseline frames (keep, modify, remove)
	to   int // index in the edited frames (keep, modify, insert)
}

// diffFrames matches baseline and edited frames: frames equal in order first
// (longest common run), then the frames left between two matches are paired in
// order as changed in place, and the surplus is added or removed.
func diffFrames(base, edited []BGAnimFrame) []frameOp {
	n, m := len(base), len(edited)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if base[i] == edited[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var ops []frameOp
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && base[i] == edited[j]:
			ops = append(ops, frameOp{kind: frameKeep, from: i, to: j})
			i++
			j++
		case i < n && (j >= m || lcs[i+1][j] >= lcs[i][j+1]):
			ops = append(ops, frameOp{kind: frameRemove, from: i, to: -1})
			i++
		default:
			ops = append(ops, frameOp{kind: frameInsert, from: -1, to: j})
			j++
		}
	}
	return pairChanged(ops)
}

// pairChanged turns each run of removals followed or preceded by insertions
// into frames changed in place, in order.
func pairChanged(ops []frameOp) []frameOp {
	var out []frameOp
	for k := 0; k < len(ops); {
		if ops[k].kind == frameKeep {
			out = append(out, ops[k])
			k++
			continue
		}
		end := k
		var removed, inserted []frameOp
		for end < len(ops) && ops[end].kind != frameKeep {
			if ops[end].kind == frameRemove {
				removed = append(removed, ops[end])
			} else {
				inserted = append(inserted, ops[end])
			}
			end++
		}
		paired := len(removed)
		if len(inserted) < paired {
			paired = len(inserted)
		}
		for x := 0; x < paired; x++ {
			out = append(out, frameOp{kind: frameModify, from: removed[x].from, to: inserted[x].to})
		}
		out = append(out, removed[paired:]...)
		out = append(out, inserted[paired:]...)
		k = end
	}
	return out
}

// blockLine is one line of a block with what it is.
type blockLine struct {
	text  string
	frame int  // index of the frame it holds, -1 when none
	loop  bool // a Loopstart line
	clsn  bool // a Clsn line
}

func classifyBlockLines(lines []string) []blockLine {
	out := make([]blockLine, len(lines))
	frames := 0
	for i, raw := range lines {
		bl := blockLine{text: raw, frame: -1}
		code := stripStageComment(raw)
		switch {
		case code == "" || strings.HasPrefix(code, "["):
		case strings.HasPrefix(strings.ToLower(code), "loopstart"):
			bl.loop = true
		case startsAsFrameLine(code):
			_, read := parseBGAnimFrameLine(code)
			if read {
				bl.frame = frames
				frames++
			}
		case strings.HasPrefix(strings.ToLower(code), "clsn"):
			bl.clsn = true
		}
		out[i] = bl
	}
	return out
}

// frameLineText writes a frame as a line, the spacing of the original line's
// leading blanks and its trailing comment kept.
func frameLineText(original string, frame BGAnimFrame, eol string) string {
	indent := original[:len(original)-len(strings.TrimLeft(original, " \t"))]
	comment := ""
	if idx := strings.IndexByte(original, ';'); idx != -1 {
		code := strings.TrimRight(original[:idx], " \t")
		comment = strings.TrimRight(original[len(code):], "\r\n")
	}
	text := fmt.Sprintf("%d,%d, %d,%d, %d%s", frame.Sprite.Group, frame.Sprite.Image, frame.OffsetX, frame.OffsetY, frame.Time, frameSuffix(frame))
	return indent + text + comment + eol
}

// editBlock writes the block of lines (header included) so that it reads as
// edited, changing the frame lines edited and no other. It returns false when
// the text made does not read back as edited.
func editBlock(lines []string, number int, base, edited BGAnimation, eol string) (string, bool) {
	for _, moveMarker := range []bool{false, true} {
		text := assembleBlock(lines, base, edited, eol, moveMarker)
		if blockReadsAs(text, number, edited) {
			return text, true
		}
	}
	return "", false
}

func assembleBlock(lines []string, base, edited BGAnimation, eol string, moveMarker bool) string {
	classified := classifyBlockLines(lines)
	header := 0
	for i, bl := range classified {
		if strings.HasPrefix(stripStageComment(bl.text), "[") {
			header = i
			break
		}
	}
	// The line of each baseline frame, and the lines before it since the
	// previous frame line.
	frameAt := map[int]int{}
	for i, bl := range classified {
		if bl.frame >= 0 {
			frameAt[bl.frame] = i
		}
	}
	markerText := "Loopstart" + eol
	for _, bl := range classified {
		if bl.loop {
			markerText = strings.TrimRight(bl.text, "\r\n") + eol
			break
		}
	}
	var out strings.Builder
	for i := 0; i <= header; i++ {
		out.WriteString(classified[i].text)
	}
	cursor := header + 1 // next original line not written
	// emitUntil writes the original lines up to (not including) stop.
	emitUntil := func(stop int) {
		var held []string
		for ; cursor < stop; cursor++ {
			bl := classified[cursor]
			if bl.loop && moveMarker {
				continue
			}
			held = append(held, bl.text)
		}
		for _, text := range held {
			out.WriteString(text)
		}
	}
	marker := func(to int) {
		if moveMarker && edited.LoopStart > 0 && to == edited.LoopStart {
			out.WriteString(markerText)
		}
	}
	for _, op := range diffFrames(base.Frames, edited.Frames) {
		switch op.kind {
		case frameInsert:
			marker(op.to)
			out.WriteString(frameLineText("", edited.Frames[op.to], eol))
		case frameKeep, frameModify:
			line := frameAt[op.from]
			emitUntil(line)
			marker(op.to)
			if op.kind == frameKeep {
				out.WriteString(classified[line].text)
			} else {
				out.WriteString(frameLineText(classified[line].text, edited.Frames[op.to], lineEOL(classified[line].text)))
			}
			cursor = line + 1
		case frameRemove:
			line := frameAt[op.from]
			// Clsn lines directly above the frame belong to it.
			stop := line
			for stop-1 >= cursor && classified[stop-1].clsn {
				stop--
			}
			emitUntil(stop)
			cursor = line + 1
		}
	}
	if moveMarker && edited.LoopStart > 0 && edited.LoopStart >= len(edited.Frames) {
		out.WriteString(markerText)
	}
	emitUntil(len(classified))
	return out.String()
}

// blockReadsAs parses the block and says whether it gives the animation.
func blockReadsAs(text string, number int, want BGAnimation) bool {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	stage, err := Parse(strings.NewReader(text))
	if err != nil {
		return false
	}
	got, ok := stage.Animations[number]
	if !ok {
		return false
	}
	if len(got.Frames) == 0 && len(want.Frames) == 0 {
		return true
	}
	// The Interpolate lines of the block stay where they are: an editor that
	// does not know them sends an animation without their lists.
	return got.LoopStart == want.LoopStart && slices.Equal(got.Frames, want.Frames)
}
