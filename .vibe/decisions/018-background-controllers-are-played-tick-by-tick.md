---
date: 2026-12-22
status: accepted, its known difference superseded by 023
---
# Background controllers are played tick by tick
**Context:** `posadd` and `veladd` add on every active tick, the state goes on across a group's loop, `velset` replaces the element's own velocity and an `anim` controller restarts the animation (Ikemen GO, src/stage.go @ 54d4148a). A formula from tick 0 (decision 016) could not follow this.
**Decision:** `BGCtrlSimulation` holds the state and plays the ticks one by one; `StateAt` goes forward from where it is and starts again from 0 for an earlier tick. `ResolveBGCtrlState(s, tick)` stays, on top of it, and costs more the later the tick: a consumer that shows successive ticks keeps a simulation (or, on the web, opens the stage with `openStage`). A tick over 262144 counts as that one.
**Reason:** the pictures of the real program after a loop match only this way.
**Known difference:** at the exact tick a controller fires, the real program's picture is still the one before it: its frame t shows the controllers up to t-1. Tick T here shows the controllers of T, as before.
**Rejected alternatives:** a closed formula per controller (each new history-dependent case breaks it); shifting every tick by one (every consumer and test would move for one frame of difference).
