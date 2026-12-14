---
status: todo
depends_on: []
---
# A save keeps elements with no sprite or no action as Ikemen GO reads them

## Description
Three save cases change what Ikemen GO shows, all on the fresh-write path (an edited stage), found by the review of item 027 (2026-12-14):
- A normal or parallax element read with neither `spriteno` nor `actionno` draws nothing in Ikemen GO (src/stage.go:326-331 @ 54d4148a); a save writes `spriteno = 0,0`, which draws sprite 0,0.
- An anim element read with `spriteno` and no `actionno` shows that sprite in Ikemen GO (src/stage.go:312-327); a save writes `actionno = 0` and drops the sprite, and Ikemen GO then refuses the stage ("Invalid BG action", src/stage.go:318) when no action 0 exists.
- The "no spriteno" flag is set only when reading a file: an editor that gives such an element sprite 0,0 cannot tell the library, so the choice must reach the save (stage-editor never sets the flag today).

How often these elements occur in real stages is not checked yet.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [ ] Each case above saves a file Ikemen GO reads the same way as before the save (cited)
- [ ] A sprite chosen in an editor for such an element is written
- [ ] An unmodified file still round-trips byte-exact
