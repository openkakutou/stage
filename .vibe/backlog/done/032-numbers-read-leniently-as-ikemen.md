---
status: done
depends_on: []
---
# Numbers with trailing text read as Ikemen GO reads them

## Description
Ikemen GO reads a number by its leading digits and never fails (`Atoi`/`Atof`, src/common.go:191-226 @ 54d4148a). This library rejects the whole stage when a number carries trailing text. 16 real stages of the local corpus (Guilty Gear stages under `~/retrogaming/Ikemen/pending-chars/…/stages`, e.g. ggxxac_unknown.def line 45 `zoffset = 222` followed by full-width Shift-JIS spaces) fail to load here with `invalid zoffset`, while Ikemen GO's reader accepts such a value (corpus run of 2026-12-14, `STAGE_CORPUS_DIR` on that folder). Other keys may have the same habit (not scanned).

Found while verifying item 028 (2026-12-14).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [ ] A number followed by other text reads its leading part, as Ikemen GO does (cited)
- [ ] The 16 stages load; the corpus scan shows which keys carry trailing text
- [ ] An unmodified save stays byte-exact
