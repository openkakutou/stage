---
status: done
---
# An edited animation block keeps its comments

## Description
Left by item 049 (decision 019): a `[Begin Action N]` block whose animation is edited is written again whole, so its comments and `Clsn` lines are lost. No editor edits stage animations today; blocks that are not edited are kept as they are. Also: removing a background element leaves its id in the `ctrlID` lists of the controllers that name it (the caller's to do, not written in docs/api.md).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] One edited frame changes its own line only
- [x] docs/api.md says who updates the ctrlID lists when an element is removed
