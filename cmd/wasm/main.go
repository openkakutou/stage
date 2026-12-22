//go:build js && wasm

// Command wasm is the WASM entrypoint for the stage library: thin
// syscall/js glue exposing stage.Parse (via load) and stage.SerializeDef
// (via save) to a browser (or any JS host) as global functions, so a
// consumer can load and edit a MUGEN/Ikemen stage without a Go toolchain
// of its own.
//
// It carries no logic beyond argument conversion, calling into the root
// stage package, and marshaling results to JSON — all real behavior lives
// in that package, which is unit-tested independently of this file (see
// .vibe/decisions/005-wasm-entrypoint-mirrors-character-load-save-shape.md).
// This file's own behavior is instead verified by smoke.mjs, a Node.js
// script that loads the built module the way a real JS consumer would —
// syscall/js code cannot run under the plain `go test` toolchain. Mirrors
// character's own cmd/wasm/main.go.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"syscall/js"

	"github.com/openkakutou/sff"
	stage "github.com/openkakutou/stage"
)

func main() {
	globalName := "OpenKakutouStage"
	js.Global().Set(globalName, js.ValueOf(map[string]any{
		"load":                   js.FuncOf(load),
		"save":                   js.FuncOf(save),
		"resolveAnimationFrames": js.FuncOf(resolveAnimationFrames),
		"resolveSprites":         js.FuncOf(resolveSprites),
		"loadSpriteSheet":        js.FuncOf(loadSpriteSheet),
		"resolveBGCtrlState":     js.FuncOf(resolveBGCtrlState),
		"resolveBGBlends":        js.FuncOf(resolveBGBlends),
		"placeBGElements":        js.FuncOf(placeBGElements),
	}))

	// Registering js.FuncOf callbacks does not keep the Go runtime alive on
	// its own; block forever so OpenKakutouStage.load/save keep working for
	// the lifetime of the page.
	select {}
}

// load is OpenKakutouStage.load(defBytes) as seen from JS: defBytes is a
// Uint8Array (or any JS value js.CopyBytesToGo accepts) holding a stage
// .def file's raw bytes. It always returns a JS object shaped
// { stage: string|null, error: string|null } — exactly one of the two
// fields is non-null — never throws and never lets an internal panic
// escape to the JS caller.
func load(this js.Value, args []js.Value) any {
	defer func() {
		// A panic here would otherwise propagate out of the js.Func
		// callback and tear down the whole page's WASM instance; recover
		// is this boundary's own responsibility, not Parse's (which
		// already returns descriptive errors for every malformed-input
		// path it knows about).
		recover()
	}()

	if len(args) != 1 {
		return loadResult(nil, fmt.Errorf("OpenKakutouStage.load: expected 1 argument (defBytes), got %d", len(args)))
	}

	defBytes, err := bytesFromJS(args[0])
	if err != nil {
		return loadResult(nil, fmt.Errorf("OpenKakutouStage.load: defBytes: %w", err))
	}

	s, err := stage.Parse(bytes.NewReader(defBytes))
	if err != nil {
		return loadResult(nil, err)
	}

	data, err := json.Marshal(s)
	if err != nil {
		return loadResult(nil, fmt.Errorf("OpenKakutouStage.load: encoding result as JSON: %w", err))
	}

	return loadResult(data, nil)
}

// bytesFromJS copies a JS Uint8Array-like value into a Go []byte via
// js.CopyBytesToGo, the standard syscall/js conversion. It returns a
// descriptive error instead of panicking if v is not a byte-array-like
// value (e.g. undefined, or missing a numeric "length").
func bytesFromJS(v js.Value) (b []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			b, err = nil, fmt.Errorf("expected a byte array, got %v (%v)", v, r)
		}
	}()

	length := v.Get("length").Int()
	buf := make([]byte, length)
	js.CopyBytesToGo(buf, v)
	return buf, nil
}

// loadResult builds load's { stage, error } JS return shape. Exactly one
// field is ever non-null.
func loadResult(stageJSON []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"stage": nil, "error": err.Error()}
	}
	return map[string]any{"stage": string(stageJSON), "error": nil}
}

// save is OpenKakutouStage.save(originalDefBytes, editedStageJSON) as seen
// from JS: originalDefBytes is a Uint8Array holding the .def file's
// previously loaded bytes (an empty array for a brand new stage with no
// original file yet), editedStageJSON is a JSON string matching load's own
// "stage" field shape — the caller's current in-memory representation,
// edited or not. Returns { bytes, error }: on success bytes is a
// Uint8Array of the serialized .def file — byte-exact to originalDefBytes
// when editedStageJSON describes no real change, freshly generated text
// otherwise (see stage.SerializeDef) — and error is null; on failure bytes
// is null and error is a descriptive string. Never throws.
func save(this js.Value, args []js.Value) any {
	defer func() {
		// See load's identical recover() — a panic here would otherwise
		// tear down the whole page's WASM instance.
		recover()
	}()

	if len(args) != 2 {
		return saveResult(nil, fmt.Errorf("OpenKakutouStage.save: expected 2 arguments (originalDefBytes, editedStageJSON), got %d", len(args)))
	}

	original, err := bytesFromJS(args[0])
	if err != nil {
		return saveResult(nil, fmt.Errorf("OpenKakutouStage.save: originalDefBytes: %w", err))
	}

	var s stage.Stage
	if err := json.Unmarshal([]byte(args[1].String()), &s); err != nil {
		return saveResult(nil, fmt.Errorf("OpenKakutouStage.save: editedStageJSON: %w", err))
	}

	out, err := stage.SerializeDef(original, s)
	if err != nil {
		return saveResult(nil, err)
	}
	return saveResult(out, nil)
}

// saveResult builds save's { bytes, error } JS return shape. Exactly one
// field is ever non-null. bytes is transferred as a Uint8Array, since the
// caller's next step is typically offering it as a browser download.
func saveResult(fileBytes []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"bytes": nil, "error": err.Error()}
	}
	arr := js.Global().Get("Uint8Array").New(len(fileBytes))
	js.CopyBytesToJS(arr, fileBytes)
	return map[string]any{"bytes": arr, "error": nil}
}

// animationFrameRequest is one entry of resolveAnimationFrames's input
// array: the raw animation data for one BG element (typically read
// straight from a prior load result's stage.animations[actionNumber]) and
// how far into its playback that element currently is. Animation is a
// pointer so a JSON `null` (an ActionNumber with no matching parsed
// "[Begin Action N]" block) decodes to a nil value rather than a
// zero-value struct indistinguishable from "present but empty" — both
// resolve identically below, but keeping them distinct in the decoded
// request costs nothing and matches the JSON's own shape.
type animationFrameRequest struct {
	Animation    *stage.BGAnimation `json:"animation"`
	ElapsedTicks int                `json:"elapsedTicks"`
}

// resolveAnimationFrames is OpenKakutouStage.resolveAnimationFrames(requestsJSON)
// as seen from JS: requestsJSON is a JSON-encoded array of
// { animation, elapsedTicks } requests, one per animated BG element that
// needs resolving this rendered frame — a single call batches every
// element rather than one WASM call each, since each JS↔WASM crossing
// carries fixed overhead that would otherwise multiply by element count on
// every single animation frame (see
// .vibe/decisions/007-batched-resolve-animation-frames-wasm-call.md).
// A request's animation is the same BGAnimation shape load's own
// stage.animations[actionNumber] already exposes, or null when no block
// matches that element's ActionNumber.
//
// Returns { sprites, error }: on success sprites is an array of
// { group, image, offsetX, offsetY, flipH, flipV } sprite references with the
// frame's offset and flips, same order and length as the input
// requests — a request with a null/malformed animation resolves to the
// blank sentinel { group: -1, image: -1 } (mirrors stage.ResolveAnimationFrame's
// own "never panics, always returns a SpriteRef" contract) rather than
// failing that entry or the whole call. error is only set (sprites null)
// when requestsJSON itself cannot be parsed, or the argument count is
// wrong. Never throws.
func resolveAnimationFrames(this js.Value, args []js.Value) any {
	defer func() {
		// See load's identical recover() — a panic here would otherwise
		// tear down the whole page's WASM instance.
		recover()
	}()

	if len(args) != 1 {
		return resolveAnimationFramesResult(nil, fmt.Errorf("OpenKakutouStage.resolveAnimationFrames: expected 1 argument (requestsJSON), got %d", len(args)))
	}

	var requests []animationFrameRequest
	if err := json.Unmarshal([]byte(args[0].String()), &requests); err != nil {
		return resolveAnimationFramesResult(nil, fmt.Errorf("OpenKakutouStage.resolveAnimationFrames: requestsJSON: %w", err))
	}

	sprites := make([]map[string]any, len(requests))
	for i, req := range requests {
		var anim stage.BGAnimation
		if req.Animation != nil {
			anim = *req.Animation
		}
		frame := stage.ResolveBGAnimFrame(anim, req.ElapsedTicks)
		sprites[i] = map[string]any{
			"group": frame.Sprite.Group, "image": frame.Sprite.Image,
			"offsetX": frame.OffsetX, "offsetY": frame.OffsetY, "flipH": frame.FlipH, "flipV": frame.FlipV,
		}
	}

	return resolveAnimationFramesResult(sprites, nil)
}

// resolveAnimationFramesResult builds resolveAnimationFrames's
// { sprites, error } JS return shape. Exactly one field is ever non-null.
func resolveAnimationFramesResult(sprites []map[string]any, err error) map[string]any {
	if err != nil {
		return map[string]any{"sprites": nil, "error": err.Error()}
	}
	result := make([]any, len(sprites))
	for i, s := range sprites {
		result[i] = s
	}
	return map[string]any{"sprites": result, "error": nil}
}

// resolveSprites is OpenKakutouStage.resolveSprites(sffBytes, requests,
// overrideBytes) as seen from JS: sffBytes is a Uint8Array holding a
// loaded .sff sprite sheet's raw bytes, requests is a JS array of
// [group, image] pairs to resolve against it, and overrideBytes is an
// optional Uint8Array of external .act palette bytes (undefined/null means
// "use the sprite's own palette"). Returns one { pixels, width, height,
// error } result per request, same order — batched in a single call
// rather than one per sprite, mirroring the sibling character repo's own
// resolveSprites (see .vibe/backlog/010, which this item follows). A
// request naming a sprite absent from the sheet, or malformed sffBytes,
// never throws or crashes the module — each affected entry reports a
// descriptive error instead. This function carries no logic of its own
// beyond argument conversion and batching: all real decoding lives in the
// external sff module's ResolveSpritePixels.
func resolveSprites(this js.Value, args []js.Value) any {
	defer func() {
		// See load's identical recover() — a panic here would otherwise
		// tear down the whole page's WASM instance.
		recover()
	}()

	if len(args) != 3 {
		return []any{resolveSpritesResult(nil, 0, 0, fmt.Errorf("OpenKakutouStage.resolveSprites: expected 3 arguments (sffBytes, requests, overrideBytes), got %d", len(args)))}
	}

	sffBytes, err := bytesFromJS(args[0])
	if err != nil {
		return []any{resolveSpritesResult(nil, 0, 0, fmt.Errorf("OpenKakutouStage.resolveSprites: sffBytes: %w", err))}
	}

	override, overrideErr := overridePaletteFromJS(args[2])

	n := args[1].Get("length").Int()
	r := bytes.NewReader(sffBytes)
	results := make([]any, n)
	for i := 0; i < n; i++ {
		if overrideErr != nil {
			results[i] = resolveSpritesResult(nil, 0, 0, fmt.Errorf("OpenKakutouStage.resolveSprites: overrideBytes: %w", overrideErr))
			continue
		}
		group, image, err := spriteRequestFromJS(args[1].Index(i))
		if err != nil {
			results[i] = resolveSpritesResult(nil, 0, 0, fmt.Errorf("OpenKakutouStage.resolveSprites: requests[%d]: %w", i, err))
			continue
		}
		pixels, width, height, err := sff.ResolveSpritePixels(r, group, image, override)
		results[i] = resolveSpritesResult(pixels, width, height, err)
	}
	return results
}

// loadSpriteSheet is OpenKakutouStage.loadSpriteSheet(sffBytes) as seen from
// JS: sffBytes is a Uint8Array holding a .sff sprite sheet's raw bytes.
// Returns { spriteGroups, error }, exactly one field non-null: spriteGroups
// is the JSON string of sff.Load's []SpriteGroup (metadata only: size, axis,
// palette index, never pixels; see resolveSprites for those) — the same
// shape the sff module's own OpenKakutouSff.load returns. Never throws.
func loadSpriteSheet(this js.Value, args []js.Value) any {
	defer func() {
		// See load's identical recover().
		recover()
	}()

	if len(args) != 1 {
		return loadSpriteSheetResult(nil, fmt.Errorf("OpenKakutouStage.loadSpriteSheet: expected 1 argument (sffBytes), got %d", len(args)))
	}

	sffBytes, err := bytesFromJS(args[0])
	if err != nil {
		return loadSpriteSheetResult(nil, fmt.Errorf("OpenKakutouStage.loadSpriteSheet: sffBytes: %w", err))
	}

	groups, err := sff.Load(bytes.NewReader(sffBytes))
	if err != nil {
		return loadSpriteSheetResult(nil, err)
	}
	if groups == nil {
		groups = []sff.SpriteGroup{}
	}

	data, err := json.Marshal(groups)
	if err != nil {
		return loadSpriteSheetResult(nil, fmt.Errorf("OpenKakutouStage.loadSpriteSheet: encoding result as JSON: %w", err))
	}
	return loadSpriteSheetResult(data, nil)
}

// loadSpriteSheetResult builds loadSpriteSheet's { spriteGroups, error }
// JS return shape. Exactly one field is ever non-null.
func loadSpriteSheetResult(spriteGroupsJSON []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"spriteGroups": nil, "error": err.Error()}
	}
	return map[string]any{"spriteGroups": string(spriteGroupsJSON), "error": nil}
}

// overridePaletteFromJS decodes v as an external .act palette override, or
// returns (nil, nil) when v is JS undefined/null — the two values a
// caller uses to mean "no override, use the sprite's own palette". Any
// other value, including an empty Uint8Array, is decoded via
// sff.DecodeExternalPalette and its own validation (wrong size, etc.)
// surfaces as err, never a silent fallback to no override.
func overridePaletteFromJS(v js.Value) (*sff.Palette, error) {
	if v.IsUndefined() || v.IsNull() {
		return nil, nil
	}
	b, err := bytesFromJS(v)
	if err != nil {
		return nil, err
	}
	p, err := sff.DecodeExternalPalette(b)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// spriteRequestFromJS reads one [group, image] pair from requests[i] as
// seen from JS. Returns a descriptive error instead of panicking if v is
// not a length-2 array-like value.
func spriteRequestFromJS(v js.Value) (group, image int, err error) {
	defer func() {
		if r := recover(); r != nil {
			group, image, err = 0, 0, fmt.Errorf("expected a [group, image] pair, got %v (%v)", v, r)
		}
	}()

	if length := v.Get("length").Int(); length != 2 {
		return 0, 0, fmt.Errorf("expected a [group, image] pair (length 2), got length %d", length)
	}
	return v.Index(0).Int(), v.Index(1).Int(), nil
}

// resolveSpritesResult builds resolveSprites's { pixels, width, height,
// error } JS return shape for one resolved sprite. On error,
// pixels/width/height are explicitly nil/0/0 rather than left undefined.
func resolveSpritesResult(pixels []color.RGBA, width, height int, err error) map[string]any {
	if err != nil {
		return map[string]any{"pixels": nil, "width": 0, "height": 0, "error": err.Error()}
	}
	return map[string]any{"pixels": rgbaToJS(pixels), "width": width, "height": height, "error": nil}
}

// rgbaToJS converts a slice of decoded RGBA pixels into a flat JS
// Uint8Array (4 bytes per pixel, R/G/B/A in order) — the same transfer
// shape the sibling character repo's own resolveSprites uses.
func rgbaToJS(pixels []color.RGBA) js.Value {
	buf := make([]byte, len(pixels)*4)
	for i, p := range pixels {
		buf[i*4], buf[i*4+1], buf[i*4+2], buf[i*4+3] = p.R, p.G, p.B, p.A
	}
	arr := js.Global().Get("Uint8Array").New(len(buf))
	js.CopyBytesToJS(arr, buf)
	return arr
}

// bgCtrlStateRequest is resolveBGCtrlState's input: a stage (same shape as
// load's stage) and the ticks to resolve it at.
type bgCtrlStateRequest struct {
	Stage stage.Stage `json:"stage"`
	Ticks []int       `json:"ticks"`
}

// resolveBGCtrlState is OpenKakutouStage.resolveBGCtrlState(requestJSON) as
// seen from JS: requestJSON is a JSON { stage, ticks } object. Returns
// { states, error }: on success states holds one array of layer states
// (stage.BGLayerState) per tick, in ticks order, each in element order. error
// is only set (states null) when requestJSON cannot be parsed or the
// argument count is wrong. Never throws.
func resolveBGCtrlState(this js.Value, args []js.Value) any {
	defer func() {
		// See load's identical recover().
		recover()
	}()

	if len(args) != 1 {
		return resolveBGCtrlStateResult(nil, fmt.Errorf("OpenKakutouStage.resolveBGCtrlState: expected 1 argument (requestJSON), got %d", len(args)))
	}
	var req bgCtrlStateRequest
	if err := json.Unmarshal([]byte(args[0].String()), &req); err != nil {
		return resolveBGCtrlStateResult(nil, fmt.Errorf("OpenKakutouStage.resolveBGCtrlState: requestJSON: %w", err))
	}
	perTick := make([]any, len(req.Ticks))
	for i, tick := range req.Ticks {
		// Round-trip through JSON so BGLayerState's struct tags stay the
		// single list of fields (js.ValueOf cannot take a struct).
		data, err := json.Marshal(stage.ResolveBGCtrlState(req.Stage, tick))
		if err != nil {
			return resolveBGCtrlStateResult(nil, fmt.Errorf("OpenKakutouStage.resolveBGCtrlState: encoding states: %w", err))
		}
		var row []any
		if err := json.Unmarshal(data, &row); err != nil {
			return resolveBGCtrlStateResult(nil, fmt.Errorf("OpenKakutouStage.resolveBGCtrlState: decoding states: %w", err))
		}
		perTick[i] = row
	}
	return resolveBGCtrlStateResult(perTick, nil)
}

// resolveBGCtrlStateResult builds the { states, error } return shape.
func resolveBGCtrlStateResult(states []any, err error) map[string]any {
	if err != nil {
		return map[string]any{"states": nil, "error": err.Error()}
	}
	return map[string]any{"states": states, "error": nil}
}

// bgBlendRequest is one entry of resolveBGBlends's input array: a BG element
// as load returns it, its animation (null for a layer that shows a single
// sprite) and how far into it the layer is.
type bgBlendRequest struct {
	Element      stage.BGElement    `json:"element"`
	Animation    *stage.BGAnimation `json:"animation"`
	ElapsedTicks int                `json:"elapsedTicks"`
}

// resolveBGBlends is OpenKakutouStage.resolveBGBlends(requestsJSON) as seen
// from JS: requestsJSON is a JSON-encoded array of { element, animation,
// elapsedTicks } requests. Returns { blends, error }: blends has one
// { mode, src, dst, masked } per request, in the same order (stage.ResolveBGBlend);
// error is only set (blends null) when requestsJSON cannot be parsed or the
// argument count is wrong. Never throws.
func resolveBGBlends(this js.Value, args []js.Value) any {
	defer func() {
		// See load's identical recover().
		recover()
	}()

	if len(args) != 1 {
		return resolveBGBlendsResult(nil, fmt.Errorf("OpenKakutouStage.resolveBGBlends: expected 1 argument (requestsJSON), got %d", len(args)))
	}
	var requests []bgBlendRequest
	if err := json.Unmarshal([]byte(args[0].String()), &requests); err != nil {
		return resolveBGBlendsResult(nil, fmt.Errorf("OpenKakutouStage.resolveBGBlends: requestsJSON: %w", err))
	}
	blends := make([]any, len(requests))
	for i, req := range requests {
		var anim stage.BGAnimation
		if req.Animation != nil {
			anim = *req.Animation
		}
		blend := stage.ResolveBGBlend(req.Element, anim, req.ElapsedTicks)
		blends[i] = map[string]any{"mode": string(blend.Mode), "src": blend.Src, "dst": blend.Dst, "masked": blend.Masked}
	}
	return resolveBGBlendsResult(blends, nil)
}

// resolveBGBlendsResult builds the { blends, error } return shape.
func resolveBGBlendsResult(blends []any, err error) map[string]any {
	if err != nil {
		return map[string]any{"blends": nil, "error": err.Error()}
	}
	return map[string]any{"blends": blends, "error": nil}
}

// placeRequest is placeBGElements's input: a stage (same shape as load's
// stage), the tick, the camera and the view, and the sprite each element shows
// at the tick, in element order.
type placeRequest struct {
	Stage   stage.Stage      `json:"stage"`
	Tick    int              `json:"tick"`
	Camera  stage.BGCamera   `json:"camera"`
	View    stage.BGView     `json:"view"`
	Sprites []stage.BGSprite `json:"sprites"`
}

// placeBGElements is OpenKakutouStage.placeBGElements(requestJSON) as seen
// from JS: requestJSON is a JSON { stage, tick, camera, view, sprites } object
// (see placeRequest). It resolves the elements' controller state at the tick
// and returns { placements, error }: placements has one stage.BGPlacement per
// element, in element order, all in one call; error is only set (placements
// null) when requestJSON cannot be parsed or the argument count is wrong.
// Never throws.
func placeBGElements(this js.Value, args []js.Value) any {
	defer func() {
		// See load's identical recover().
		recover()
	}()

	if len(args) != 1 {
		return placeBGElementsResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElements: expected 1 argument (requestJSON), got %d", len(args)))
	}
	var req placeRequest
	if err := json.Unmarshal([]byte(args[0].String()), &req); err != nil {
		return placeBGElementsResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElements: requestJSON: %w", err))
	}
	states := stage.ResolveBGCtrlState(req.Stage, req.Tick)
	placed := stage.PlaceBGElements(&req.Stage, states, req.Sprites, req.Camera, req.View, nil)
	// Round-trip through JSON so BGPlacement's struct tags stay the single
	// list of fields (js.ValueOf cannot take a struct).
	data, err := json.Marshal(placed)
	if err != nil {
		return placeBGElementsResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElements: encoding placements: %w", err))
	}
	var rows []any
	if err := json.Unmarshal(data, &rows); err != nil {
		return placeBGElementsResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElements: decoding placements: %w", err))
	}
	return placeBGElementsResult(rows, nil)
}

// placeBGElementsResult builds the { placements, error } return shape.
func placeBGElementsResult(placements []any, err error) map[string]any {
	if err != nil {
		return map[string]any{"placements": nil, "error": err.Error()}
	}
	return map[string]any{"placements": placements, "error": nil}
}
