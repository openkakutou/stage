---
date: 2026-12-22
status: accepted
---
# A single `tile` or `tilespacing` value sets x only

**Context:** Backlog item 040, the proof of the layer placement against Ikemen GO. Otherworldly Forest writes `tile = 1` on its tree layers. The library applied a single value to both axes (decisions `008` and `015`), so the trees repeated up the sky like a mosaic in the game, where Ikemen GO draws one row.

**Decision:** `tile` is read with `readI32ForStage` and `tilespacing` with `ReadI32` (`src/stage.go:437`, `443-444` @ `54d4148a`; `src/common.go:1102-1116`, `1150-1167`): a single value fills the first field and leaves the second at its default 0. The line that would copy x to y is commented out in Ikemen GO (`src/stage.go:444`). `Parse` no longer copies it.

**Supersedes** the first tolerance of decision `008` and its restatement in point 4 of decision `015`, for the meaning of a single value only: it still parses, as x. A stage written with a single value reads as `x,0`, and a save writes `x,0`.

**Reason:** Compatibility with Ikemen GO is a MUST across the organization; the reading was checked against the placement of the real Ikemen GO (backlog 040).
