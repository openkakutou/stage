package stage

import (
	"math"
	"strconv"
	"strings"
	"unicode"
)

// atoi reads an integer as Ikemen GO's Atoi does (src/common.go:191-224 @
// 54d4148a): surrounding whitespace is trimmed, then an optional sign and the
// leading digits are read; the first other byte stops the read, so "3x" is 3
// and "abc" is 0. A value beyond the int32 range reads as its nearest bound.
func atoi(s string) int {
	s = strings.TrimSpace(s)
	negative := strings.HasPrefix(s, "-")
	digits := s
	if negative || strings.HasPrefix(s, "+") {
		digits = s[1:]
	}
	// The negative side allows one more: -2147483648 is a valid int32.
	limit := int64(math.MaxInt32)
	if negative {
		limit++
	}
	var n int64
	for i := 0; i < len(digits) && digits[i] >= '0' && digits[i] <= '9'; i++ {
		n = n*10 + int64(digits[i]-'0')
		if n > limit {
			if negative {
				return math.MinInt32
			}
			return math.MaxInt32
		}
	}
	if negative {
		return int(-n)
	}
	return int(n)
}

// atof reads a float as Ikemen GO's Atof does (src/common.go:226-270 @
// 54d4148a): an optional sign, leading digits with at most one decimal
// point, and an optional exponent ("1e2", "25e-1"); the first other byte
// stops the read, so "2.5x" is 2.5 and "abc" is 0.
// shortcut: two known gaps from Ikemen GO ("-1e-2" reads -100 there, -0.01
// here; an overflow reads +Inf there, 0 here), recorded in decision 015 point
// 6; upgrade if a real stage relies on them.
func atof(s string) float64 {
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
	end = withExponent(s, end)
	f, err := strconv.ParseFloat(s[:end], 64)
	if err != nil {
		return 0
	}
	return f
}

// withExponent returns the end of the number in s that starts at 0 and whose
// mantissa ends at end, extended over an exponent: 'e' or 'E', an optional
// sign and at least one digit. Without one, it returns end.
func withExponent(s string, end int) int {
	if end >= len(s) || (s[end] != 'e' && s[end] != 'E') {
		return end
	}
	i := end + 1
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		i++
	}
	digitsStart := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == digitsStart {
		return end
	}
	return i
}

// readList reads the comma-separated pieces into out, one piece per field. A
// blank piece keeps its field's value, and pieces beyond len(out) are ignored.
func readList[T int | float64](pieces []string, parse func(string) T, out []*T) {
	for i, piece := range pieces {
		if i >= len(out) {
			return
		}
		if strings.TrimSpace(piece) != "" {
			*out[i] = parse(piece)
		}
	}
}

// readInts reads an integer list as Ikemen GO's ReadI32 does (src/common.go:
// 1102-1116 @ 54d4148a): each comma-separated piece is read with atoi.
func readInts(value string, out ...*int) {
	readList(strings.Split(value, ","), atoi, out)
}

// readFloats reads a float list as Ikemen GO's ReadF32 does (src/common.go:
// 1118-1131 @ 54d4148a).
func readFloats(value string, out ...*float64) {
	readList(strings.Split(value, ","), atof, out)
}

// readIntsForStage reads an integer list as Ikemen GO's readI32ForStage does
// (src/common.go:1150-1166 @ 54d4148a): the list stops after the first piece
// that still contains whitespace once its leading whitespace is dropped.
func readIntsForStage(value string, out ...*int) {
	readList(piecesForStage(value), atoi, out)
}

// readFloatsForStage reads a float list as Ikemen GO's readF32ForStage does
// (src/common.go:1190-1209 @ 54d4148a); see readIntsForStage.
func readFloatsForStage(value string, out ...*float64) {
	readList(piecesForStage(value), atof, out)
}

// piecesForStage splits value on commas the way Ikemen GO reads its stage
// lists (readI32ForStage, readI32CsvForStage; common.go:1150-1166, 1211-1223
// @ 54d4148a): leading whitespace of each piece is dropped, empty pieces are
// kept so positions hold, and the list ends after the first piece that
// contains whitespace.
func piecesForStage(value string) []string {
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

// readFloatAsInt reads value as a float and keeps its whole part, for a key
// Ikemen GO reads as a float into a field this model keeps as an integer.
func readFloatAsInt(value string, out *int) {
	f := float64(*out)
	readFloats(value, &f)
	*out = int(f)
}

// readOptionalInt reads value into *out, allocating it, unless its first
// comma part is blank: ReadI32 writes nothing then (src/common.go:1102-1116 @
// 54d4148a), so an unset pointer stays nil.
func readOptionalInt(value string, out **int) {
	first, _, _ := strings.Cut(value, ",")
	if strings.TrimSpace(first) == "" {
		return
	}
	n := 0
	if *out != nil {
		n = **out
	}
	readInts(value, &n)
	*out = &n
}

// readOptionalFloat reads value into *out, allocating it, unless its first
// comma part is blank: ReadF32 writes nothing then (src/common.go:1118-1131 @
// 54d4148a), so an unset pointer stays nil.
func readOptionalFloat(value string, out **float64) {
	first, _, _ := strings.Cut(value, ",")
	if strings.TrimSpace(first) == "" {
		return
	}
	n := 0.0
	if *out != nil {
		n = **out
	}
	readFloats(value, &n)
	*out = &n
}

// readBool reads value as Ikemen GO's ReadBool does (src/common.go:1134-1148
// @ 54d4148a): a non-zero number, by atoi, is true; a blank value keeps *out.
func readBool(value string, out *bool) {
	first, _, _ := strings.Cut(value, ",")
	if strings.TrimSpace(first) == "" {
		return
	}
	*out = atoi(first) != 0
}

// readOptionalBool reads value into *out, allocating it, unless value is blank.
func readOptionalBool(value string, out **bool) {
	first, _, _ := strings.Cut(value, ",")
	if strings.TrimSpace(first) == "" {
		return
	}
	on := false
	readBool(value, &on)
	*out = &on
}

// readPresentInt reads value into *out, allocating it, when value is not
// empty: ReadI32 reports such a key as present even when it writes nothing, as
// for "," (src/common.go:1102-1116 @ 54d4148a), and the value is then 0.
func readPresentInt(value string, out **int) {
	if strings.TrimSpace(value) == "" {
		return
	}
	n := 0
	if *out != nil {
		n = **out
	}
	readInts(value, &n)
	*out = &n
}
