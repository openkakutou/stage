---
status: done
depends_on: []
---
# A stage that names another one for each round

## Description
`cvs2london.def` names other stage files with `round1def`, `round2def`, from the content's root; without these files Ikemen GO refuses the stage. Neither the library nor the game knows these keys (found by the scoping of game#135). It is the only one of the 58 stage files of the `ikemen-quick-versus` collection known to do it; not counted.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The keys are read as Ikemen GO reads them, and the item for the game is written

## Result
`Stage.RoundDefs` and `Stage.RoundLoop`. The collection's `cvs2london.def` is refused by the real program as installed: it looks for its round files in `stages/`, and they are beside it (run on 2026-12-22). The game's part is game#144.
