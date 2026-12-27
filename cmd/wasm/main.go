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
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image/color"
	"syscall/js"
	"unsafe"

	"github.com/openkakutou/sff"
	stage "github.com/openkakutou/stage"
	"github.com/openkakutou/stage/cmd/wasm/internal/guard"
	"github.com/openkakutou/stage/cmd/wasm/internal/placer"
	"github.com/openkakutou/stage/cmd/wasm/internal/sheet"
)

// opened holds the stages a page has opened with openStage, until it closes
// them with closeStage.
var opened = placer.New()

// sheets holds the sprite sheets a page has opened with openSheet, until it
// closes them with closeSheet.
var sheets = sheet.New()

func main() {
	globalName := "OpenKakutouStage"
	js.Global().Set(globalName, js.ValueOf(map[string]any{
		"load":                   exported("load", func(err error) any { return loadResult(nil, err) }, load),
		"sectionSources":         exported("sectionSources", func(err error) any { return sectionSourcesResult(nil, err) }, sectionSources),
		"save":                   exported("save", func(err error) any { return saveResult(nil, err) }, save),
		"resolveAnimationFrames": exported("resolveAnimationFrames", func(err error) any { return resolveAnimationFramesResult(nil, err) }, resolveAnimationFrames),
		"resolveSprites":         exported("resolveSprites", func(err error) any { return []any{resolveSpritesResult(nil, 0, 0, err)} }, resolveSprites),
		"loadSpriteSheet":        exported("loadSpriteSheet", func(err error) any { return loadSpriteSheetResult(nil, err) }, loadSpriteSheet),
		"resolveBGCtrlState":     exported("resolveBGCtrlState", func(err error) any { return resolveBGCtrlStateResult(nil, err) }, resolveBGCtrlState),
		"resolveBGBlends":        exported("resolveBGBlends", func(err error) any { return resolveBGBlendsResult(nil, err) }, resolveBGBlends),
		"placeBGElements":        exported("placeBGElements", func(err error) any { return placeBGElementsResult(nil, err) }, placeBGElements),
		"openStage":              exported("openStage", func(err error) any { return openStageResult(0, err) }, openStage),
		"placeBGElementsOf":      exported("placeBGElementsOf", func(err error) any { return placementsJSONResult(nil, err) }, placeBGElementsOf),
		"setStageSprites":        exported("setStageSprites", func(err error) any { return errorResult(err) }, setStageSprites),
		"drawStage":              exported("drawStage", func(err error) any { return layersJSONResult(nil, err) }, drawStage),
		"closeStage":             exported("closeStage", func(err error) any { return errorResult(err) }, closeStage),
		"openSheet":              exported("openSheet", func(err error) any { return openSheetResult(0, nil, err) }, openSheet),
		"sheetSpritePNG":         exported("sheetSpritePNG", func(err error) any { return sheetSpritePNGResult(nil, err) }, sheetSpritePNG),
		"resolveSheetSprite":     exported("resolveSheetSprite", func(err error) any { return resolveSpritesResult(nil, 0, 0, err) }, resolveSheetSprite),
		"closeSheet":             exported("closeSheet", func(err error) any { return errorResult(err) }, closeSheet),
	}))

	// Registering js.FuncOf callbacks does not keep the Go runtime alive on
	// its own; block forever so OpenKakutouStage.load/save keep working for
	// the lifetime of the page.
	select {}
}

// exported wraps call as the JS function OpenKakutouStage.<name>: a panic
// inside it does not tear down the page's WASM instance, it comes back as the
// call's own documented result built by failure, with an error naming the call
// and the panic (see guard.Recover). Every export goes through it.
func exported(name string, failure func(error) any, call func(this js.Value, args []js.Value) any) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		return guard.Recover(name, failure, func() any { return call(this, args) })
	})
}

// load is OpenKakutouStage.load(defBytes) as seen from JS: defBytes is a
// Uint8Array (or any JS value js.CopyBytesToGo accepts) holding a stage
// .def file's raw bytes. It always returns a JS object shaped
// { stage: string|null, hasBGDef: boolean|null, versions: object|null,
// error: string|null }: error alone is non-null on a failure, and is null
// otherwise. hasBGDef is stage.HasBGDef, and versions is
// { mugen: [1, 1], ikemen: [1, 0, 0] }, stage.Stage's Versions. It never throws
// and never lets an internal panic escape to the JS caller.
func load(this js.Value, args []js.Value) any {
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

	result := loadResult(data, nil)
	mugen, ikemen := s.Versions()
	result["hasBGDef"] = stage.HasBGDef(defBytes)
	result["versions"] = map[string]any{
		"mugen":  []any{mugen[0], mugen[1]},
		"ikemen": []any{ikemen[0], ikemen[1], ikemen[2]},
	}
	return result
}

// sectionSources is OpenKakutouStage.sectionSources(defBytes) as seen from JS:
// stage.SectionSources of a .def file's raw bytes. It returns { sections, error },
// sections a JSON string of the list. Never throws.
func sectionSources(this js.Value, args []js.Value) any {
	if len(args) != 1 {
		return sectionSourcesResult(nil, fmt.Errorf("OpenKakutouStage.sectionSources: expected 1 argument (defBytes), got %d", len(args)))
	}
	defBytes, err := bytesFromJS(args[0])
	if err != nil {
		return sectionSourcesResult(nil, fmt.Errorf("OpenKakutouStage.sectionSources: defBytes: %w", err))
	}
	data, err := json.Marshal(stage.SectionSources(defBytes))
	if err != nil {
		return sectionSourcesResult(nil, fmt.Errorf("OpenKakutouStage.sectionSources: encoding result as JSON: %w", err))
	}
	return sectionSourcesResult(data, nil)
}

func sectionSourcesResult(sectionsJSON []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"sections": nil, "error": err.Error()}
	}
	return map[string]any{"sections": string(sectionsJSON), "error": nil}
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

// loadResult builds load's JS return shape, with what load adds to it on a
// success left null.
func loadResult(stageJSON []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"stage": nil, "hasBGDef": nil, "versions": nil, "error": err.Error()}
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
	return map[string]any{"bytes": bytesToJS(fileBytes), "error": nil}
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
// { group, image, offsetX, offsetY, flipH, flipV, scaleX, scaleY, angle },
// the frame as stage.ResolveBGFrame gives it, same order and length as the input
// requests — a request with a null/malformed animation resolves to the
// blank sentinel { group: -1, image: -1 } (mirrors stage.ResolveAnimationFrame's
// own "never panics, always returns a SpriteRef" contract) rather than
// failing that entry or the whole call. error is only set (sprites null)
// when requestsJSON itself cannot be parsed, or the argument count is
// wrong. Never throws.
func resolveAnimationFrames(this js.Value, args []js.Value) any {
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
		frame := stage.ResolveBGFrame(anim, req.ElapsedTicks)
		sprites[i] = map[string]any{
			"group": frame.Sprite.Group, "image": frame.Sprite.Image,
			"offsetX": frame.OffsetX, "offsetY": frame.OffsetY, "flipH": frame.FlipH, "flipV": frame.FlipV,
			"scaleX": frame.ScaleX, "scaleY": frame.ScaleY, "angle": frame.Angle,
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

// rgbaToJS copies a slice of decoded RGBA pixels into a flat JS Uint8Array
// (4 bytes per pixel, R/G/B/A in order) — the same transfer shape the sibling
// character repo's own resolveSprites uses. The slice is handed over as the
// bytes it already is (color.RGBA is its four bytes, in that order): writing
// them one by one was a sixth of the time of a sheet of PCX sprites.
func rgbaToJS(pixels []color.RGBA) js.Value {
	if len(pixels) == 0 {
		return bytesToJS(nil)
	}
	const pixelSize = int(unsafe.Sizeof(color.RGBA{}))
	return bytesToJS(unsafe.Slice((*byte)(unsafe.Pointer(&pixels[0])), pixelSize*len(pixels)))
}

// bytesToJS copies b into a new JS Uint8Array.
func bytesToJS(b []byte) js.Value {
	arr := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(arr, b)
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
	if len(args) != 1 {
		return resolveBGCtrlStateResult(nil, fmt.Errorf("OpenKakutouStage.resolveBGCtrlState: expected 1 argument (requestJSON), got %d", len(args)))
	}
	var req bgCtrlStateRequest
	if err := json.Unmarshal([]byte(args[0].String()), &req); err != nil {
		return resolveBGCtrlStateResult(nil, fmt.Errorf("OpenKakutouStage.resolveBGCtrlState: requestJSON: %w", err))
	}
	// One simulation for all the ticks: they cost only the distance between
	// one tick and the next when they increase.
	sim := stage.NewBGCtrlSimulation(req.Stage)
	perTick := make([]any, len(req.Ticks))
	for i, tick := range req.Ticks {
		// Round-trip through JSON so BGLayerState's struct tags stay the
		// single list of fields (js.ValueOf cannot take a struct).
		data, err := json.Marshal(sim.StateAt(tick))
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

// openStage is OpenKakutouStage.openStage(stageJSON) as seen from JS:
// stageJSON is a stage's JSON (load's "stage"). It keeps the stage, once, and
// returns { handle, error }: handle is a positive integer naming it for
// placeBGElementsOf and closeStage, null on error (unparsable JSON, a wrong
// argument count). The stage stays held until closeStage: a page that opens
// stages without closing them holds them until it unloads. Never throws.
func openStage(this js.Value, args []js.Value) any {
	if len(args) != 1 {
		return openStageResult(0, fmt.Errorf("OpenKakutouStage.openStage: expected 1 argument (stageJSON), got %d", len(args)))
	}
	var s stage.Stage
	if err := json.Unmarshal([]byte(args[0].String()), &s); err != nil {
		return openStageResult(0, fmt.Errorf("OpenKakutouStage.openStage: stageJSON: %w", err))
	}
	return openStageResult(opened.Open(s), nil)
}

// openStageResult builds the { handle, error } return shape; handle is null
// on error.
func openStageResult(handle int, err error) map[string]any {
	if err != nil {
		return map[string]any{"handle": nil, "error": err.Error()}
	}
	return map[string]any{"handle": handle, "error": nil}
}

// placeOpenedRequest is placeBGElementsOf's JSON input: placeRequest without
// the stage, which the handle names, and without the sprites, which come as an
// Int32Array.
type placeOpenedRequest struct {
	Tick   int            `json:"tick"`
	Camera stage.BGCamera `json:"camera"`
	View   stage.BGView   `json:"view"`
}

// spriteFields is the number of integers one sprite takes in the Int32Array
// placeBGElementsOf reads: width, height, axisX, axisY, offsetX, offsetY,
// flipH and flipV (0 or 1), the first fields of stage.BGSprite in that order.
// A frame's scale, its angle and the fraction of an offset do not fit: a page
// that wants them calls drawStage or placeBGElements.
const spriteFields = 8

// placeBGElementsOf is OpenKakutouStage.placeBGElementsOf(handle, requestJSON,
// sprites) as seen from JS: handle comes from openStage, requestJSON is a JSON
// { tick, camera, view } object (placeBGElements' without the stage and the
// sprites) and sprites is an Int32Array holding spriteFields integers per
// element, in element order, the sprite each shows at the tick (placeBGElements'
// "sprites"; an element without an entry is not drawn). Sprites are numbers
// in an array and placements come back as JSON text because decoding a JSON
// array of 90 objects took, in WASM, most of the time of a call. It returns
// { placementsJSON, error }: placementsJSON is the JSON text of the array of
// stage.BGPlacement, one per element in element order, as load's stage is the
// JSON text of the stage; error is set (placementsJSON null) for a handle that
// is not open, unparsable JSON, sprites that are not an Int32Array of whole
// sprites or a wrong argument count. Ticks may come in any order; consecutive
// increasing ticks are the cheap case. Never throws.
func placeBGElementsOf(this js.Value, args []js.Value) any {
	if len(args) != 3 {
		return placementsJSONResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElementsOf: expected 3 arguments (handle, requestJSON, sprites), got %d", len(args)))
	}
	handle, err := integerFromJS(args[0])
	if err != nil {
		return placementsJSONResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElementsOf: handle: %w", err))
	}
	var req placeOpenedRequest
	if err := json.Unmarshal([]byte(args[1].String()), &req); err != nil {
		return placementsJSONResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElementsOf: requestJSON: %w", err))
	}
	sprites, err := spritesFromJS(args[2])
	if err != nil {
		return placementsJSONResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElementsOf: sprites: %w", err))
	}
	placed, err := opened.Place(handle, req.Tick, req.Camera, req.View, sprites)
	if err != nil {
		return placementsJSONResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElementsOf: %w", err))
	}
	data, err := json.Marshal(placed)
	if err != nil {
		return placementsJSONResult(nil, fmt.Errorf("OpenKakutouStage.placeBGElementsOf: encoding placements: %w", err))
	}
	return placementsJSONResult(data, nil)
}

// spritesFromJS reads the sprites of an Int32Array of spriteFields integers
// each.
func spritesFromJS(v js.Value) ([]stage.BGSprite, error) {
	ints, err := int32sFromJS(v, spriteFields)
	if err != nil {
		return nil, err
	}
	sprites := make([]stage.BGSprite, len(ints)/spriteFields)
	for i := range sprites {
		n := ints[i*spriteFields : (i+1)*spriteFields]
		sprites[i] = stage.BGSprite{
			Width: n[0], Height: n[1], AxisX: n[2], AxisY: n[3],
			OffsetX: float64(n[4]), OffsetY: float64(n[5]), FlipH: n[6] != 0, FlipV: n[7] != 0,
		}
	}
	return sprites, nil
}

// int32sFromJS reads an Int32Array whose length is a multiple of perItem.
func int32sFromJS(v js.Value, perItem int) ([]int, error) {
	if !v.InstanceOf(js.Global().Get("Int32Array")) {
		return nil, fmt.Errorf("expected an Int32Array, got %v", v.Type())
	}
	count := v.Get("length").Int()
	if count%perItem != 0 {
		return nil, fmt.Errorf("expected %d integers per item, got a length of %d", perItem, count)
	}
	raw := make([]byte, 4*count)
	bytesView := js.Global().Get("Uint8Array").New(v.Get("buffer"), v.Get("byteOffset"), v.Get("byteLength"))
	js.CopyBytesToGo(raw, bytesView)
	ints := make([]int, count)
	for i := range ints {
		ints[i] = int32At(raw, i)
	}
	return ints, nil
}

// int32At reads the index-th little-endian int32 of raw, as a typed array of
// a WebAssembly host holds it.
func int32At(raw []byte, index int) int {
	return int(int32(binary.LittleEndian.Uint32(raw[4*index:])))
}

// placementsJSONResult builds placeBGElementsOf's { placementsJSON, error }
// return shape. Exactly one field is ever non-null.
func placementsJSONResult(placementsJSON []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"placementsJSON": nil, "error": err.Error()}
	}
	return map[string]any{"placementsJSON": string(placementsJSON), "error": nil}
}

// closeStage is OpenKakutouStage.closeStage(handle) as seen from JS: it frees
// the stage opened as handle, which can no longer be used. Returns { error }:
// null on success, else the reason (a handle that is not open, a wrong
// argument count). Never throws.
func closeStage(this js.Value, args []js.Value) any {
	if len(args) != 1 {
		return errorResult(fmt.Errorf("OpenKakutouStage.closeStage: expected 1 argument (handle), got %d", len(args)))
	}
	handle, err := integerFromJS(args[0])
	if err != nil {
		return errorResult(fmt.Errorf("OpenKakutouStage.closeStage: handle: %w", err))
	}
	if err := opened.Close(handle); err != nil {
		return errorResult(fmt.Errorf("OpenKakutouStage.closeStage: %w", err))
	}
	return errorResult(nil)
}

// errorResult builds the { error } return shape of the calls that give nothing back.
func errorResult(err error) map[string]any {
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"error": nil}
}

// integerFromJS reads an integer, a handle or a sprite's number, which must be a JS number.
func integerFromJS(v js.Value) (int, error) {
	if v.Type() != js.TypeNumber {
		return 0, fmt.Errorf("expected a number, got %v", v.Type())
	}
	f := v.Float()
	if f != float64(int(f)) {
		return 0, fmt.Errorf("expected an integer, got %v", f)
	}
	return int(f), nil
}

// sheetFields is the number of integers one sprite of the sheet's table takes
// in the Int32Array setStageSprites reads: group, image, width, height, axisX,
// axisY.
const sheetFields = 6

// setStageSprites is OpenKakutouStage.setStageSprites(handle, table) as seen
// from JS: table is an Int32Array of sheetFields integers per sprite of the
// stage's sprite sheet (group, image, width, height, axisX, axisY; the
// loadSpriteSheet metadata), given once after openStage and replacing any table
// given before. Returns { error }: null, or the reason (a handle that is not
// open, a table that is not an Int32Array of whole sprites, a wrong argument
// count). Never throws.
func setStageSprites(this js.Value, args []js.Value) any {
	if len(args) != 2 {
		return errorResult(fmt.Errorf("OpenKakutouStage.setStageSprites: expected 2 arguments (handle, table), got %d", len(args)))
	}
	handle, err := integerFromJS(args[0])
	if err != nil {
		return errorResult(fmt.Errorf("OpenKakutouStage.setStageSprites: handle: %w", err))
	}
	ints, err := int32sFromJS(args[1], sheetFields)
	if err != nil {
		return errorResult(fmt.Errorf("OpenKakutouStage.setStageSprites: table: %w", err))
	}
	table := make([]placer.SheetSprite, len(ints)/sheetFields)
	for i := range table {
		n := ints[i*sheetFields : (i+1)*sheetFields]
		table[i] = placer.SheetSprite{Group: n[0], Image: n[1], Width: n[2], Height: n[3], AxisX: n[4], AxisY: n[5]}
	}
	if err := opened.SetSprites(handle, table); err != nil {
		return errorResult(fmt.Errorf("OpenKakutouStage.setStageSprites: %w", err))
	}
	return errorResult(nil)
}

// drawStage is OpenKakutouStage.drawStage(handle, requestJSON) as seen from JS:
// requestJSON is a JSON { tick, camera, view } object. It returns { layersJSON,
// error }: layersJSON is the JSON text of the array of placer.Layer, every layer
// to draw at the tick, back to front: { index, group, image, placeholder,
// placement, blend }; error is set (layersJSON null) for a handle that is not
// open, unparsable JSON or a wrong argument count. Never throws.
func drawStage(this js.Value, args []js.Value) any {
	if len(args) != 2 {
		return layersJSONResult(nil, fmt.Errorf("OpenKakutouStage.drawStage: expected 2 arguments (handle, requestJSON), got %d", len(args)))
	}
	handle, err := integerFromJS(args[0])
	if err != nil {
		return layersJSONResult(nil, fmt.Errorf("OpenKakutouStage.drawStage: handle: %w", err))
	}
	var req placeOpenedRequest
	if err := json.Unmarshal([]byte(args[1].String()), &req); err != nil {
		return layersJSONResult(nil, fmt.Errorf("OpenKakutouStage.drawStage: requestJSON: %w", err))
	}
	layers, err := opened.Draw(handle, req.Tick, req.Camera, req.View)
	if err != nil {
		return layersJSONResult(nil, fmt.Errorf("OpenKakutouStage.drawStage: %w", err))
	}
	data, err := json.Marshal(layers)
	if err != nil {
		return layersJSONResult(nil, fmt.Errorf("OpenKakutouStage.drawStage: encoding layers: %w", err))
	}
	return layersJSONResult(data, nil)
}

// layersJSONResult builds drawStage's { layersJSON, error } return shape.
func layersJSONResult(layersJSON []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"layersJSON": nil, "error": err.Error()}
	}
	return map[string]any{"layersJSON": string(layersJSON), "error": nil}
}

// openSheet is OpenKakutouStage.openSheet(sffBytes) as seen from JS: sffBytes
// is a Uint8Array holding a .sff sprite sheet, version 1 or 2. It keeps the
// sheet, once, and returns { handle, spritesJSON, error }: handle is a positive
// integer naming it for sheetSpritePNG, resolveSheetSprite and closeSheet;
// spritesJSON is the JSON text of its sprites, each number once,
// { group, image, width, height, axisX, axisY, palette, format }
// (sheet.Sprite). Both are null on error. The sheet stays held until
// closeSheet. Never throws.
func openSheet(this js.Value, args []js.Value) any {
	if len(args) != 1 {
		return openSheetResult(0, nil, fmt.Errorf("OpenKakutouStage.openSheet: expected 1 argument (sffBytes), got %d", len(args)))
	}
	sffBytes, err := bytesFromJS(args[0])
	if err != nil {
		return openSheetResult(0, nil, fmt.Errorf("OpenKakutouStage.openSheet: sffBytes: %w", err))
	}
	handle, err := sheets.Open(sffBytes)
	if err != nil {
		return openSheetResult(0, nil, err)
	}
	sprites, err := sheets.Sprites(handle)
	if err != nil {
		return openSheetResult(0, nil, fmt.Errorf("OpenKakutouStage.openSheet: %w", err))
	}
	data, err := json.Marshal(sprites)
	if err != nil {
		return openSheetResult(0, nil, fmt.Errorf("OpenKakutouStage.openSheet: encoding result as JSON: %w", err))
	}
	return openSheetResult(handle, data, nil)
}

// openSheetResult builds the { handle, spritesJSON, error } return shape.
func openSheetResult(handle int, spritesJSON []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"handle": nil, "spritesJSON": nil, "error": err.Error()}
	}
	return map[string]any{"handle": handle, "spritesJSON": string(spritesJSON), "error": nil}
}

// sheetSpritePNG is OpenKakutouStage.sheetSpritePNG(handle, group, image) as
// seen from JS. Returns { png, error }: png is a Uint8Array holding a PNG file
// that decodes to the pixels resolveSheetSprite gives, null for a sprite the
// sheet does not store as a PNG, or whose PNG a browser might not decode as
// this module does; that is no error: decode it with resolveSheetSprite. error
// is set for a handle that is not open or a sprite the sheet lacks. Never
// throws.
func sheetSpritePNG(this js.Value, args []js.Value) any {
	handle, group, image, err := sheetSpriteFromJS(args)
	if err != nil {
		return sheetSpritePNGResult(nil, fmt.Errorf("OpenKakutouStage.sheetSpritePNG: %w", err))
	}
	file, err := sheets.PNG(handle, group, image)
	if err != nil {
		return sheetSpritePNGResult(nil, fmt.Errorf("OpenKakutouStage.sheetSpritePNG: %w", err))
	}
	return sheetSpritePNGResult(file, nil)
}

// sheetSpritePNGResult builds the { png, error } return shape.
func sheetSpritePNGResult(file []byte, err error) map[string]any {
	if err != nil {
		return map[string]any{"png": nil, "error": err.Error()}
	}
	if file == nil {
		return map[string]any{"png": nil, "error": nil}
	}
	return map[string]any{"png": bytesToJS(file), "error": nil}
}

// resolveSheetSprite is OpenKakutouStage.resolveSheetSprite(handle, group,
// image) as seen from JS: it decodes one sprite of a sheet opened with
// openSheet with its own palette, and returns one entry of resolveSprites'
// result, { pixels, width, height, error }. Never throws.
func resolveSheetSprite(this js.Value, args []js.Value) any {
	handle, group, image, err := sheetSpriteFromJS(args)
	if err != nil {
		return resolveSpritesResult(nil, 0, 0, fmt.Errorf("OpenKakutouStage.resolveSheetSprite: %w", err))
	}
	return resolveSpritesResult(sheets.Pixels(handle, group, image))
}

// sheetSpriteFromJS reads the (handle, group, image) arguments naming one
// sprite of an opened sheet.
func sheetSpriteFromJS(args []js.Value) (handle, group, image int, err error) {
	if len(args) != 3 {
		return 0, 0, 0, fmt.Errorf("expected 3 arguments (handle, group, image), got %d", len(args))
	}
	var numbers [3]int
	for i, name := range []string{"handle", "group", "image"} {
		numbers[i], err = integerFromJS(args[i])
		if err != nil {
			return 0, 0, 0, fmt.Errorf("%s: %w", name, err)
		}
	}
	return numbers[0], numbers[1], numbers[2], nil
}

// closeSheet is OpenKakutouStage.closeSheet(handle) as seen from JS: it frees
// the sheet opened as handle. Returns { error }: null on success, else the
// reason (a handle that is not open, a wrong argument count). Never throws.
func closeSheet(this js.Value, args []js.Value) any {
	if len(args) != 1 {
		return errorResult(fmt.Errorf("OpenKakutouStage.closeSheet: expected 1 argument (handle), got %d", len(args)))
	}
	handle, err := integerFromJS(args[0])
	if err != nil {
		return errorResult(fmt.Errorf("OpenKakutouStage.closeSheet: handle: %w", err))
	}
	if err := sheets.Close(handle); err != nil {
		return errorResult(fmt.Errorf("OpenKakutouStage.closeSheet: %w", err))
	}
	return errorResult(nil)
}
