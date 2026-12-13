---
status: done
---
# A save keeps what it did not change

## Description
Found by the audit of 2026-11-21 (medium):
- `actionno` and its `[Begin Action]` block are written only for `type = anim` (`serializer.go:393`, 444). Ikemen GO plays the action of any non-normal element, or one without `spriteno` (stage.go:312-316): saving a parallax element with `actionno` replaces its animation with `spriteno = 0,0`.
- `SerializeDef` compares the model that came through JSON with the parsed one (`save.go:53`). `json.Marshal` turns invalid UTF-8 into U+FFFD, so a Shift-JIS or Latin-1 stage never compares equal: saving it unchanged takes the fresh path, losing comments and unmodelled sections and mangling its names.

## Acceptance Criteria
- [x] An element of any type keeps its `actionno` and action block on save
- [x] Saving a Shift-JIS stage unchanged returns its bytes unchanged

## Notes
Done 2026-12-13. `actionno` is written for an anim element and for any other element whose action number is set, and a normal element read without `spriteno` is written without it (new `BGElement.NoSprite`); action 0 on a non-anim element cannot be told from an absent key and is not written (no such element in the local corpora, by a script scan). On the local Ikemen GO collection, an unchanged stage saved after a JSON round trip came back different for 10 of 293 stages before the fix, 0 after. The element type read by its first letter is item 027.
