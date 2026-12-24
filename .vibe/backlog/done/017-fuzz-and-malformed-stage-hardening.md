---
status: done
---
# Fuzz the stage .def parser

## Description
Add Go fuzz targets for Parse and ParseDocument, bounded memory on pathological input.

## Acceptance Criteria
- [x] Fuzz targets for Parse and ParseDocument in CI
- [x] Findings fixed with regression seeds
- [x] Huge tile/repeat values rejected or capped

## Result
Targets: `FuzzParse`, `FuzzParseBackground`, `FuzzParseDocument` (an unmodified document and a stage saved with no edit are the original byte for byte), `FuzzSerializeDef` (an edited stage saved over its text reads back) in `fuzz_test.go`, and `FuzzDraw` (the module's JSON entry: stage, tick, camera) in `cmd/wasm/internal/placer/fuzz_test.go`; CI runs each for 10 seconds. Findings: a placement made of infinity (a delta of 1e307) made the whole frame an error in the module (`FuzzDraw`, seed in `testdata/fuzz/FuzzDraw/`); a tile could ask a caller for 1e11 copies (capped at 4096 along an axis, `TestTileRange_CapsTheCopiesOfOneAxis`). The four parser targets ran 90 seconds each on a busy machine without a crash.
