---
status: done
depends_on: []
---
# Background sections with any name prefix

## Description
Ikemen GO reads a background under any name: a stage uses `[BGDef]`, `[BG …]`, `[BGCtrlDef …]`, `[BGCtrl …]`, while a storyboard scene's `bg.name = intro` uses `[IntroDef]`, `[Intro …]`, `[IntroCtrlDef …]`, `[IntroCtrl …]` (src/bgdef.go loadBGDef with the bg name @ 54d4148a). `game` item 092 renames a storyboard's section headers to the stage prefix before calling `Parse`, as a marked shortcut. `ResolveBGCtrlState` also allocates its result on every tick; the game calls it each frame.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility.

## Acceptance Criteria
- [x] A call parses the background sections of a given name from a file, with its `[Begin Action]` animations, as Parse does for the "BG" name
- [x] A variant of ResolveBGCtrlState fills a caller's slice without allocating
- [x] `game` drops its header rename (its `renameBackground` shortcut)

## Result
`ParseBackground(r, name)` and `BGCtrlSimulation.StateInto`. In the collection 29 files (endings, intros, credits) name a background whose controllers the game's rename loses; the game's part is game#145.
