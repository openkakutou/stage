---
status: in_progress
depends_on: []
---
# The WASM lists the sprites of a sheet

## Description
`stage-viewer-web` and `stage-editor` download the `sff` WASM next to the stage one, at an old version (roadmap#029). The stage WASM already decodes sprites (`resolveSprites`), but cannot list a sheet: the viewer needs each sprite's axis to place it and must tell a missing sprite from one that fails to decode, the editor needs every group and image to check references and fill its sprite picker.

## Acceptance Criteria
- [ ] An export lists the sprites of a sheet with what `OpenKakutouSff.load` gives, never throws, and is covered by the smoke test
- [ ] The two apps can drop `sff`: nothing else they call is missing
