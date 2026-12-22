---
status: in_progress
depends_on: []
---
# Vertical camera follow keys

## Description
The library does not read `[Camera]` `verticalfollow` and `floortension`, the two keys Ikemen GO's camera needs to follow a jumping fighter up (src/stage.go:1382-1383, src/camera.go:483 @ 54d4148a). `game` item 106 waits for them: it is the last difference on its Kung Fu Man reference match (86 frames of 1015).
- `verticalfollow` is a float, 0.2 when the key is absent, with or without a `[Camera]` section (camera.go:81); `floortension` an integer, 0 when absent.
- A malformed value is read as every other number of a stage (decision 015).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Both keys are read as Ikemen GO reads them, defaults included, and exposed to Go and WASM users
- [ ] A stage saved keeps both, an unedited one byte for byte; a stage that has neither key does not gain one that changes its behaviour
