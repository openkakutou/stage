---
status: done
depends_on: []
---
# Every section's lines split as Ikemen GO splits them

## Description
Ikemen GO reads every stage section through the same `IniSection.Parse` (src/common.go:1071-1091 @ 54d4148a; ReadIniSection calls at src/stage.go:1194, 1681): a key name ends at the first `=`, space or tab, a line with no `=` is an occurrence with an empty value, and the first occurrence of a key wins. Item 028 applied this to `[BG …]` element sections. The other sections (`[Info]`, `[Camera]`, `[PlayerInfo]`, `[Bound]`, `[StageInfo]`, `[Music]`, `[BGDef]`, `[Model]`, `[Scaling]`, and the BGCtrl patch path) still split on the first `=` only and drop lines with no `=`, so `tension 10` followed by `tension = 5` reads 5 here and leaves the default in Ikemen GO. Repeated keys in those sections also take their last value here (not checked against a corpus yet).

Found by the review of item 028 (2026-12-14).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [x] Every section's lines are split by one rule, Ikemen GO's (cited)
- [x] A repeated key in any section is read from its first occurrence, as Ikemen GO does
- [x] A corpus scan counts how many real stages this changes; unmodified saves stay byte-exact

## Result
Every section's lines are split by Ikemen GO's rule, and a line with no `=` counts as an empty value. No stage file of the collection changes.
