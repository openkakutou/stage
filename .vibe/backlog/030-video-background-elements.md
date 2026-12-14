---
status: todo
depends_on: []
---
# Video background elements

## Description
Ikemen GO plays a video in a background element of type `video` (`v…`): it reads `path` (looked up in `video/`), `volume` (default 100), `scalemode`, `scalefilter` and `loop`, and draws the video frames instead of a sprite (src/stage.go:225-307, 775-787 @ 54d4148a). Since item 027 this library recognises the type but keeps none of these keys, so a save of an edited stage drops them and consumers draw nothing. No stage of the local corpora uses one (scan of 2026-12-14).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [ ] A video element's keys are read and written back as Ikemen GO reads them (cited)
- [ ] An unmodified file still round-trips byte-exact
