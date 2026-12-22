---
status: todo
depends_on: []
---
# Vertical camera and layer keys not read yet

## Description
Ikemen GO reads these keys for the camera's height and the layers' vertical drawing; the library does not (listed by game item 106): camera `yscrollspeed`, `lowestcap`, `overdrawhigh`, `cuthigh`, `zboundtop`, `zboundbot`, `autozoom`; layer `yscaledelta`, `window`, `windowdelta`.
Seen on 2026-12-22 on the stage JB Jungle of the `ikemen-quick-versus` collection: with the camera at the top of a jump, a thin strip shows along the top of the screen where a layer ends. That `overdrawhigh` or `cuthigh` covers it in Ikemen GO is not verified.
How often real stages use each key is not checked yet.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Each key is read with Ikemen GO's default, or its absence is recorded with the reason
- [ ] The parsed values reach the WASM output, and an unedited file stays identical on saving
