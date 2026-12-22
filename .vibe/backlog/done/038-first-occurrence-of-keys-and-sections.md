---
status: done
depends_on: []
---
# A key or a section written twice keeps its first occurrence

## Description
Ikemen GO keeps the first value of a key written twice in a section (`IniSection.Parse`, src/common.go:1071-1086 @ 54d4148a) and reads only the first section of a name outside the background elements (src/stage.go:1206-1214). The library keeps the last. In the `ikemen-quick-versus` collection, Church Beach writes `tensionhigh`, `tensionlow`, `tension`, `zoomin` and `zoomout` twice: Ikemen GO uses 600 for `tensionlow`, the library gives -300.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Every section reads a repeated key, and a repeated section, as Ikemen GO does, with the source line
- [x] Saving an edited stage reads back the edited value: a background controller edit changes the line that is read; any other edit writes the file afresh, each key once, as it did before
