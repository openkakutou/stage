---
date: 2026-12-19
status: accepted
---
# Every stage number is read as Ikemen GO reads it

**Context:** Backlog item 032. Sixteen real Guilty Gear stages fail to load because `zoffset = 222` is followed by Shift-JIS full-width spaces, and one of them also has `spriteno = 0,8,,A1`. Ikemen GO at commit `54d4148a` loads them all: it converts numbers with `Atoi`/`Atof` (`src/common.go:191-270`), which read the leading part and never fail. Decision `008` limited each tolerance to the keys where a real file showed it, so the library still rejected trailing text on every other key.

**Decision:**
1. **Conversion.** An integer is read as `Atoi` reads it: optional sign, leading digits, clamped to the int32 range. A float is read as `Atof` reads it: optional sign, leading digits with at most one decimal point, and an exponent. A value with no leading digit reads as 0; an empty value keeps the field's current value.
2. **Per-key reader.** Each key uses the reader Ikemen GO uses for it (`src/stage.go`): `ReadI32`/`ReadF32` trim each comma part and read it (`src/common.go:1102-1131`); `readI32ForStage`/`readF32ForStage` trim each part on the left only and stop the list at the first part that still contains whitespace (`src/common.go:1150-1209`). Parts beyond the fields a key fills are ignored, and an empty part keeps that field's value.
3. **Strict where Ikemen GO is strict.** `[Model]` `offset`/`scale` (`strconv.ParseFloat`, `src/stage.go:1519`, `1533`) keep their current reading.
4. **Supersedes** part of decision `008`: its "only where evidence was found" scoping, and its second tolerance: `zoffset` is no longer read as a float and rounded: `zoffset = 555.0` reads as 555 by truncation, as `Atoi` does. Two of its three tolerances stay: a single `tile`/`tilespacing` value applies to both axes, and a blank frame `time` reads as 0.
5. **Supersedes** the shortcut of decision `014` that left integers unclamped: `ctrlID` lists and every BGCtrl integer are now clamped to the int32 range like any other stage integer.
6. **Accepted divergences from `Atof`**, kept because no real stage was seen using these forms: with a signed number, Ikemen GO reads the exponent sign from the wrong byte (`src/common.go:252-263`), so `-1e-2` is -100 there and -0.01 here; and an exponent past the float range (`1e999`) reads as 0 here, because infinity cannot be saved as JSON for web consumers. The library never writes a float with an exponent, so a stage it saves reads the same in Ikemen GO. A BG element's `start` and the `[PlayerInfo]` `leftbound`/`rightbound`, which Ikemen GO reads as floats, are read the same way and then truncated into the model's integer fields, which keeps the JSON API unchanged; so a fractional `start` y linked by `zoffsetlink` with a `yscale` other than 1 can resolve the ground line one unit away from Ikemen GO (`src/stage.go:1760`).
7. **Supersedes** point 7 of decision `012` for numbers: a BG controller value is never "unparsable" any more. A `visible`, `enabled` or `anim` controller with a blank or missing `value` runs with 0, as Ikemen GO does (`bgc.v` stays 0, `src/stage.go:1031-1032`, `1860-1877`), and a key given twice is read from its first occurrence even when that one is blank (`src/common.go:1085-1088`).

**Reason:** Compatibility with Ikemen GO is a MUST across the organization. Fixing key by key as each real file turns up repeats the same failure on the next stage.

**Rejected alternatives:** *Extend the tolerance to `zoffset` and `spriteno` only*: this follows decision `008` but leaves every other key failing on the next real file, where Ikemen GO loads it. *One lenient reader for every key*: Ikemen GO's two readers treat whitespace inside a comma list differently, so the values read would differ from Ikemen GO's.
