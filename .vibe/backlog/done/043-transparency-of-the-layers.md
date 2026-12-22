---
status: done
depends_on: []
---
# The transparency of the layers

## Description
A layer's `trans` (add, add1, addalpha, sub...) and `alpha` are not read: `BGElement` has no such field, so the game draws every layer opaque. 21 of the 58 stage files of the `ikemen-quick-versus` collection have a blended layer, and in 13 of them one stands in front of the fighters and hides the whole match (counted and seen on 2026-12-22 next to Ikemen GO: Otherworldly Forest shows a plain purple screen; game#134).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] `trans` and `alpha` are read as Ikemen GO reads them for each element type, an animated layer's own frames included, and give the source and destination factors in effect
- [x] They reach the WASM output and are saved; an unedited file stays identical

## Result
`ResolveBGBlend` (and the WASM's `resolveBGBlends`) gives the mode and the two factors in effect at a tick, a frame's own transparency included. An unknown word, which makes Ikemen GO refuse the stage, is read as absent. An action's `Interpolate Blend` is not read.
