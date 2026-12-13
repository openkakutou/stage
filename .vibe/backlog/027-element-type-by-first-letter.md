---
status: todo
---
# Element type read by its first letter

## Description
Ikemen GO reads a background element's `type` by its first letter only: `n` normal, `a` anim, `p` parallax, `v` video, `d` dummy, case-insensitive; any other value leaves the element at its defaults (`src/stage.go:214-231` @ 54d4148a). This library matches the whole word (`normal`, `parallax`, `anim`) and reads any other value as normal (`parseBGElementKey` in `parser.go`). A real stage with `type = anime` or `type = anim0` is therefore animated in Ikemen GO and a still sprite here.

Found while doing item 024 (2026-12-13): 4 elements typed `anime` and 1 typed `anim0` in the local Ikemen GO collection, by a script scan; not seen in the ikemen-quick-versus corpus.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [ ] An element's type is read from the first letter of its `type` value, as Ikemen GO does (cited)
- [ ] An element whose `type` is absent or starts with another letter behaves as in Ikemen GO (cited)
- [ ] A save writes back the type as read, and an unmodified file still round-trips byte-exact
