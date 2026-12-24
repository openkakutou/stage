package placer

import (
	"encoding/json"
	"math"
	"testing"

	stage "github.com/openkakutou/stage"
)

// FuzzDraw is the module's entry for the JSON a page gives it: a stage, a tick
// and a camera it did not check. Drawing must finish quickly and not panic
// (the exported call recovers a panic into an error, but an error for a stage
// that loaded is a failure of the preview), whatever the numbers are
// (backlog item 017).
func FuzzDraw(f *testing.F) {
	seed, err := json.Marshal(movingStage())
	if err != nil {
		f.Fatal(err)
	}
	f.Add(seed, 0, 0.0, 0.0, 1.0)
	f.Add(seed, 9, 40.0, -3.0, 0.5)
	f.Add(seed, math.MaxInt32, 1e9, -1e9, 1e-9)
	f.Add([]byte(`{"elements":[{"type":"normal","tileX":2147483647,"tileY":2147483647,"tileSpacingX":0,"tileSpacingY":0,"deltaX":1e308,"deltaY":-1e308}]}`), 5, 0.0, 0.0, 1.0)
	f.Fuzz(func(t *testing.T, data []byte, tick int, camX, camY, zoom float64) {
		var s stage.Stage
		if err := json.Unmarshal(data, &s); err != nil {
			return
		}
		if tick < 0 || tick > 1_000_000 {
			// A caller's tick is the preview's own clock: a day of play is 5 million.
			tick %= 1_000_000
			if tick < 0 {
				tick = -tick
			}
		}
		r := New()
		h := r.Open(s)
		defer func() { _ = r.Close(h) }()
		layers, err := r.Draw(h, tick, stage.BGCamera{X: camX, Y: camY, Zoom: zoom}, stage.BGView{Width: 320, Height: 240})
		if err != nil {
			t.Fatalf("Draw: %v", err)
		}
		for _, layer := range layers {
			p := layer.Placement
			if p.CountX < 0 || p.CountY < 0 || p.CountX > 4096 || p.CountY > 4096 {
				t.Fatalf("a layer asks for %dx%d copies", p.CountX, p.CountY)
			}
		}
		if _, err := json.Marshal(layers); err != nil {
			t.Fatalf("the layers cannot be made JSON: %v", err)
		}
	})
}
