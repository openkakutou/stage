---
status: in_progress
depends_on: []
---
# A tick of an opened stage in one call

## Description
A preview that opened a stage (`openStage`, item 046) still needs three other calls at each tick, which receive the stage or its animations as JSON: `resolveAnimationFrames` (36 ms) and `resolveBGBlends` (30 ms) on EXShadowPokemonGym, and `resolveBGCtrlState` from tick 0 for a stage with `anim` or `enabled` controllers (medians in headless Chromium, load average 15 to 17, stage-viewer-web#025, 2026-12-22). A tick lasts 16.7 ms.

## Acceptance Criteria
- [ ] One call by handle gives, for a tick and a camera, all a preview draws: the layers in order with their sprite, placement, blend and whether they show
- [ ] It takes under 3 ms on EXShadowPokemonGym and Otherworldly Forest, before and after given, with the conditions of the measure
- [ ] The existing calls keep working
