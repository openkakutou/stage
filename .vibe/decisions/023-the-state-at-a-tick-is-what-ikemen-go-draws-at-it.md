---
date: 2026-12-27
status: accepted
---
# The state at a tick is what Ikemen GO draws at it
**Context:** pictures of 46 stages in Ikemen GO v1.0.0 and in the game, at the same ticks, showed animations, controllers and sines one tick ahead in the game: 54 % of the pixels of RBFF South Station. `StateAt(T)` mixed two moments: the controllers, the sine and the animation of Ikemen GO's tick T, but the position before that tick's velocity (the known difference of decision 018).
**Decision:** `StateAt(T)` is what is drawn once Ikemen GO's stage has run its tick T, the first being 0 (`Stage.action`, src/stage.go:1812-1866, src/anim.go:784-812 @ v1.0.0): the controllers of T, the position moved T+1 times, the sine and the animation read before the tick counts them. A game that has run N ticks asks for N-1.
**Reason:** one number names one picture of the real program; the only thing that moves for a consumer is a velocity, by one tick.
**Rejected alternatives:** delaying the controllers, the sines and the animations by one and leaving the velocity (every window and every animation of every consumer would move, and a preview at tick 0 would show the stage before its first controllers).
