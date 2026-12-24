---
status: done
depends_on: []
---
# Video background elements

## Description
Ikemen GO plays a video in a background element of type `video` (`v…`): it reads `path` (looked up in `video/`), `volume` (default 100), `scalemode`, `scalefilter` and `loop`, and draws the video frames instead of a sprite (src/stage.go:225-307, 775-787 @ 54d4148a). Since item 027 this library recognises the type but keeps none of these keys, so a save of an edited stage drops them and consumers draw nothing. No stage of the local corpora uses one (scan of 2026-12-14).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [x] A video element's keys are read and written back as Ikemen GO reads them (cited)
- [x] An unmodified file still round-trips byte-exact

## Result
`BGElement.Video` (`BGVideo`: path, volume, scalemode, scalefilter, loop) is read for `type = video` and written back (stage.go:236-307 @ 54d4148a); `PlaceBGElements` places a video as a sprite of the video's size (stage.go:774-801). Counted in `~/workspace/ikemen-quick-versus/stages` (58 stages): 431 background elements, 212 normal, 147 anim, 72 parallax, no video. Not done: the module's `drawStage` does not draw a video (it has no size for it) and the stage editor shows none; a browser consumer plays the file with `<video>`, sizes it and gives `PlaceBGElements` its size. Ikemen GO's scale mode and filter (how the video's pixels are fitted) are kept, not applied.
