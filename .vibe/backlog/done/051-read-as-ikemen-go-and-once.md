---
status: done
---
# A stage's .def is read as Ikemen GO reads it, and once

## Description
Step `stage` of `roadmap` backlog 031 (decision 055): the reading rules that real files show, and what `game`, `stage-editor` and `stage-viewer-web` read again of the same file. See decision 022.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] A byte order mark, a line over 64 KiB and a header that does not close are read as Ikemen GO reads them, and kept by a save
- [x] The versions, `displayname`, `bgclearcolor` and `debugbg` are given in Go and by `load`, and written back
- [x] docs/api.md says what replaces each second reading of the `.def`
- [x] Every field read is compared with Ikemen GO's own functions on both collections, each difference left explained
- [x] An unedited save is byte-exact and a one-value edit changes its line only, on both collections
