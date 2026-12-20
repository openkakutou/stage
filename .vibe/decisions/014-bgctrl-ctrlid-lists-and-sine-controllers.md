---
date: 2026-12-10
status: accepted, partly superseded by 015 and 016
---
# BG controller ctrlID is a list; targeting and sinx/siny follow Ikemen GO

**Context:** Backlog item 019. `ctrlID` was held as one integer, so a real stage such as `Shield_Helicarrier.def` (`ctrlid = 7,8`) failed to load; decision `012` assumed "effective ID 0 = all elements", ignored `-1` and ignored `sinx`/`siny`. Reference: Ikemen GO at commit `54d4148a` (`src/`), the org-wide compatibility target.

**Decision:**
1. **Model.** `BGCtrlDef.CtrlIDs` and `BGCtrl.CtrlIDs` (`[]int`, json `ctrlIds`) replace `CtrlID`; nil when the key is absent or its value is empty. Breaking public API (minor bump while 0.x, at release).
2. **Parsing** is Ikemen GO's `readI32CsvForStage` (`common.go:1211-1223`) with its `Atoi` (`common.go:191-`): split on `,`, trim leading whitespace, skip empty pieces, read each leniently (sign then leading digits, anything else stops: `3x` is 3, `abc` is 0), and stop after a piece that contains whitespace (`1, 2 3` gives `[1 2]`, `3 , 4` gives `[3]`). `ctrlID` never fails parsing (decision `008`). There is no cap on the number of ids.
3. **Round trip.** An untouched file is byte-exact (decision `011`); a changed list is written comma-separated with `, `; an emptied list leaves an empty `ctrlID =` line in a patched file and no line in a fresh `Serialize`.
4. **Targeting** (`stage.go:1687-1720`, `getBg` at `1776-1785`), in one function, `ctrlTargets`: the ids are the controller's own list when non-empty, else its group's. An empty list or exactly `[-1]` targets every element; otherwise the elements whose `ID` is in the list. Negative ids match nothing (`getBg`), an element without `id` has ID 0, so an explicit `0` targets those elements. **This supersedes decision `012`'s assumption "effective ID 0 targets every element" and the `ctrlID` list row of its divergence table**; the rest of `012` stands.
5. **sinx/siny** (`stage.go:956-959`, `1031-1033`, `1971-1991`, `40-70`, `2034-2083`). `value = amplitude, period, timeoffset`: amplitude is the float first value, period the integer second value, forced to 0 when the integer part of the first value is 0. Start time `st = frac(timeoffset/period) * period` as an int, plus `|period|` when negative. A firing controller restarts the element's sine for its axis at `st`; at a later tick with `e` ticks since the controller's last active tick, `sintime = (st + e) mod period` and the offset is `amplitude * sin(2*pi*sintime/period)`; a period <= 0 gives 0. The offset is added to `OffsetX` (sinx) / `OffsetY` (siny), as Ikemen GO's `offset = pos + sinoffset`. A controller is active as in `bgCtrlAction` (`1829-1856`): a single `time` fires once, at that tick (Ikemen GO sets the end to the start); a `time` list `start,end` fires on every tick of `start <= t < end` (the end stays exclusive, decision `012`). `value` is read as Ikemen GO does: the integer fields with `readI32ForStage` (`common.go:1150-1166`, which stops after a piece containing whitespace, so `5 ,60` has period 0), the amplitude with `ReadF32`/`Atof` (`common.go:1118-1132`, `228-`). The most recently fired sinx (resp. siny) in effect wins, across groups too (`1983-1987`), file order breaking same-tick ties; state comes from the current loop period only.

**Engine divergences:**

| Behavior | MUGEN | Ikemen GO | Chosen |
|---|---|---|---|
| Number of ids in `ctrlID` | up to 10 (2002 docs, community copy) | no cap (`readI32CsvForStage`) | no cap (Ikemen GO) |
| Group `looptime` for `sinx`/`siny` | ignored in MUGEN 1.1 (Ikemen GO wiki, Background features) | applied like every controller (no exception in `bgCtrlAction`) | applied (Ikemen GO) |

**Shortcuts:** Ikemen GO freezes `sintime` while the element is disabled (`bga.action(b.enabled)`, `2083`): not modelled. `positionlink` is not modelled. A `time` list's end is exclusive where Ikemen GO's test is inclusive (`1844`), kept from `012`. Integers are not clamped to the int32 range as Ikemen GO's `Atoi` does.

**Reason:** The org-wide MUST: stage behaviour matches Ikemen GO; the real stage `testdata/mugen-real-bgctrl-ctrlid-list-sin-stage.def` pins list parsing, list targeting and a `siny` offset against values derived by hand.

**Rejected alternatives:** Keeping a single id and a separate raw list (two sources of truth); a 10-id cap (Ikemen GO has none); treating `0` as "all" for compatibility with `012` (Ikemen GO targets the id-0 elements).

**Sources:** Ikemen GO `54d4148a` `src/stage.go`, `src/common.go`; Ikemen GO wiki, Background features (https://github.com/ikemen-engine/Ikemen-GO/wiki/Background-features); 2002 MUGEN stage docs, community copy (https://www.geocities.ws/samus1978/help/8.html).
