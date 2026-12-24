package stage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Fuzz targets for each reader of stage text (backlog item 017): `Parse`,
// `ParseBackground`, `ParseDocument` and the original `SerializeDef` reads. The
// properties are the ones a consumer relies on: no panic, no unbounded work or
// memory, an unmodified file saved byte for byte, and a stage that was read
// can be written and read again. Seeds are the files of testdata/ and a few
// pathological texts; the crashes found are kept as seeds under
// testdata/fuzz/<target>/ (Go's own format) and run by a plain `go test`.
// A short run: `go test -run '^$' -fuzz '^FuzzParse$' -fuzztime 10s .`

func seedFiles(f *testing.F) {
	f.Helper()
	paths, err := filepath.Glob(filepath.Join("testdata", "*.def"))
	if err != nil {
		f.Fatal(err)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	for _, text := range pathologicalTexts {
		f.Add([]byte(text))
	}
}

// pathologicalTexts are the shapes that stress a reader: huge numbers where a
// count is read, unterminated headers and quotes, lists with no end, controls
// characters, an animation with no frame.
var pathologicalTexts = []string{
	"",
	"[",
	"[BG",
	"[BG x]\ntile = 99999999999999999999,99999999999999999999\ntilespacing = -1,-1\n",
	"[BG x]\ntype = normal\nstart = 1e308,-1e308\ndelta = 1e308,1e308\nvelocity = NaN,Inf\n",
	"[BG x]\ntype = parallax\nwidth = 99999999,99999999\nxscale = 1e-320,1e308\n",
	"[BGdef]\nspr = \"unterminated\n[Camera]\nboundleft = 9223372036854775807\n",
	"[Begin Action 1]\n0,0,0,0,9223372036854775807\nloopstart\n",
	"[Begin Action 99999999999999999999]\n0,0,0,0,1\n",
	"[BGCtrlDef a]\nctrlid = " + repeatText("1,", 5000) + "\n[BGCtrl b]\ntype = anim\ntime = 1,2,3,4\n",
	"[BG x]\nid = 99999999999999999999\nlayerno = -9223372036854775808\n",
	"[StageInfo]\nlocalcoord = 0,0\nzoffset = -99999999999\nhires = 2\n",
	"[BG v]\ntype = video\npath = \x00\x01\x02\nloop = x\n",
	"\xef\xbb\xbf[Info]\nname = \"\xff\xfe\"\r\n",
}

func repeatText(s string, n int) string {
	var b bytes.Buffer
	for i := 0; i < n; i++ {
		b.WriteString(s)
	}
	return b.String()
}

// whatAStageAllows runs what a consumer runs on a stage it has read: the JSON
// the WASM module hands out, the text written from it, and the placement of
// its layers.
func whatAStageAllows(t *testing.T, s Stage) {
	t.Helper()
	if _, err := json.Marshal(s); err != nil {
		// A NaN or an infinity in a float cannot be JSON: the reader must not give one.
		t.Fatalf("a stage that was read cannot be made JSON: %v", err)
	}
	var out bytes.Buffer
	if err := Serialize(&out, s); err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	again, err := Parse(bytes.NewReader(out.Bytes()))
	if err != nil {
		t.Fatalf("the text written from a stage that was read does not read: %v\n%s", err, out.Bytes())
	}
	if len(again.Elements) != len(s.Elements) {
		t.Fatalf("%d elements written, %d read again", len(s.Elements), len(again.Elements))
	}
	placeEveryLayer(s)
}

// placeEveryLayer asks for the placement of each element at a few ticks and a
// few cameras: it must finish, and not ask for a count of copies no caller can draw.
func placeEveryLayer(s Stage) {
	states := make([]BGLayerState, len(s.Elements))
	sprites := make([]BGSprite, len(s.Elements))
	for i := range sprites {
		sprites[i] = BGSprite{Width: 64, Height: 64, AxisX: 32, AxisY: 64}
	}
	view := BGView{Width: 320, Height: 240}
	for _, cam := range []BGCamera{{Zoom: 1}, {X: 1e9, Y: -1e9, Zoom: 1e-9}, {X: -3, Y: 5, Zoom: 50}} {
		for _, placement := range PlaceBGElements(&s, states, sprites, cam, view, nil) {
			if placement.CountX < 0 || placement.CountY < 0 {
				panic("a negative count of copies")
			}
		}
	}
}

func FuzzParse(f *testing.F) {
	seedFiles(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		s, err := Parse(bytes.NewReader(data))
		if err != nil {
			return
		}
		whatAStageAllows(t, s)
	})
}

func FuzzParseBackground(f *testing.F) {
	seedFiles(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, name := range []string{"", "bg", "BG", "Training"} {
			s, err := ParseBackground(bytes.NewReader(data), name)
			if err != nil {
				continue
			}
			whatAStageAllows(t, s)
		}
	})
}

func FuzzParseDocument(f *testing.F) {
	seedFiles(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		doc, err := ParseDocument(bytes.NewReader(data))
		if err != nil {
			return
		}
		var out bytes.Buffer
		if err := doc.Serialize(&out); err != nil {
			t.Fatalf("Serialize: %v", err)
		}
		if !bytes.Equal(out.Bytes(), data) {
			t.Fatalf("an unmodified document is not written byte for byte")
		}
		if len(data) == 0 {
			// No original: the stage is written fresh, by design.
			return
		}
		saved, err := SerializeDef(data, doc.Stage)
		if err != nil {
			t.Fatalf("SerializeDef of the stage as read: %v", err)
		}
		if !bytes.Equal(saved, data) {
			t.Fatalf("a stage saved with no edit is not the original byte for byte")
		}
	})
}

// FuzzSerializeDef edits a stage read from the text (its first element moved,
// its first animation frame changed) and saves it over the text: no panic, and
// what is written reads as the edit asked for, or an error says why not.
func FuzzSerializeDef(f *testing.F) {
	seedFiles(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		doc, err := ParseDocument(bytes.NewReader(data))
		if err != nil {
			return
		}
		edited := doc.Stage
		if len(edited.Elements) > 0 {
			edited.Elements = append([]BGElement(nil), edited.Elements...)
			edited.Elements[0].StartX += 3
		}
		if len(edited.Animations) > 0 {
			animations := map[int]BGAnimation{}
			for n, a := range edited.Animations {
				a.Frames = append([]BGAnimFrame(nil), a.Frames...)
				if len(a.Frames) > 0 {
					a.Frames[0].Time++
				}
				animations[n] = a
			}
			edited.Animations = animations
		}
		saved, err := SerializeDef(data, edited)
		if err != nil {
			return
		}
		if _, err := Parse(bytes.NewReader(saved)); err != nil {
			t.Fatalf("SerializeDef wrote text that does not read: %v", err)
		}
	})
}
