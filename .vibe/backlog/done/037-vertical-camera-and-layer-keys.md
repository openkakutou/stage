---
status: done
depends_on: []
---
# Vertical camera and layer keys not read yet

## Description
Ikemen GO reads these keys for the camera's height and the layers' vertical drawing; the library does not (listed by game item 106): camera `yscrollspeed`, `lowestcap`, `overdrawhigh`, `cuthigh`, `zboundtop`, `zboundbot`, `autozoom`; layer `yscaledelta`, `window`, `windowdelta`.
Seen on 2026-12-22 on the stage JB Jungle of the `ikemen-quick-versus` collection: with the camera at the top of a jump, a thin strip shows along the top of the screen where a layer ends. That `overdrawhigh` or `cuthigh` covers it in Ikemen GO is not verified.
It does not read `tensionlow` and `tensionhigh` either: writing `tensionlow` switches Ikemen GO to another way of following height, which ignores `verticalfollow` and `floortension` (src/stage.go:1442-1445, src/camera.go:508-543).
Counted on 2026-12-22 in the 58 stage files of the `ikemen-quick-versus` collection: `overdrawhigh` and `overdrawlow` 39, `cuthigh` and `cutlow` 36, `tensionlow` and `tensionhigh` 14, `yscaledelta` 1, `window` 1, the others 0.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each key is read with Ikemen GO's default, or its absence is recorded with the reason
- [x] The parsed values reach the WASM output, and an unedited file stays identical on saving

## Result
Every key is read, and `yscalestart` with them. From the source, neither `overdrawhigh` nor `cuthigh` covers the strip seen on JB Jungle: the first only widens the drawing during a screen shake (src/stage.go:2198-2210), the second chooses how a stage taller than the screen is cropped (src/camera.go:145-160). Whether Ikemen GO shows the strip too is not verified.
