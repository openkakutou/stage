---
status: in_progress
depends_on: []
---
# A stage's shadow and reflection settings are read

## Description
`[Shadow]` and `[Reflection]` (and their Ikemen GO keys) say how the fighters' shadows and reflections are drawn. The parser ignores both sections (parser.go), so game#127 cannot draw them from the library, and an editor cannot show them.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Every key Ikemen GO reads in the two sections is on the model with Ikemen GO's default when absent (src/stage.go @ 54d4148a), the web build's JSON included
- [ ] They are written back by Serialize and patched in place by the document save; an unmodified save stays byte-exact
- [ ] How many stage files of the collection write each key is given
