---
date: 2026-12-25
status: accepted
---
# A stage's .def is read as Ikemen GO reads it, and once

**Amends:** 008 and 015 (nothing in the text refuses a stage any more, `[Model]` `offset` and `scale` stop at the first part that is no number, `start` is a decimal), 013 (the first action of a number is read), 014 (a controller before any `[BGCtrlDef]` is read). Step `stage` of `roadmap` decision 055, backlog 031.

**Context:** `game` reads a stage's `.def` again for its versions, its display name and its `[BGDef]`; `stage-editor` and `stage-viewer-web` have readers of their own. Ikemen GO's own `loadStage`, `ReadAnimationTable` and what they call (@ 54d4148a), copied out of its sources with files, sprites and models replaced by stubs, was run beside `Parse` on the 676 distinct stages of `ikemen-quick-versus` and `retrogaming/Ikemen` (zip archives included), field by field.

**What differed, and what is done:**

| Field | Stages | Cause | Now |
|---|---|---|---|
| name, author, `roundpos` | 4 | byte order mark before `[Info]` | the mark is dropped, and put back by a save |
| action frames | 6 | an action number written twice: Ikemen GO keeps the first | the first is read and edited |
| element start, delta, velocity, ground line | 30, 9, 3, 9 | `positionlink` not read; `start` cut to an integer | `PositionLink`, applied where the layers are placed; `StartX`/`StartY` are `float64` |
| element window | 1 | `maskwindow` not read | `MaskWindow` |
| controllers | 1 | a `[BGCtrl]` before any `[BGCtrlDef]` | a first group with `NoHeader` |
| start z of players 3 to 8 | 24 | taken from player 1 or 2 | same |
| `[Scaling]` | 126 | ignored by Ikemen GO on a MUGEN 1.0 or 1.1 stage | `Scaling` stays as written, `ResolveScaling` gives the one in effect |
| shadow colour | 7 | black on a MUGEN 1.1 stage | as written: the sprite sheet's version counts too, and is not read here. `Versions` gives what the caller needs |
| versions, `displayname`, `bgclearcolor`, `debugbg` | all | not read | read |

Left as they are, one stage each: a bound of 19999999, which a 32-bit float rounds to 20000000; a scale of -0 against 0. Two stages that Ikemen GO refuses open here on purpose, so that an editor can correct them: an action that does not exist, and a `"""` that its `[Music]` reader does not close.

The same comparison on 7,890 generated texts (every header form of `section_name_test.go`, repeated and misplaced keys, marks, both line ends) found one more rule, corrected: a file without `[Info]` does not floor the camera, whatever its version would say. What else it shows is under "Not done".

**Decision:**
1. **One reader of headers** (`section.go`) for `Parse`, for the edits and for `SectionSources`: Ikemen GO's `SectionName` and the names its loader asks for. A broken header is a section of its own that nobody reads: its lines are skipped, and stay when the section before it goes.
2. **What is written stays in the model, what it amounts to is worked out** where it is used: a linked element keeps its own start, so a save changes nothing it was not asked to.
3. **The versions are kept as written**, as `character` does, and `Versions` reads them.
4. **`HasBGDef` is a function, not a field:** a stage built in code always writes the section, so a field would be false there and true once read back.
5. **A save writes `roundpos` in `[BGDef]`** when the stage floors or not against its versions. `mugenversion = 1.1` is still given to a new stage without versions, by `Serialize` only.
6. **An edit in place is told from a move** (amends 019): when the layers are as many, no fewer are equal place by place than in order, and they are not the same ones reordered, each one is itself. Four real stages repeat a layer with one sprite number changed; editing the first into the second moved their comments.

**The save, on the 676 stages:** the unedited one is byte-exact for all. Of the 8,964 edits of `patch_corpus_test.go`, no edit of one value changes a line of another key; the test still reports one stage without `[Camera]` or `[PlayerInfo]` (z10 Start, a whole section is added) and one whose repeated lines it takes for a move. What it reports for elements added, removed and moved is the same as at v0.40.0: line ends, blank lines, and nine stages where a copied `anim` element holds both a `spriteno` and an `actionno`, which the save refuses by name.

**API breaks:**
- `BGElement.StartX` and `StartY` go from `int` to `float64`: six real stages write a fraction. The JSON stays a number.
- `Parse`, `ParseDocument`, `load` and `save` no longer fail on a malformed text; only the reader's own failure is an error.
- `Serialize` writes the versions the stage has instead of always `mugenversion = 1.1`.

**Rejected alternatives:**
- *Apply the link in `Parse`*, as Ikemen GO does: an edit of the followed element would not move the others, and a save would write starts nobody typed.
- *Fraction fields next to the integers:* two fields for one value, which an editor can leave apart.
- *Read a shadow as black in `Parse`:* the colour written would be lost by an edit, and the answer would still be wrong for a sheet of version 2.01.

**Not done, since no stage of the two collections shows it:** `leftbound` and `rightbound` absent on a stage whose localcoord width is not 320 (Ikemen GO scales the default of 1000, `Parse` does not, and a save after an edit of `localcoord` would have to write them), the fraction of a bound, a `displayname` written empty (Ikemen GO shows no name), a language section (`[en.Info]`), an action without a frame (Ikemen GO copies the next one), `Copy Action`, a repeated `bgmusic` (its `[Music]` is read by another reader, `go-ini`), quotes `'` around `spr` and `model`. The background of a storyboard (`ParseBackground`) was not compared; its `positionlink` follows another rule in `loadBGDef` (src/bgdef.go:94-98), read here as a stage's.
