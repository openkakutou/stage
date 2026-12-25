---
date: 2026-12-25
status: accepted
---
# A sprite stored as a PNG is handed over as a PNG

**Problem.** Opening a stage in a page spent most of its time in this module's PNG decoder (`image/png`, `compress/flate` compiled to WebAssembly): 10 s for Church Beach's 10.8 MB sheet in a browser. The browser has a decoder in native code that works outside the thread that asks.

**Decision.** `sheetSpritePNG` gives the stored file. The PNG of an indexed sprite (format 10) is not what the game draws: Ikemen GO keeps its indexes and applies the sheet's palette. Handing over indexes would need the browser to give them, which no API does; so the module writes the sheet's palette into the file, in the `PLTE` and `tRNS` chunks, and the browser's own decoding gives the final colours. The compressed pixels are not touched, so it costs a copy and a checksum. The chunks that change the colours are left out for the same reason: the game reads none of them.

The module answers `null` rather than a file it is not sure of: a chunk's checksum is wrong (the library refuses the file, a browser may draw a part of it), more than 8 bits a channel (the rounding is the decoder's own), a size that is not the sheet's, or a format 10 that is not indexed. The caller then decodes it here.

A sheet is kept by a handle, as a stage is (`openStage`), so that sprites are taken one at a time without copying the file at each call.

**Checked.** The file decoded by `image/png` equals `sff.ResolveSpritePixels` for the 392 PNG sprites of the 49 real sheets (`TestPNG_RealSheets_DecodeToTheLibrarysPixels`); decoded by Chromium and drawn on a canvas, over nothing and over a colour, too (`stage-viewer-web`, `tests/visual/sprite-pixels.spec.ts`).

**Not covered.** A PNG whose checksums are right but whose compressed data is short is refused by the library and may be drawn in part by a browser. None of the real sheets has one.
