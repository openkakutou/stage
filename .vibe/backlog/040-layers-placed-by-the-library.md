---
status: todo
depends_on: []
---
# The library places the layers

## Description
Where a layer is drawn for a camera position is written four times: `ResolveParallaxPosition` here (used only by its tests), stage-viewer-web/src/viewer/background-composition.ts, game/src/rendering/scene-composition.ts, and game/native/internal/game/camera.go (`LayerOrigin`, `ElementScale`, `LayerZoom`, `TileRun`), the only one that follows Ikemen GO's lines. Whatever game 131 (scale, parallax) fixes would stay out of the viewer and the editor. `lifebar` already does this for its elements (`Place`, used by the game and exported to the apps).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The game's placement functions live here, with their tests and Ikemen GO lines, and replace `ResolveParallaxPosition`
- [ ] The WASM exports them; `stage-viewer-web` and `stage-editor` compute no position themselves
- [ ] `game` calls them, and draws as before
