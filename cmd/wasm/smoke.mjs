#!/usr/bin/env node
// smoke.mjs is a Node.js verification harness for the WASM entrypoint built
// from this directory (see main.go) — it exercises the module the same way
// a browser consumer would (fetch/instantiate the .wasm, call the exposed
// global function, read back the result), without requiring an actual
// browser. It is not part of `go test` — syscall/js glue cannot run under
// the plain Go toolchain — and doubles as a minimal usage example for a JS
// consumer. Mirrors character's own cmd/wasm/smoke.mjs.
//
// Usage: node cmd/wasm/smoke.mjs [path/to/stage.wasm]
// (defaults to ./stage.wasm, relative to the repo root)

import { execSync } from "node:child_process";
import { readFileSync } from "node:fs";
import path from "node:path";
import { isDeepStrictEqual } from "node:util";
import { fileURLToPath } from "node:url";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..");
const wasmPath = path.resolve(process.argv[2] || path.join(repoRoot, "stage.wasm"));

const goroot = execSync("go env GOROOT").toString().trim();
const wasmExecPath = path.join(goroot, "lib", "wasm", "wasm_exec.js");

// wasm_exec.js defines a global `Go` constructor; importing it for its
// side effect is the same pattern used to load it in a browser <script> tag.
await import(`file://${wasmExecPath}`);

const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(wasmPath), go.importObject);
go.run(instance); // does not return: keeps the Go runtime (and its registered functions) alive

function toUint8Array(relativePath) {
	return new Uint8Array(readFileSync(path.join(repoRoot, relativePath)));
}

function assert(condition, message) {
	if (!condition) {
		console.error(`FAIL: ${message}`);
		process.exitCode = 1;
	} else {
		console.log(`ok - ${message}`);
	}
}

const defBytes = toUint8Array("cmd/wasm/testdata/sample.def");

// --- load: nominal path ---
const okResult = globalThis.OpenKakutouStage.load(defBytes);
assert(okResult.error === null, `nominal load reports no error (got: ${okResult.error})`);
assert(typeof okResult.stage === "string", "nominal load returns a stage JSON string");

const stage = JSON.parse(okResult.stage ?? "null");
assert(stage?.musicFile === "sound/theme.mp3", `stage musicFile is "sound/theme.mp3" (got: ${stage?.musicFile})`);
assert(stage?.bgDef?.spriteFile === "stage0.sff", `stage spriteFile is "stage0.sff" (got: ${stage?.bgDef?.spriteFile})`);
assert(stage?.bgDef?.zOffset === 220, `stage zOffset is 220 (got: ${stage?.bgDef?.zOffset})`);
assert(stage?.bgDef?.verticalFollow === 0.35, `stage verticalFollow is 0.35 (got: ${stage?.bgDef?.verticalFollow})`);
assert(stage?.bgDef?.floorTension === 24, `stage floorTension is 24 (got: ${stage?.bgDef?.floorTension})`);
assert(stage?.bgDef?.tensionLow === 120, `stage tensionLow is 120 (got: ${stage?.bgDef?.tensionLow})`);
assert(stage?.bgDef?.tensionHigh === 420, `stage tensionHigh is 420 (got: ${stage?.bgDef?.tensionHigh})`);
assert(stage?.bgDef?.overdrawHigh === 100, `stage overdrawHigh is 100 (got: ${stage?.bgDef?.overdrawHigh})`);
assert(stage?.bgDef?.cutLow === 25, `stage cutLow is 25 (got: ${stage?.bgDef?.cutLow})`);
assert(stage?.bgDef?.cutHigh === 0, `stage cutHigh is 0 (got: ${stage?.bgDef?.cutHigh})`);
assert(stage?.bgDef?.yScrollSpeed === 0.5, `stage yScrollSpeed is 0.5 (got: ${stage?.bgDef?.yScrollSpeed})`);
assert(stage?.bgDef?.lowestCap === true && stage?.bgDef?.autoZoom === true, "stage lowestCap and autoZoom are true");
assert(stage?.bgDef?.tension === 50, `stage tension is 50, the Ikemen GO default (got: ${stage?.bgDef?.tension})`);
assert(stage?.bgDef?.startZoom === 0.8, `stage startZoom is 0.8 (got: ${stage?.bgDef?.startZoom})`);
assert(stage?.bgDef?.zoomAnchorBottom === true, `stage zoomAnchorBottom is true (got: ${stage?.bgDef?.zoomAnchorBottom})`);
assert(stage?.bgDef?.zoomInDelay === 12 && stage?.bgDef?.zoomInSpeed === 0.5, "stage zoomInDelay is 12 and zoomInSpeed 0.5");
assert(stage?.bgDef?.zoomOutSpeed === null, `stage zoomOutSpeed is null, absent (got: ${stage?.bgDef?.zoomOutSpeed})`);
assert(stage?.bgDef?.tensionVel === 2.5 && stage?.bgDef?.autoCenter === true, "stage tensionVel is 2.5 and autoCenter true");
assert(stage?.playerStarts?.players?.[0]?.x === -90 && stage?.playerStarts?.players?.[1]?.x === 95, "stage player 1 and 2 start x are -90 and 95");
assert(stage?.playerStarts?.players?.[2]?.x === -115 && stage?.playerStarts?.partnerSpacing === 25, "player 3 follows player 1 by the partner spacing (-115)");
assert(stage?.shadow?.intensity === 90 && JSON.stringify(stage?.shadow?.color) === '{"r":10,"g":20,"b":30}', "stage shadow intensity is 90 and colour 10,20,30");
assert(stage?.shadow?.fadeEnd === -400 && stage?.shadow?.fadeBegin === -100 && stage?.shadow?.projection === "perspective", "stage shadow fades from -100 to -400, perspective");
assert(stage?.shadow?.yScale === 0.4 && stage?.shadow?.shader?.textures?.[0]?.anim === -1, "stage shadow yScale defaults to 0.4, shader texture anim to -1");
assert(stage?.reflection?.intensity === 60 && stage?.reflection?.layerNo === -1 && stage?.reflection?.yScale === 1, "stage reflection intensity 60, layerNo -1, yScale defaults to 1");
assert(Array.isArray(stage?.elements) && stage.elements.length === 3, "stage has 3 BG elements");
assert(stage?.elements?.[1]?.type === "parallax", `second element is parallax (got: ${stage?.elements?.[1]?.type})`);
assert(stage?.elements?.[2]?.type === "anim", `third element is anim (got: ${stage?.elements?.[2]?.type})`);
assert(stage?.elements?.[1]?.yScaleStart === 450, `parallax yScaleStart is 450 (got: ${stage?.elements?.[1]?.yScaleStart})`);
assert(stage?.elements?.[1]?.yScaleDelta === 1.1, `parallax yScaleDelta is 1.1 (got: ${stage?.elements?.[1]?.yScaleDelta})`);
assert(JSON.stringify(stage?.elements?.[1]?.window) === "[0,0,639,479]", `parallax window is [0,0,639,479] (got: ${JSON.stringify(stage?.elements?.[1]?.window)})`);
assert(stage?.elements?.[1]?.windowDeltaY === 0.25, `parallax windowDeltaY is 0.25 (got: ${stage?.elements?.[1]?.windowDeltaY})`);
assert(stage?.elements?.[0]?.window === null, "an element without window has window null");
assert(stage?.elements?.[2]?.actionNumber === 200, `third element's actionNumber is 200 (got: ${stage?.elements?.[2]?.actionNumber})`);

// --- load: the raw animation block referenced by the anim element is exposed ---
const torchAnim = stage?.animations?.["200"];
assert(torchAnim !== undefined, "stage.animations exposes the parsed action 200 block");
assert(Array.isArray(torchAnim?.frames) && torchAnim.frames.length === 2, `action 200 has 2 frames (got: ${torchAnim?.frames?.length})`);
assert(torchAnim?.frames?.[0]?.time === 10, `action 200's first frame lasts 10 ticks (got: ${torchAnim?.frames?.[0]?.time})`);

// --- load: a .def with no [Music] section at all still loads successfully,
// with musicFile left empty (backlog item 013's own acceptance criterion) ---
const noMusicResult = globalThis.OpenKakutouStage.load(
	new TextEncoder().encode("[Info]\nname = No Music Stage\n"),
);
assert(noMusicResult.error === null, `no-[Music]-section load reports no error (got: ${noMusicResult.error})`);
const noMusicStage = JSON.parse(noMusicResult.stage ?? "null");
assert(noMusicStage?.musicFile === "", `no-[Music]-section load has empty musicFile (got: ${JSON.stringify(noMusicStage?.musicFile)})`);

// --- load: a header that does not close is skipped with its lines, as Ikemen GO does ---
const brokenResult = globalThis.OpenKakutouStage.load(new TextEncoder().encode("[BGDef\nspr = x\n[Info]\nname = a\n"));
assert(brokenResult.error === null && JSON.parse(brokenResult.stage).name === "a", "broken header: the rest of the file is read");
assert(JSON.parse(brokenResult.stage).bgDef.spriteFile === "" && brokenResult.hasBGDef === false, "broken header: its lines are not");

// --- load: error path — not bytes, must not throw ---
const errResult = globalThis.OpenKakutouStage.load(undefined);
assert(errResult.stage === null, "not bytes: stage is null");
assert(typeof errResult.error === "string" && errResult.error.length > 0, `not bytes: error is a non-empty string (got: ${errResult.error})`);

// --- load: wrong argument count, must not crash the module ---
const argCountResult = globalThis.OpenKakutouStage.load();
assert(argCountResult.stage === null, "missing argument: stage is null");
assert(typeof argCountResult.error === "string" && argCountResult.error.length > 0, "missing argument: error is a non-empty string");

// The module must still respond correctly after an error.
const afterErrorResult = globalThis.OpenKakutouStage.load(defBytes);
assert(afterErrorResult.error === null, "module still works after a prior load error");

// --- save: no-edits round trip is byte-exact ---
const saveNoEditsResult = globalThis.OpenKakutouStage.save(defBytes, JSON.stringify(stage));
assert(saveNoEditsResult.error === null, `save (no edits) reports no error (got: ${saveNoEditsResult.error})`);
assert(saveNoEditsResult.bytes instanceof Uint8Array, "save (no edits) returns a Uint8Array");
assert(
	new TextDecoder().decode(saveNoEditsResult.bytes) === new TextDecoder().decode(defBytes),
	"save (no edits) is byte-identical to the original .def",
);

// --- save: an edit is reflected in the output ---
const editedStage = JSON.parse(JSON.stringify(stage));
editedStage.bgDef.zOffset = 999;
const saveEditedResult = globalThis.OpenKakutouStage.save(defBytes, JSON.stringify(editedStage));
assert(saveEditedResult.error === null, `save (edited) reports no error (got: ${saveEditedResult.error})`);
const savedText = new TextDecoder().decode(saveEditedResult.bytes);
assert(savedText.includes("zoffset = 999"), "save (edited) output contains the edited zoffset");

// --- save: brand new stage (empty original) ---
const newStage = { bgDef: { spriteFile: "new.sff", localCoordWidth: 320, localCoordHeight: 240 }, elements: [], cameraBounds: {}, stageBoundaries: {}, model: {}, scaling: {}, playerStartZ: {} };
const saveNewResult = globalThis.OpenKakutouStage.save(new Uint8Array(0), JSON.stringify(newStage));
assert(saveNewResult.error === null, `save (new stage) reports no error (got: ${saveNewResult.error})`);
assert(new TextDecoder().decode(saveNewResult.bytes).includes("new.sff"), "save (new stage) output contains the new spriteFile");

// --- what a page needs of a .def besides the drawn stage ---
const infoDefBytes = new TextEncoder().encode('\uFEFF[Info]\nname = "a"\ndisplayname = "Shown"\nmugenversion = 1.1\n[Broken\nname = "no"\n[BGdef]\nbgclearcolor = 1, 2, 300\ndebugbg = 1\n[BG a]\ntype = normal\nstart = 0.5, 3\n[BG b]\ntype = normal\npositionlink = 1\n');
const infoResult = globalThis.OpenKakutouStage.load(infoDefBytes);
const infoStage = JSON.parse(infoResult.stage);
assert(infoResult.hasBGDef === true && isDeepStrictEqual(infoResult.versions, { mugen: [1, 1], ikemen: [0, 0, 0] }), "load tells a stage by its [BGDef] and reads the versions");
assert(infoStage.displayName === "Shown" && infoStage.mugenVersion === "1.1" && infoStage.ikemenVersion === "", "stage holds displayname and the versions as written");
assert(isDeepStrictEqual(infoStage.bgDef.clearColor, { r: 1, g: 2, b: 44 }) && infoStage.bgDef.debugBG === true, "stage holds bgclearcolor and debugbg");
assert(infoStage.elements[0].startX === 0.5 && infoStage.elements[1].positionLink === true, "a fractional start and positionlink are kept");
infoStage.bgDef.clearColor.r = 9;
const infoSaved = globalThis.OpenKakutouStage.save(infoDefBytes, JSON.stringify(infoStage)).bytes;
const infoExpected = new TextDecoder("utf-8", { ignoreBOM: true }).decode(infoDefBytes).replace("bgclearcolor = 1,", "bgclearcolor = 9,");
assert(new TextDecoder("utf-8", { ignoreBOM: true }).decode(infoSaved) === infoExpected, "an edited colour changes its line only, the byte order mark and the broken header kept");
const notAStage = globalThis.OpenKakutouStage.load(new TextEncoder().encode("[Info]\nname = a\n[Files]\ncns = a.cns\n"));
assert(notAStage.error === null && notAStage.hasBGDef === false, "a .def without [BGDef] is told from a stage");
const sources = globalThis.OpenKakutouStage.sectionSources(infoDefBytes);
assert(sources.error === null && isDeepStrictEqual(JSON.parse(sources.sections)[1], { kind: "named", name: "bgdef", index: 0, firstLine: 7, lastLine: 9, keys: [{ key: "bgclearcolor", line: 8 }, { key: "debugbg", line: 9 }] }), `sectionSources gives the lines of [BGdef] (got: ${sources.sections})`);
assert(globalThis.OpenKakutouStage.sectionSources().sections === null, "sectionSources without an argument reports an error");

// --- a model stage: ground line, defaults in effect, and an edit that adds no absent key ---
const modelDefBytes = new TextEncoder().encode("[StageInfo]\nzoffset = 7\n[BGdef]\nmodel = s.glb\n[Model]\noffset = 0,-0.15,-0.7\n");
const modelStage = JSON.parse(globalThis.OpenKakutouStage.load(modelDefBytes).stage);
assert(modelStage.bgDef.resolvedZOffset === 190, `model stage resolvedZOffset is 190 (got: ${modelStage.bgDef.resolvedZOffset})`);
assert(modelStage.bgDef.zOffset === 7, `model stage zOffset keeps the written 7 (got: ${modelStage.bgDef.zOffset})`);
assert(modelStage.bgDef.fov === 40 && modelStage.bgDef.near === 0.1 && modelStage.bgDef.far === 10000, "model stage absent fov, near, far read as Ikemen GO's 40, 0.1, 10000");
assert(modelStage.written3D.modelSection === true && modelStage.written3D.fov === false, "model stage written3D tells [Model] written and fov absent");
modelStage.name = "Renamed";
const modelSaved = new TextDecoder().decode(globalThis.OpenKakutouStage.save(modelDefBytes, JSON.stringify(modelStage)).bytes);
assert(modelSaved.includes("zoffset = 7") && !/^(near|far|fov|scale) =/m.test(modelSaved), "model stage save keeps the written zoffset and adds no absent key");

// --- save: malformed JSON returns a descriptive error instead of throwing ---
const saveBadJSONResult = globalThis.OpenKakutouStage.save(defBytes, "not json");
assert(saveBadJSONResult.bytes === null, "save (malformed JSON) returns null bytes");
assert(typeof saveBadJSONResult.error === "string" && saveBadJSONResult.error.length > 0, "save (malformed JSON) reports an error");

// The module must still respond correctly after the save calls above too.
const afterSaveResult = globalThis.OpenKakutouStage.load(defBytes);
assert(afterSaveResult.error === null, "module still works after the save calls");

// --- resolveAnimationFrames: nominal — first frame at elapsed 0 ---
const torch = stage.animations["200"];
const nominalResult = globalThis.OpenKakutouStage.resolveAnimationFrames(
	JSON.stringify([{ animation: torch, elapsedTicks: 0 }]),
);
assert(nominalResult.error === null, `resolveAnimationFrames nominal reports no error (got: ${nominalResult.error})`);
assert(Array.isArray(nominalResult.sprites) && nominalResult.sprites.length === 1, "resolveAnimationFrames nominal returns 1 sprite");
assert(
	nominalResult.sprites[0].group === 0 && nominalResult.sprites[0].image === 0,
	`resolveAnimationFrames nominal resolves to frame 0's sprite (got: ${JSON.stringify(nominalResult.sprites[0])})`,
);

// --- resolveAnimationFrames: edge case — elapsed time past the loop point ---
// Action 200's total duration is 15 ticks (10 + 5), no explicit loop start
// (defaults to 0), so 15 + 4 = 19 ticks in must land back on frame 0.
const loopResult = globalThis.OpenKakutouStage.resolveAnimationFrames(
	JSON.stringify([{ animation: torch, elapsedTicks: 19 }]),
);
assert(loopResult.error === null, `resolveAnimationFrames loop-edge reports no error (got: ${loopResult.error})`);
assert(
	loopResult.sprites[0].group === 0 && loopResult.sprites[0].image === 0,
	`resolveAnimationFrames loop-edge wraps back to frame 0's sprite (got: ${JSON.stringify(loopResult.sprites[0])})`,
);

// --- resolveAnimationFrames: no matching BGAnimation for an element's ActionNumber ---
// Mirrors an anim element whose actionNumber has no parsed [Begin Action N]
// block at all — must resolve to the blank sentinel, not crash or error.
const noMatchResult = globalThis.OpenKakutouStage.resolveAnimationFrames(
	JSON.stringify([{ animation: null, elapsedTicks: 0 }]),
);
assert(noMatchResult.error === null, `resolveAnimationFrames no-match reports no error (got: ${noMatchResult.error})`);
assert(
	noMatchResult.sprites[0].group === -1 && noMatchResult.sprites[0].image === -1,
	`resolveAnimationFrames no-match resolves to the blank sentinel (got: ${JSON.stringify(noMatchResult.sprites[0])})`,
);

// --- resolveAnimationFrames: the frame's offset and flips come with the sprite ---
const offsetResult = globalThis.OpenKakutouStage.resolveAnimationFrames(
	JSON.stringify([{ animation: { frames: [{ sprite: { group: 3, image: 1 }, time: 5, offsetX: 7, offsetY: -2, flipH: true, flipV: false, blend: "" }], loopStart: 0 }, elapsedTicks: 0 }]),
);
assert(
	offsetResult.sprites[0].offsetX === 7 && offsetResult.sprites[0].offsetY === -2 && offsetResult.sprites[0].flipH === true && offsetResult.sprites[0].flipV === false,
	`resolveAnimationFrames returns the frame's offset and flips (got: ${JSON.stringify(offsetResult.sprites[0])})`,
);

// --- resolveAnimationFrames: batching — several elements resolved in one call ---
const batchResult = globalThis.OpenKakutouStage.resolveAnimationFrames(
	JSON.stringify([
		{ animation: torch, elapsedTicks: 0 },
		{ animation: null, elapsedTicks: 0 },
		{ animation: torch, elapsedTicks: 12 },
	]),
);
assert(batchResult.error === null, `resolveAnimationFrames batch reports no error (got: ${batchResult.error})`);
assert(batchResult.sprites.length === 3, `resolveAnimationFrames batch returns 3 sprites (got: ${batchResult.sprites?.length})`);
assert(
	batchResult.sprites[0].group === 0 && batchResult.sprites[0].image === 0,
	"resolveAnimationFrames batch entry 0 (valid, elapsed 0) resolves to frame 0",
);
assert(
	batchResult.sprites[1].group === -1 && batchResult.sprites[1].image === -1,
	"resolveAnimationFrames batch entry 1 (no matching animation) resolves to the blank sentinel",
);
assert(
	batchResult.sprites[2].group === 0 && batchResult.sprites[2].image === 1,
	`resolveAnimationFrames batch entry 2 (valid, elapsed 12, into frame 1) resolves correctly (got: ${JSON.stringify(batchResult.sprites[2])})`,
);

// --- resolveAnimationFrames: malformed top-level JSON, must not crash ---
const badJSONResult = globalThis.OpenKakutouStage.resolveAnimationFrames("not json");
assert(badJSONResult.sprites === null, "resolveAnimationFrames malformed JSON: sprites is null");
assert(
	typeof badJSONResult.error === "string" && badJSONResult.error.length > 0,
	`resolveAnimationFrames malformed JSON: error is a non-empty string (got: ${badJSONResult.error})`,
);

// --- resolveAnimationFrames: wrong argument count, must not crash the module ---
const argCountAnimResult = globalThis.OpenKakutouStage.resolveAnimationFrames();
assert(argCountAnimResult.sprites === null, "resolveAnimationFrames missing argument: sprites is null");
assert(typeof argCountAnimResult.error === "string" && argCountAnimResult.error.length > 0, "resolveAnimationFrames missing argument: error is a non-empty string");

// The module must still respond correctly after the resolveAnimationFrames calls too.
const afterAnimResult = globalThis.OpenKakutouStage.load(defBytes);
assert(afterAnimResult.error === null, "module still works after the resolveAnimationFrames calls");

// --- resolveBGBlends: the written keys come back from load, the factors in effect from the call ---
const cloud = stage.elements[1];
assert(cloud.trans === "addalpha" && JSON.stringify(cloud.alpha) === "[128,0]" && cloud.mask === 1, `cloud keeps trans, alpha and mask as written (got: ${cloud.trans} ${JSON.stringify(cloud.alpha)} ${cloud.mask})`);
assert(stage.elements[0].trans === null && stage.elements[0].alpha === null && stage.elements[0].mask === null, "an element without blend keys has them null");
assert(stage.animations["200"].frames[1].blend === "A1" && stage.animations["200"].frames[0].blend === "", "the frame's blend field is kept");
const blendResult = globalThis.OpenKakutouStage.resolveBGBlends(
	JSON.stringify([
		{ element: stage.elements[0], animation: null, elapsedTicks: 0 },
		{ element: cloud, animation: null, elapsedTicks: 0 },
		{ element: stage.elements[2], animation: torch, elapsedTicks: 0 },
		{ element: stage.elements[2], animation: torch, elapsedTicks: 12 },
	]),
);
assert(blendResult.error === null, `resolveBGBlends reports no error (got: ${blendResult.error})`);
assert(blendResult.blends[0].mode === "none" && blendResult.blends[0].src === 255 && blendResult.blends[0].dst === 0 && blendResult.blends[0].masked === false, `plain sprite is opaque (got: ${JSON.stringify(blendResult.blends[0])})`);
assert(blendResult.blends[1].mode === "add" && blendResult.blends[1].src === 128 && blendResult.blends[1].dst === 0 && blendResult.blends[1].masked === true, `cloud is add 128,0 masked (got: ${JSON.stringify(blendResult.blends[1])})`);
assert(blendResult.blends[2].mode === "none" && blendResult.blends[2].src === 255, `torch frame 0 is opaque (got: ${JSON.stringify(blendResult.blends[2])})`);
assert(blendResult.blends[3].mode === "add" && blendResult.blends[3].src === 255 && blendResult.blends[3].dst === 128, `torch frame 1 is add 255,128 (got: ${JSON.stringify(blendResult.blends[3])})`);
const badBlendResult = globalThis.OpenKakutouStage.resolveBGBlends("not json");
assert(badBlendResult.blends === null && typeof badBlendResult.error === "string" && badBlendResult.error.length > 0, "resolveBGBlends malformed JSON: blends null, error set");
const noArgBlendResult = globalThis.OpenKakutouStage.resolveBGBlends();
assert(noArgBlendResult.blends === null && typeof noArgBlendResult.error === "string", "resolveBGBlends missing argument: error set");

// --- resolveBGCtrlState: controller-driven layer state over several ticks ---
const ctrlStage = {
	elements: [{ name: "a", id: 1 }, { name: "b", id: 2 }],
	bgCtrlDefs: [{ name: "g", ctrlIds: [1], loopTime: 100, controllers: [
		{ type: "visible", ctrlIds: [], time: 30, params: [{ key: "value", value: "0" }] },
	] }],
};
const ctrlResult = globalThis.OpenKakutouStage.resolveBGCtrlState(
	JSON.stringify({ stage: ctrlStage, ticks: [29, 30, 129] }),
);
assert(ctrlResult.error === null, `resolveBGCtrlState reports no error (got: ${ctrlResult.error})`);
assert(ctrlResult.states.length === 3 && ctrlResult.states[0].length === 2, "resolveBGCtrlState returns one row of 2 layers per tick");
assert(ctrlResult.states[0][0].visible === true, "resolveBGCtrlState tick 29: layer a visible");
assert(ctrlResult.states[1][0].visible === false, "resolveBGCtrlState tick 30: layer a hidden");
assert(ctrlResult.states[1][1].visible === true, "resolveBGCtrlState tick 30: layer b (other id) untouched");
assert(ctrlResult.states[1][0].offsetX === 0 && ctrlResult.states[1][0].offsetY === 0, "resolveBGCtrlState rows carry offsetX/offsetY (0 here)");
const ctrlEmpty = globalThis.OpenKakutouStage.resolveBGCtrlState(JSON.stringify({ stage: ctrlStage, ticks: [] }));
assert(ctrlEmpty.error === null && Array.isArray(ctrlEmpty.states) && ctrlEmpty.states.length === 0, "resolveBGCtrlState with ticks [] returns an empty states array");
assert(ctrlResult.states[2][0].visible === false && ctrlResult.states[2][0].animAction === -1, "resolveBGCtrlState tick 129 (loop 100): still hidden, the wrap keeps the state");
assert(ctrlResult.states[0][0].animElapsed === 29 && ctrlResult.states[2][0].animElapsed === 129, `resolveBGCtrlState rows carry animElapsed (got: ${ctrlResult.states[0][0].animElapsed}, ${ctrlResult.states[2][0].animElapsed})`);
const ctrlBackwards = globalThis.OpenKakutouStage.resolveBGCtrlState(
	JSON.stringify({ stage: ctrlStage, ticks: [129, 29] }),
);
assert(ctrlBackwards.states[0][0].visible === false && ctrlBackwards.states[1][0].visible === true, "resolveBGCtrlState ticks in decreasing order: each row is the state at its own tick");
const ctrlBad = globalThis.OpenKakutouStage.resolveBGCtrlState("not json");
assert(ctrlBad.states === null && typeof ctrlBad.error === "string", "resolveBGCtrlState malformed JSON reports error");
const ctrlArgs = globalThis.OpenKakutouStage.resolveBGCtrlState();
assert(ctrlArgs.states === null && typeof ctrlArgs.error === "string", "resolveBGCtrlState missing argument reports error");

// --- placeBGElements: where each element's sprite is drawn, all elements in one call ---
// A 320x240 stage, ground at row 200, two elements: a normal one at start 10,20
// and a 3-times-tiled one at start 10,100, each 100x50 with its axis at 50,30.
// Worked by hand from Ikemen GO's lines: X = 160 + 10 - 50 = 120, Y = 20 - 30 = -10.
const placeStage = {
	bgdef: { localCoordWidth: 320, localCoordHeight: 240, resolvedZOffset: 200, xScale: 1, yScale: 1 },
	cameraBounds: { left: 0, right: 0, high: 0, low: 0 },
	elements: [
		{ name: "near", type: "normal", startX: 10, startY: 20, deltaX: 1, deltaY: 1, scaleStartX: 1, scaleStartY: 1, xScaleTop: 1, xScaleBottom: 1 },
		{ name: "row", type: "normal", startX: 10, startY: 100, deltaX: 1, deltaY: 1, scaleStartX: 1, scaleStartY: 1, xScaleTop: 1, xScaleBottom: 1, tileX: 3 },
	],
	animations: {},
	bgCtrlDefs: [],
};
const placeSprite = { width: 100, height: 50, axisX: 50, axisY: 30 };
const placeResult = globalThis.OpenKakutouStage.placeBGElements(
	JSON.stringify({
		stage: placeStage, tick: 0, camera: { x: 0, y: 0, zoom: 1 }, view: { width: 320, height: 240 },
		sprites: [placeSprite, placeSprite],
	}),
);
assert(placeResult.error === null, `placeBGElements reports no error (got: ${placeResult.error})`);
assert(placeResult.placements.length === 2, "placeBGElements returns one placement per element");
assert(placeResult.placements[0].drawn === true && placeResult.placements[0].x === 120 && placeResult.placements[0].y === -10, `near element at 120,-10 (got: ${JSON.stringify(placeResult.placements[0])})`);
assert(placeResult.placements[0].width === 100 && placeResult.placements[0].height === 50, "near element is drawn at its own size");
assert(placeResult.placements[1].firstX === 0 && placeResult.placements[1].countX === 2 && placeResult.placements[1].stepX === 100, `row element: 3 tiles, the one past the view dropped (got: ${JSON.stringify(placeResult.placements[1])})`);
const placeMoved = globalThis.OpenKakutouStage.placeBGElements(
	JSON.stringify({
		stage: placeStage, tick: 0, camera: { x: 40, y: 0, zoom: 1 }, view: { width: 320, height: 240 },
		sprites: [placeSprite],
	}),
);
assert(placeMoved.placements[0].x === 80 && placeMoved.placements[1].drawn === false, `camera at x 40 moves a delta-1 element by 40; an element without a sprite entry is not drawn (got: ${JSON.stringify(placeMoved.placements)})`);
const placeBad = globalThis.OpenKakutouStage.placeBGElements("not json");
assert(placeBad.placements === null && typeof placeBad.error === "string", "placeBGElements malformed JSON reports error");
const placeArgs = globalThis.OpenKakutouStage.placeBGElements();
assert(placeArgs.placements === null && typeof placeArgs.error === "string", "placeBGElements missing argument reports error");

// --- openStage, placeBGElementsOf, closeStage: the stage is given once ---
const openedStage = globalThis.OpenKakutouStage.openStage(JSON.stringify(placeStage));
assert(openedStage.error === null && Number.isInteger(openedStage.handle) && openedStage.handle > 0, `openStage returns a positive integer handle (got: ${JSON.stringify(openedStage)})`);
// sprites go as an Int32Array of 8 integers each: width, height, axisX, axisY,
// offsetX, offsetY, flipH, flipV.
const spriteInts = (...sprites) => new Int32Array(sprites.flatMap((s) => [s.width, s.height, s.axisX, s.axisY, s.offsetX ?? 0, s.offsetY ?? 0, s.flipH ? 1 : 0, s.flipV ? 1 : 0]));
const placeOf = (handle, camX, sprites, tick = 0) => globalThis.OpenKakutouStage.placeBGElementsOf(
	handle,
	JSON.stringify({ tick, camera: { x: camX, y: 0, zoom: 1 }, view: { width: 320, height: 240 } }),
	spriteInts(...sprites),
);
const placements = (result) => JSON.parse(result.placementsJSON ?? "null");
const placedOf = placeOf(openedStage.handle, 0, [placeSprite, placeSprite]);
assert(placedOf.error === null && isDeepStrictEqual(placements(placedOf), placeResult.placements), `placeBGElementsOf gives, as JSON text, the placements placeBGElements gives (got: ${JSON.stringify(placedOf)} want ${JSON.stringify(placeResult)})`);
const placedOfMoved = placements(placeOf(openedStage.handle, 40, [placeSprite]));
assert(placedOfMoved[0].x === 80 && placedOfMoved[1].drawn === false, "placeBGElementsOf: a second call with another camera moves the element, an element without a sprite entry is not drawn");
const secondStage = globalThis.OpenKakutouStage.openStage(JSON.stringify({ ...placeStage, elements: [placeStage.elements[0]] }));
assert(secondStage.handle !== openedStage.handle, "openStage gives each stage its own handle");
assert(placements(placeOf(secondStage.handle, 0, [placeSprite])).length === 1 && placements(placeOf(openedStage.handle, 0, [placeSprite])).length === 2, "two opened stages are placed independently");
const closedStage = globalThis.OpenKakutouStage.closeStage(openedStage.handle);
assert(closedStage.error === null, `closeStage reports no error (got: ${closedStage.error})`);
const placedClosed = placeOf(openedStage.handle, 0, [placeSprite]);
assert(placedClosed.placementsJSON === null && /unknown handle/.test(placedClosed.error), `placeBGElementsOf on a closed handle reports it (got: ${placedClosed.error})`);
assert(/unknown handle/.test(globalThis.OpenKakutouStage.closeStage(openedStage.handle).error ?? ""), "closeStage twice reports the unknown handle");
assert(placeOf(secondStage.handle, 0, [placeSprite]).error === null, "closing one stage leaves the other usable");
assert(globalThis.OpenKakutouStage.closeStage(secondStage.handle).error === null, "closeStage frees the second stage");
const openBad = globalThis.OpenKakutouStage.openStage("not json");
assert(openBad.handle === null && typeof openBad.error === "string", "openStage malformed JSON reports error and no handle");
const openArgs = globalThis.OpenKakutouStage.openStage();
assert(openArgs.handle === null && typeof openArgs.error === "string", "openStage missing argument reports error");
const placeOfBad = globalThis.OpenKakutouStage.placeBGElementsOf(1, "not json", spriteInts());
assert(placeOfBad.placementsJSON === null && typeof placeOfBad.error === "string", "placeBGElementsOf malformed JSON reports error");
const placeOfType = globalThis.OpenKakutouStage.placeBGElementsOf("1", "{}", spriteInts());
assert(placeOfType.placementsJSON === null && /handle/.test(placeOfType.error), `placeBGElementsOf a handle that is not a number reports error (got: ${placeOfType.error})`);
const placeOfArgs = globalThis.OpenKakutouStage.placeBGElementsOf(1, "{}");
assert(placeOfArgs.placementsJSON === null && typeof placeOfArgs.error === "string", "placeBGElementsOf missing argument reports error");
const openedForSprites = globalThis.OpenKakutouStage.openStage(JSON.stringify(placeStage)).handle;
for (const [what, sprites] of [["an array", [100, 50, 50, 30, 0, 0, 0, 0]], ["a Float64Array", new Float64Array(8)], ["an Int32Array of half a sprite", new Int32Array(4)]]) {
	const placeOfSprites = globalThis.OpenKakutouStage.placeBGElementsOf(openedForSprites, "{}", sprites);
	assert(placeOfSprites.placementsJSON === null && /sprites/.test(placeOfSprites.error), `placeBGElementsOf sprites given as ${what} reports error (got: ${placeOfSprites.error})`);
}
const placedFlipped = placements(placeOf(openedForSprites, 0, [{ ...placeSprite, flipH: true }, placeSprite]));
assert(placedFlipped[0].width === -100 && placedFlipped[1].width === 100, `placeBGElementsOf reads the flip flags (got widths: ${placedFlipped[0].width}, ${placedFlipped[1].width})`);
assert(globalThis.OpenKakutouStage.closeStage(openedForSprites).error === null, "closeStage frees the stage used for the sprites checks");
const closeType = globalThis.OpenKakutouStage.closeStage(1.5);
assert(typeof closeType.error === "string", "closeStage a handle that is not an integer reports error");
const closeArgs = globalThis.OpenKakutouStage.closeStage();
assert(typeof closeArgs.error === "string", "closeStage missing argument reports error");

// --- setStageSprites and drawStage: a whole tick of an opened stage in one call ---
const drawStageDef = {
	...placeStage,
	elements: [
		{ ...placeStage.elements[0], name: "front", layerNo: 1, sprite: { group: 0, image: 1 } },
		{ ...placeStage.elements[0], name: "back", sprite: { group: 0, image: 0 } },
		{ ...placeStage.elements[0], name: "fire", type: "anim", actionNumber: 5 },
	],
	animations: { 5: { frames: [{ sprite: { group: 1, image: 0 }, time: 10 }, { sprite: { group: 1, image: 1 }, time: -1, flipH: true }], loopStart: 0 } },
};
const drawHandle = globalThis.OpenKakutouStage.openStage(JSON.stringify(drawStageDef)).handle;
const sheetTable = new Int32Array([0, 0, 100, 50, 50, 30, 0, 1, 40, 40, 0, 0, 1, 0, 10, 10, 0, 0, 1, 1, 20, 10, 0, 0]);
assert(globalThis.OpenKakutouStage.setStageSprites(drawHandle, sheetTable).error === null, "setStageSprites reports no error");
const drawRequest = (tick) => JSON.stringify({ tick, camera: { x: 0, y: 0, zoom: 1 }, view: { width: 320, height: 240 } });
const layersAt = (tick) => JSON.parse(globalThis.OpenKakutouStage.drawStage(drawHandle, drawRequest(tick)).layersJSON ?? "null");
const layers0 = layersAt(0);
assert(JSON.stringify(layers0?.map((l) => l.index)) === "[1,2,0]", `drawStage gives the layers back to front (got: ${JSON.stringify(layers0?.map((l) => l.index))})`);
assert(layers0[0].group === 0 && layers0[0].image === 0 && layers0[0].placeholder === false && layers0[0].placement.x === 120 && layers0[0].placement.y === -10, `drawStage: back is sprite 0,0 at 120,-10 (got: ${JSON.stringify(layers0[0])})`);
assert(layers0[0].blend.mode === "none" && layers0[0].blend.src === 255, "drawStage: a layer carries its blend");
assert(layers0[1].group === 1 && layers0[1].image === 0, "drawStage: the animated layer shows its first frame at tick 0");
const layers10 = layersAt(10);
assert(layers10[1].image === 1 && layers10[1].placement.width === -20, `drawStage: the animated layer is on its mirrored second frame at tick 10 (got: ${JSON.stringify(layers10[1])})`);
assert(globalThis.OpenKakutouStage.setStageSprites(drawHandle, sheetTable.slice(0, 6)).error === null && layersAt(0).every((l) => l.index === 1 || l.placeholder === true), "setStageSprites replaces the table: a sprite it lacks is a placeholder");
const drawBadHandle = globalThis.OpenKakutouStage.drawStage(9999, drawRequest(0));
assert(drawBadHandle.layersJSON === null && /unknown handle/.test(drawBadHandle.error), "drawStage on an unknown handle reports it");
assert(globalThis.OpenKakutouStage.drawStage(drawHandle, "not json").layersJSON === null, "drawStage malformed JSON reports error");
assert(typeof globalThis.OpenKakutouStage.drawStage().error === "string", "drawStage missing argument reports error");
assert(/unknown handle/.test(globalThis.OpenKakutouStage.setStageSprites(9999, sheetTable).error ?? ""), "setStageSprites on an unknown handle reports it");
assert(typeof globalThis.OpenKakutouStage.setStageSprites(drawHandle, new Int32Array(5)).error === "string", "setStageSprites a table of half a sprite reports error");
assert(typeof globalThis.OpenKakutouStage.setStageSprites(drawHandle, [0, 0, 1, 1, 0, 0]).error === "string", "setStageSprites a table that is not an Int32Array reports error");
assert(globalThis.OpenKakutouStage.closeStage(drawHandle).error === null, "closeStage frees the drawStage stage");

// --- resolveSprites: batched sprite pixel resolution (item 010) ---
// v1-basic.sff carries exactly one real sprite, at (group 0, image 0) —
// copied from character's own cmd/wasm/testdata, the same tiny real-file
// fixture that repo's own resolveSprites smoke test already exercises.
const sffBytes = toUint8Array("cmd/wasm/testdata/v1-basic.sff");

// --- nominal batch: one real sprite, one nonexistent (group, image) ---
const spritesResult = globalThis.OpenKakutouStage.resolveSprites(sffBytes, [[0, 0], [999, 999]], null);
assert(Array.isArray(spritesResult) && spritesResult.length === 2, "resolveSprites returns one result per request");

const [foundSprite, notFoundSprite] = spritesResult;
assert(foundSprite.error === null, `resolveSprites: real sprite reports no error (got: ${foundSprite.error})`);
assert(foundSprite.pixels instanceof Uint8Array, "resolveSprites: real sprite returns a pixel buffer");
assert(foundSprite.pixels.length === foundSprite.width * foundSprite.height * 4, "resolveSprites: pixel buffer length is width*height*4 (RGBA)");
assert(foundSprite.width > 0 && foundSprite.height > 0, `resolveSprites: real sprite has positive dimensions (got: ${foundSprite.width}x${foundSprite.height})`);

assert(notFoundSprite.pixels === null, "resolveSprites: nonexistent sprite returns null pixels");
assert(notFoundSprite.width === 0 && notFoundSprite.height === 0, "resolveSprites: nonexistent sprite reports 0x0 dimensions");
assert(
	typeof notFoundSprite.error === "string" && notFoundSprite.error.startsWith("sprite not found: "),
	`resolveSprites: nonexistent sprite error is distinguishable (got: ${notFoundSprite.error})`,
);

// --- loadSpriteSheet: sprite metadata of a sheet, same JSON as sff's OpenKakutouSff.load ---
const sheetResult = globalThis.OpenKakutouStage.loadSpriteSheet(sffBytes);
assert(sheetResult.error === null, `loadSpriteSheet: nominal call reports no error (got: ${sheetResult.error})`);
assert(typeof sheetResult.spriteGroups === "string", "loadSpriteSheet: returns a spriteGroups JSON string");
const sheetGroups = JSON.parse(sheetResult.spriteGroups ?? "null");
assert(
	JSON.stringify(sheetGroups?.map((g) => g.index)) === "[0]" && sheetGroups?.[0]?.sprites?.length === 1,
	`loadSpriteSheet: v1-basic.sff has exactly group 0 with one sprite (got: ${sheetResult.spriteGroups})`,
);
const sheetSprite = sheetGroups?.[0]?.sprites?.[0];
assert(
	sheetSprite?.group === 0 && sheetSprite?.image === 0 && sheetSprite?.width === foundSprite.width && sheetSprite?.height === foundSprite.height,
	`loadSpriteSheet: sprite (0,0) size matches resolveSprites (got: ${JSON.stringify(sheetSprite)})`,
);
assert(
	["axisX", "axisY", "palette"].every((k) => Number.isInteger(sheetSprite?.[k])),
	"loadSpriteSheet: sprite carries integer axisX, axisY and palette",
);

const badSheetResult = globalThis.OpenKakutouStage.loadSpriteSheet(new TextEncoder().encode("garbage"));
assert(
	badSheetResult.spriteGroups === null && typeof badSheetResult.error === "string" && badSheetResult.error.length > 0,
	"loadSpriteSheet: malformed sffBytes reports an error and null spriteGroups",
);
const noArgSheetResult = globalThis.OpenKakutouStage.loadSpriteSheet();
assert(noArgSheetResult.spriteGroups === null && typeof noArgSheetResult.error === "string", "loadSpriteSheet: missing argument reports an error");
const afterSheetErrorResult = globalThis.OpenKakutouStage.load(defBytes);
assert(afterSheetErrorResult.error === null, "module still works after a prior loadSpriteSheet error");

// --- external palette override recolors the sprite ---
const spriteActBytes = toUint8Array("cmd/wasm/testdata/cyclops-v1-palette1.act");
const overriddenSpriteResult = globalThis.OpenKakutouStage.resolveSprites(sffBytes, [[0, 0]], spriteActBytes);
assert(overriddenSpriteResult[0].error === null, `resolveSprites: override reports no error (got: ${overriddenSpriteResult[0].error})`);
const spriteColorsDiffer = overriddenSpriteResult[0].pixels.some((b, i) => b !== foundSprite.pixels[i]);
assert(spriteColorsDiffer, "resolveSprites: external palette override changes the resolved colors");

// --- undefined and null overrideBytes are equivalent to "no override" ---
const undefinedOverrideSpriteResult = globalThis.OpenKakutouStage.resolveSprites(sffBytes, [[0, 0]], undefined);
assert(
	undefinedOverrideSpriteResult[0].pixels.every((b, i) => b === foundSprite.pixels[i]),
	"resolveSprites: undefined overrideBytes matches the sprite's own palette",
);

// --- an explicitly empty overrideBytes is an error, not a silent fallback ---
const emptyOverrideSpriteResult = globalThis.OpenKakutouStage.resolveSprites(sffBytes, [[0, 0]], new Uint8Array(0));
assert(emptyOverrideSpriteResult[0].pixels === null, "resolveSprites: empty overrideBytes returns null pixels");
assert(
	typeof emptyOverrideSpriteResult[0].error === "string" && emptyOverrideSpriteResult[0].error.length > 0,
	"resolveSprites: empty overrideBytes reports an error",
);

// --- malformed sffBytes: no throw, every request in the batch reports an error ---
const malformedSpriteBatchResult = globalThis.OpenKakutouStage.resolveSprites(new TextEncoder().encode("garbage"), [[0, 0]], null);
assert(malformedSpriteBatchResult[0].pixels === null, "resolveSprites: malformed sffBytes returns null pixels");
assert(
	typeof malformedSpriteBatchResult[0].error === "string" && malformedSpriteBatchResult[0].error.length > 0,
	"resolveSprites: malformed sffBytes reports an error",
);

// --- an internal panic is reported in the call's own shape, naming the call ---
// requests is not an array: reading its length makes syscall/js panic.
const panicSpriteResult = globalThis.OpenKakutouStage.resolveSprites(sffBytes, undefined, null);
assert(
	Array.isArray(panicSpriteResult) && panicSpriteResult.length === 1 && panicSpriteResult[0].pixels === null,
	`resolveSprites: an internal panic returns one result with null pixels (got: ${JSON.stringify(panicSpriteResult)})`,
);
assert(
	typeof panicSpriteResult?.[0]?.error === "string" && panicSpriteResult[0].error.startsWith("OpenKakutouStage.resolveSprites: internal panic: "),
	`resolveSprites: the error names the call and says it was an internal panic (got: ${panicSpriteResult?.[0]?.error})`,
);

// The module must still respond correctly after resolveSprites errors too.
const afterResolveSpritesErrorResult = globalThis.OpenKakutouStage.load(defBytes);
assert(afterResolveSpritesErrorResult.error === null, "module still works after a prior resolveSprites error");

// --- openSheet, sheetSpritePNG, resolveSheetSprite, closeSheet: a sheet given once ---
const sheetApi = globalThis.OpenKakutouStage;
const openedSheet = sheetApi.openSheet(sffBytes);
assert(openedSheet.error === null && openedSheet.handle > 0, `openSheet: a sheet opens (got: ${openedSheet.error})`);
const listedSprites = JSON.parse(openedSheet.spritesJSON ?? "null");
assert(
	listedSprites?.length === 1 && listedSprites[0].group === 0 && listedSprites[0].image === 0 && listedSprites[0].format === 1,
	`openSheet: lists the sprite with its format, 1 for a version 1 sheet (got: ${openedSheet.spritesJSON})`,
);
const noPNG = sheetApi.sheetSpritePNG(openedSheet.handle, 0, 0);
assert(noPNG.png === null && noPNG.error === null, "sheetSpritePNG: a sprite not stored as a PNG gives none and no error");
const resolvedOfSheet = sheetApi.resolveSheetSprite(openedSheet.handle, 0, 0);
assert(
	resolvedOfSheet.error === null && isDeepStrictEqual(resolvedOfSheet.pixels, foundSprite.pixels) && resolvedOfSheet.width === foundSprite.width,
	"resolveSheetSprite: gives the pixels resolveSprites gives",
);
assert(typeof sheetApi.resolveSheetSprite(openedSheet.handle, 9, 9).error === "string", "resolveSheetSprite: a sprite the sheet lacks reports an error");

const pngSheetBytes = toUint8Array("cmd/wasm/testdata/v2-png.sff");
const pngSheet = sheetApi.openSheet(pngSheetBytes);
assert(pngSheet.error === null, `openSheet: a version 2 sheet opens (got: ${pngSheet.error})`);
for (const { group, image, format } of JSON.parse(pngSheet.spritesJSON ?? "[]")) {
	const { png, error } = sheetApi.sheetSpritePNG(pngSheet.handle, group, image);
	assert(
		error === null && png instanceof Uint8Array && png[0] === 0x89 && png[1] === 0x50,
		`sheetSpritePNG: sprite (${group}, ${image}) of format ${format} comes as a PNG (got: ${error})`,
	);
}
assert(typeof sheetApi.sheetSpritePNG(pngSheet.handle, 99, 0).error === "string", "sheetSpritePNG: a sprite the sheet lacks reports an error");
assert(sheetApi.closeSheet(openedSheet.handle).error === null, "closeSheet: frees the sheet");
assert(typeof sheetApi.closeSheet(openedSheet.handle).error === "string", "closeSheet: a second close is an error");
assert(typeof sheetApi.resolveSheetSprite(openedSheet.handle, 0, 0).error === "string", "resolveSheetSprite: a closed sheet is an error");
assert(typeof sheetApi.sheetSpritePNG(openedSheet.handle, 0, 0).error === "string", "sheetSpritePNG: a closed sheet is an error");
const garbageSheet = sheetApi.openSheet(new TextEncoder().encode("garbage"));
assert(garbageSheet.handle === null && garbageSheet.spritesJSON === null && typeof garbageSheet.error === "string", "openSheet: a malformed sheet reports an error");
for (const call of ["openSheet", "sheetSpritePNG", "resolveSheetSprite", "closeSheet"]) {
	assert(typeof sheetApi[call]().error === "string", `${call}: missing arguments report an error`);
}
assert(sheetApi.closeSheet(pngSheet.handle).error === null, "closeSheet: frees the version 2 sheet");

if (process.exitCode) {
	console.error("\nsmoke test FAILED");
} else {
	console.log("\nsmoke test passed");
}
process.exit(process.exitCode ?? 0);
