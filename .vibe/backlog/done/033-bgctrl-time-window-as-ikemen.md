---
status: done
depends_on: []
---
# Background controller time windows follow Ikemen GO

## Description
Ikemen GO reads a `[BGCtrl]` `time` by setting the end to the start before it reads the `start, end, loop` list (src/stage.go:969-971 @ 54d4148a), and tests the end inclusively (src/stage.go:1832-1847). This library gives a missing end the value -1, which `activeAt` reads as "never ends" and `lastFire` as "fires only at the start". So `time = 5,` or `time = 5,,10` keeps a `velset`/`posset` active forever here, while Ikemen GO runs it for one tick, and the `sinx` path disagrees with the `velset` path. `time = 0,-1` never activates in Ikemen GO, and never ends here. Decisions 012 and 014 kept the exclusive end as a shortcut.

Found by the review of item 032 (2026-12-19). This behaviour existed before item 032.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [ ] A `time` with no end, an empty end or a negative end is resolved as Ikemen GO resolves it (cited)
- [ ] Every controller type reads the same window the same way
- [ ] The real stages of the local corpora render the same as before, or each difference is explained against Ikemen GO
