---
status: todo
depends_on: []
---
# The start zoom and the camera keys the zoom still needs

## Description
Found while porting the zoom into the game (game#129). Not read by the library: `startzoom` (written by 18 of the 58 stage files of the `ikemen-quick-versus` collection, counted on 2026-12-22), `zoomanchor`, `zoomindelay`, `zoominspeed`, `zoomoutspeed`, `boundhighzoomdelta`, `verticalfollowzoomdelta`, `tensionvel`, `autocenter` (Ikemen GO src/stage.go:1380-1445 @ 54d4148a).
A written `tension = 0` cannot be told from an absent one: Otherworldly Forest writes 0 and the game uses 50, so its camera differs from Ikemen GO's from tick 284 of a recording.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each key is read with Ikemen GO's default, and one whose absence matters says when it is absent
- [ ] A written `tension = 0` is told from an absent one
