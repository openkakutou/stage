---
status: todo
depends_on: []
---
# Background element keys read from their first occurrence

## Description
Ikemen GO keeps the first occurrence of a key in an ini section (`IniSection.Parse`, src/common.go:1085-1088 @ 54d4148a), and `readBackGround` reads only that value. This library applies the keys of a `[BG …]` section in file order, so a repeated `layerno`, `start`, `spriteno`, `id`… takes its last value, and a malformed later duplicate makes the whole stage fail to load (`applyBGElementKeys` in `parser.go`). `type` already follows the first occurrence (item 027), as do the BGCtrl sections (item 026).

Found by the review of item 027 (2026-12-14). How often real stages repeat a key in a `[BG]` section is not checked yet (a corpus scan would settle it).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [ ] A key repeated in a background element section is read from its first occurrence, as Ikemen GO does (cited)
- [ ] A malformed later duplicate does not stop the stage from loading
- [ ] A save of an unmodified file stays byte-exact; an edit patches the line Ikemen GO reads
