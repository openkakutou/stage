---
status: done
---
# First key wins in background controller sections

## Description
Ikemen GO reads a `[BGCtrlDef]` or `[BGCtrl]` section into a key map that keeps the first occurrence of a repeated key (`IniSection.Parse`, `src/common.go:1085-1088` @ 54d4148a). This library keeps the last one for `ctrlID`, `type`, `time` and `looptime` (`parseBGCtrlKey` / `parseBGCtrlDefKey` in `bgctrl.go`), and an empty `ctrlID =` after a real one resets the list. The targeted patch (`scanBGCtrlSections` in `bgctrl_patch.go`) also records the last line of a typed key, so an edit would replace a line Ikemen GO does not read. A section with a repeated key therefore targets other elements, or plays at another time, than in Ikemen GO.

Found by the review of backlog item 019 (2026-12-10); not yet confirmed on a real stage file.

## Acceptance Criteria
- [x] A repeated `ctrlID`, `type`, `time` or `looptime` in one section is read from its first occurrence, as Ikemen GO does (cited)
- [x] The targeted patch edits the line that is read, and an unmodified file still round-trips byte-exact
- [x] The local real-stage corpus is scanned for repeated keys in these sections, and the result recorded

## Notes
Must stay compatible with both MUGEN and Ikemen GO; Ikemen GO is the reference.
- Done 2026-12-14. Corpus scan (script over every `.def` file): 0 repeated `ctrlID`/`type`/`time`/`looptime` keys in 158 `[BGCtrlDef]`/`[BGCtrl]` sections of the ikemen-quick-versus stages, 10 of the local Ikemen GO stages and 101 of its pending characters' stages. A later repeated typed key is skipped even when its value is invalid, as Ikemen GO never reads it.
