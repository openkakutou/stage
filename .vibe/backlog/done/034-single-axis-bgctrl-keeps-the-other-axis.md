---
status: done
depends_on: []
---
# A background controller that sets one axis leaves the other alone

## Description
In Ikemen GO, a `posset`, `posadd`, `velset` or `veladd` controller that gives only `x` or only `y` changes only that axis: the missing one stays NaN and is skipped (src/stage.go:1903-1910, 1993-2000 @ 54d4148a). This library writes both axes, using 0 for the missing one. So a `posset` with only `y = 20` puts the element's X offset back to 0, a `velset` with only `y` stops its X velocity, and a y-only `posset` restarts the X velocity count. No test covers a controller that sets one axis.

Found by the review of item 032 (2026-12-19). This behaviour existed before item 032.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [x] A controller that gives one axis changes only that axis, for posset, posadd, velset and veladd, as Ikemen GO does (cited)
- [x] A test covers each of these types with only `x` and with only `y`

## Result
A blank axis is left as it was, for the four position and velocity controllers.
