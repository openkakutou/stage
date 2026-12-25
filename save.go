package stage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
)

// SerializeDef produces .def bytes for s, the write-path counterpart to
// Parse/ParseDocument, designed for a caller (e.g. a WASM host) that only
// ever holds a Stage as an edited in-memory value plus the original file's
// bytes — never a Document.
//
// original is the .def file's own previously loaded bytes — empty when s
// describes a brand new stage with no original file yet.
//
// With no original, s is written whole by Serialize. With an original, and s,
// once normalized the same way a JSON round trip already normalizes it (see
// normalizeStageForJSON), equal to what parsing original itself produces, the
// original bytes are written back out verbatim — a byte-exact round trip,
// matching Document's existing guarantee.
//
// Otherwise the original is edited in place and only the lines of the edited
// keys change: a changed value is replaced on its own line (the parts of a
// list that did not change keep their text), a key the file lacks is added
// after the last key of its section, a key the model no longer writes loses
// its line, a section the file lacks is added after the section that precedes
// it in Serialize's order. An element, a BGCtrl controller or group, or a
// [Begin Action N] block that is added, removed or moved is one section added,
// removed or moved. Comments, unknown keys and sections, key order, line ends,
// a byte order mark and the encoding of every other byte are kept. See
// .vibe/decisions/019-an-edit-changes-its-own-lines-only.md, which replaces
// .vibe/decisions/011 and the fresh write of decision 005.
//
// The text made is parsed again and must give s (the ground line Parse works
// out aside). When it does not, SerializeDef returns an error naming the first
// field that differs, and never a text that loses an edit: s is a stage that
// Parse could not produce (Hires false with XScaleWritten true), or holds a
// value the format cannot carry (a ';' in a name). Document is unchanged:
// mutating Document.Stage still has no effect on Document.Serialize.
func SerializeDef(original []byte, s Stage) ([]byte, error) {
	edited := s
	normalizeStageForJSON(&edited)
	edited.BGCtrlDefs = withoutEmptyHeaderless(edited.BGCtrlDefs)

	if len(original) > 0 {
		doc, err := ParseDocument(bytes.NewReader(original))
		if err != nil {
			return nil, fmt.Errorf("stage: parsing original stage definition for save: %w", err)
		}

		baseline := doc.Stage
		normalizeStageForJSON(&baseline)

		if sameAsJSON(baseline, edited) {
			var buf bytes.Buffer
			if err := doc.Serialize(&buf); err != nil {
				return nil, fmt.Errorf("stage: writing unmodified stage definition: %w", err)
			}
			return buf.Bytes(), nil
		}

		return patchOriginal(original, baseline, edited)
	}

	var buf bytes.Buffer
	if err := Serialize(&buf, edited); err != nil {
		return nil, fmt.Errorf("stage: serializing edited stage definition: %w", err)
	}
	return buf.Bytes(), nil
}

// withoutEmptyHeaderless is defs without a first group that has neither a header
// nor a controller left: nothing in a file says it.
func withoutEmptyHeaderless(defs []BGCtrlDef) []BGCtrlDef {
	if len(defs) > 0 && defs[0].NoHeader && len(defs[0].Controllers) == 0 {
		return defs[1:]
	}
	return defs
}

// normalizeStageForJSON returns a deep copy of s in which every nil slice
// or map reachable from it is replaced by an empty non-nil one. The rule is
// generic (reflect-based), so no field list is kept here: a new collection
// field is covered automatically. It is needed so a caller round-tripping
// an unmodified Stage through JSON (where an absent/empty list becomes
// "[]", not "null") is never spuriously treated as an edit by SerializeDef,
// mirroring character's own normalizeCharacterInfoForJSON. s itself, and
// the arrays it shares, are never written to.
func normalizeStageForJSON(s *Stage) {
	out := reflect.New(reflect.TypeOf(*s)).Elem()
	normalizeValue(out, reflect.ValueOf(*s))
	*s = out.Interface().(Stage)
}

func normalizeValue(dst, src reflect.Value) {
	switch src.Kind() {
	case reflect.Slice:
		n := reflect.MakeSlice(src.Type(), src.Len(), src.Len())
		for i := 0; i < src.Len(); i++ {
			normalizeValue(n.Index(i), src.Index(i))
		}
		dst.Set(n)
	case reflect.Map:
		n := reflect.MakeMapWithSize(src.Type(), src.Len())
		iter := src.MapRange()
		for iter.Next() {
			v := reflect.New(src.Type().Elem()).Elem()
			normalizeValue(v, iter.Value())
			n.SetMapIndex(iter.Key(), v)
		}
		dst.Set(n)
	case reflect.Struct:
		for i := 0; i < src.NumField(); i++ {
			if !dst.Field(i).CanSet() {
				continue
			}
			normalizeValue(dst.Field(i), src.Field(i))
		}
	case reflect.Ptr:
		if src.IsNil() {
			return
		}
		n := reflect.New(src.Type().Elem())
		normalizeValue(n.Elem(), src.Elem())
		dst.Set(n)
	default:
		dst.Set(src)
	}
}

// sameAsJSON reports whether a and b are equal once each has made a JSON
// round trip. A WASM host hands SerializeDef a Stage that went through
// JSON, where each byte of invalid UTF-8 became U+FFFD: comparing the
// round-tripped copies keeps an unchanged Shift-JIS or Latin-1 stage equal
// to its parsed baseline, while the values written out stay the caller's
// own bytes.
func sameAsJSON(a, b Stage) bool {
	ra, ok := throughJSON(a)
	if !ok {
		return false
	}
	rb, ok := throughJSON(b)
	if !ok {
		return false
	}
	return reflect.DeepEqual(ra, rb)
}

// throughJSON is s after a JSON round trip, normalized like SerializeDef's
// inputs; ok is false when s cannot be encoded.
func throughJSON(s Stage) (Stage, bool) {
	raw, err := json.Marshal(s)
	if err != nil {
		return Stage{}, false
	}
	var out Stage
	if err := json.Unmarshal(raw, &out); err != nil {
		return Stage{}, false
	}
	normalizeStageForJSON(&out)
	return out, true
}
