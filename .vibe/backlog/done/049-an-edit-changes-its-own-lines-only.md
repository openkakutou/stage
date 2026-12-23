---
status: done
---
# An edit changes its own lines only

## Description
`SerializeDef(original, stage)` gives the original bytes back when nothing changed, but writes the whole file again from the model as soon as one value did (only BGCtrl, [Shadow] and [Reflection] are patched in place). What the model does not hold is lost. Seen from stage-editor on real stages, after a change of one camera bound: Training.def goes from 180 to 143 lines; Dengeki_Subway_TWS.def loses its 116 comments and [Reflection]; cvs2london.def loses `[Begin Action 9000]`, [Music], [Reflection] and its comments.
Reported by the UX pass of stage-editor (its item 013), where Save now warns before it drops content.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] For each .def of the real collection and each kind of edit (camera, bounds, player start, info, a background element's position, sprite, velocity, tile, window, blend), the saved file differs from the original by the lines of the edited keys only: comments, unknown keys and sections, key order, line ends, encoding are kept
- [x] Adding, removing and moving an element touches that element's section only
- [x] The saved file, read again, gives the model that was asked for
- [x] A new stage, with no original, is written as before

## Result (2026-12-23)
v0.34.0, decision 019. On the 58 .def of the real collection, 524 edits of 14 kinds: 3 lines changed at most for a key, 19 for an element, against 1604 and 1621 before, and each file read again gives the model asked for. cvs2london with two edited values opens in the real Ikemen GO. What an edited [Begin Action] block still loses is item 050.
