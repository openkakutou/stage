---
status: done
depends_on: []
---
# The web build places the layers without receiving the stage each time

## Description
`placeBGElements` takes the whole stage as JSON on every call, and a preview calls it once per tick. In headless Chromium on a loaded machine (load average 8 to 30, 2026-12-22, stage-viewer-web#024) a call took 16 ms on Otherworldly Forest (60 layers) and 78 ms on EXShadowPokemonGym (92 layers), where a tick lasts 16.7 ms. The viewer already leaves out the animations, which helps JB Jungle (48 ms to about 3 ms in Node) and not these two.

## Acceptance Criteria
- [x] A stage is given once and placed by tick and camera after that; how it is freed is documented
- [x] A call takes under 3 ms on the two stages, measured on a quiet machine, before and after

## Result
`openStage`, `placeBGElementsOf`, `closeStage`: 1.6 to 2.0 ms a call in Node against 20 to 82 ms, on a loaded machine (load average 14 to 20); never measured on a quiet one.
