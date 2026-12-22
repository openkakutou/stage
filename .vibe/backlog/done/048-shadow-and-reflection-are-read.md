---
status: done
depends_on: []
---
# A stage's shadow and reflection settings are read

## Description
`[Shadow]` and `[Reflection]` (and their Ikemen GO keys) say how the fighters' shadows and reflections are drawn. The parser ignores both sections (parser.go), so game#127 cannot draw them from the library, and an editor cannot show them.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Every key Ikemen GO reads in the two sections is on the model with Ikemen GO's default when absent (src/stage.go @ 54d4148a), the web build's JSON included
- [x] They are written back by Serialize and patched in place by the document save; an unmodified save stays byte-exact
- [x] How many stage files of the collection write each key is given

## Result
`Stage.Shadow` and `Stage.Reflection`, read, written, patched in place, in the web build's JSON. Of the 58 stage files: `shadow.color` and `yscale` in 58, `shadow.intensity` 55, `fade.range` 53, `reflection.intensity` 55, no other key Ikemen GO reads. Left to the consumer: Ikemen GO draws the shadow black for a MUGEN 1.1 stage whatever its colour (stage.go:1578-1581), which depends on the versions and on the sheet's; and the final colour, which mixes the fighter's own settings.
