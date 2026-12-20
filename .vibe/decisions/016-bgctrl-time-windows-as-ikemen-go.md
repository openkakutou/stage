---
date: 2026-12-21
status: accepted
---
# BGCtrl time windows follow Ikemen GO

**Context:** Backlog item 033. Decisions `012` and `014` kept an exclusive end for a `time` list and gave a missing end the meaning "no end". So `time = 5,` or `time = 5,,10` kept a `velset`/`posset` in effect forever, `time = 0,-1` never ended, and the sine path read a missing end differently from the other types. Ikemen GO at commit `54d4148a` is the reference.

**Decision:** in `ResolveBGCtrlState` (`bgctrl_resolve.go`), a controller's window is read and tested as Ikemen GO does:
1. Start and end both begin at the leading number of `time` (`ReadI32`, `src/stage.go:969-970`); the loop begins at the group's `looptime` (`1701`, `1704`). The list `start, end, loop` then overrides each non-empty field (`971`; an empty field changes nothing, `src/common.go:1159-1161`). When the loop is positive, an end past it is clamped to it (`1836-1837`).
2. A controller never fires when its start is negative, when its start is at or after a positive loop (`1832`), or when its end is before its start.
3. It fires on the raw tick: without a loop on `start <= tick <= end`; with a loop on `tick >= start` and `(tick - start) mod loop <= end - start` (`1840-1848`). The end is inclusive.
4. Every type uses the same firing ticks (`bgCtrlAction` runs `runBgCtrl` on every active tick, `1829-1850`). An effect stays after the window ends, because Ikemen GO writes the state and never undoes it.
5. The state is still rebuilt from the defaults at each group period start (decision `012`): a controller counts only when it fired within the current group period.

```
tick:      0  1  2  3  4  5  6  7  8  9      time = 2,5  (no loop)
fires:           x  x  x  x
effect:          [========================>  stays after the window
```

**Alternatives considered:** keeping the exclusive end and only fixing the missing end — rejected, Ikemen GO's test is inclusive (`1844`, `1847`) and the backlog item asks for every case cited.

**Shortcuts (backlog item 035):** `posadd` and `veladd` add once instead of on every active tick; the state is rebuilt at the group loop wrap where Ikemen GO keeps it (the real stage EXShadowPokemonGym differs from tick 201); an explicit `looptime = 0`, on the group or as a controller's third `time` field, disables the controller in Ikemen GO but reads here as "no loop".

**Check:** the 12 real stages of the local corpora that have a `[BGCtrl]` give the same states on ticks 0 to 4000 before and after the change (offsets rounded to 1e-6 pixel).

**Supersedes:** rule 4 of `012` (exclusive end, omitted end = no end), rule 1 and rule 3 of `012` (window timing is now read on the raw tick; the group loop only sets the rebuild period), the window part of rule 6 of `012`, the `012` table row "End bound of a time list ... exclusive", and the time-window part of rule 5 and of the shortcuts of `014`.
