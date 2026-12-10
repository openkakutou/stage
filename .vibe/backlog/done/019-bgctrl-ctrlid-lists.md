---
status: done
---
# Support ctrlID lists and sinx/siny in BG controllers

## Description
MUGEN's `ctrlID` on a `[BGCtrlDef]` and on a `[BGCtrl]` is a list of up to 10 ids; the model and parser hold a single integer (a list fails to parse). Model the list, keep byte-exact round trips, and make `ResolveBGCtrlState` target elements whose `id` is in the list. Also resolve `sinx`/`siny` controllers (MUGEN 1.1 ignores the group looptime for them; Ikemen GO documents the same quirk).

## Acceptance Criteria
- [x] ctrlID lists parse, serialize and round-trip byte-exact
- [x] ResolveBGCtrlState targets by list membership
- [x] sinx/siny resolved, divergence recorded in an ADR
- [x] Real-stage fixture test

## Notes
Found while grounding stage#016 against the MUGEN/Ikemen GO docs. Must stay compatible with both MUGEN and Ikemen GO.
- [x] An effective `ctrlid` of -1 targets every element, as Ikemen GO (stage.go:1688-1699, 1705-1717); decision 012 covers only 0 (audit 2026-11-21, `bgctrl_resolve.go:88`)

## Done
2026-12-10: ctrlID lists parse as Ikemen GO reads them and round-trip byte-exact; targeting by list membership with absent/empty/-1 = all and explicit 0 = elements without id; sinx/siny resolved into the element offset; divergences in decision 014; real-stage fixture test. Repeated keys in a section are tracked by item 026.
