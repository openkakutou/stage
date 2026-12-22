---
status: done
depends_on: []
---
# Every WASM call returns its error, even on an internal one

## Description
Each export of cmd/wasm/main.go ends with a bare `recover()`: on an internal error the call gives back nothing instead of its `{ ..., error }`, and an app that reads `raw.error` fails without the cause. The `character` library had the same defect and fixed it in v0.30.0 (character#091), with an error that names the call and the cause.

## Acceptance Criteria
- [x] Every export returns its documented shape with such an error, covered by a test as in `character` (cmd/wasm/internal/guard)

## Result
Every export answers `{..., error}` with the call's name and the cause after an internal error, as in `character`.
