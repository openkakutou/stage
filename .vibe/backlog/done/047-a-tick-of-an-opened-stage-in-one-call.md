---
status: done
depends_on: []
---
# A tick of an opened stage in one call

## Description
A preview that opened a stage (`openStage`, item 046) still needs three other calls at each tick, which receive the stage or its animations as JSON: `resolveAnimationFrames` (36 ms) and `resolveBGBlends` (30 ms) on EXShadowPokemonGym, and `resolveBGCtrlState` from tick 0 for a stage with `anim` or `enabled` controllers (medians in headless Chromium, load average 15 to 17, stage-viewer-web#025, 2026-12-22). A tick lasts 16.7 ms.

## Acceptance Criteria
- [x] One call by handle gives, for a tick and a camera, all a preview draws: the layers in order with their sprite, placement, blend and whether they show
- [x] It takes under 3 ms on EXShadowPokemonGym and Otherworldly Forest, before and after given, with the conditions of the measure
- [x] The existing calls keep working

## Result
`setStageSprites` and `drawStage` (docs/wasm.md): 2.0 ms on Otherworldly Forest (24.8 for the four calls before), 1.1 ms on EXShadowPokemonGym (136 before), CPU time in Node at a load average of 9 to 20. An `anim` controller's action is followed when the stage declares it. An anim layer whose action is missing draws nothing, as in the game.
