# Ubiquitous Language

## BG element
A single background layer of a stage — a static sprite, a depth-scrolling (parallax) layer, or an `.air`-animated layer — drawn at a given position and draw order relative to the characters. Modeled by `BGElement`, distinguished by its `Type`.
**Do not confuse with:** Parallax, which is one specific *kind* of BG element, not the general concept.
_Sources: `bg_element.go`_

## Parallax
A BG element whose scroll speed is a fraction of the camera's own movement, so it appears to sit farther away than layers that scroll at full speed — the classic depth illusion in a 2D background. Expressed as the element's `DeltaX`/`DeltaY` scroll ratio; `PlaceBGElement` computes the resulting on-screen position, scale and tiles from a given camera position.
_Sources: `bg_element.go`, `animation.go`_

## BG animation
The frame sequence an animated BG element (`BGElementAnim`) plays over time — which sprite is shown and for how long, plus the point playback loops back to once the sequence finishes once. Same underlying `[Begin Action N]` file syntax as a character's own `.air` animations, so it mirrors that concept, but is a stage's own frame sequence rather than a shared one. `Parse` reads it from real `.def` text into `Stage.Animations`, keyed by action number; `ResolveAnimationFrame` resolves the currently-visible sprite from elapsed time.
**Do not confuse with:** Parallax, which is about scroll position, not which sprite is shown.
_Sources: `animation.go`, `parser.go`, `serializer.go`_

## Camera bounds
The box the camera's own scroll position is clamped to as it follows the characters — distinct from Stage boundaries, which clamp the characters instead.
**Do not confuse with:** Stage boundaries.
_Sources: `bounds.go`_

## Stage boundaries
The range characters are allowed to move within during a match — distinct from Camera bounds, which clamp the camera instead. A left/right (horizontal) range is always defined; a model-based stage additionally defines a top/bottom (depth) range. No vertical (up/down) counterpart exists in the format.
**Do not confuse with:** Camera bounds, Perspective scaling.
_Sources: `bounds.go`, `.vibe/decisions/001-stage-boundaries-model-left-right-only.md`_

## Local coordinate space
The pixel coordinate system a stage's positions (BG element placement, ground level) are expressed in, independent of the actual resolution the stage is rendered at. A stage may author its BG element sprite art at a different resolution than this space and reconcile the two with a draw-time scale factor (`BGdef.XScale`/`YScale`, defaulting to 1 — no scaling — when unspecified).
_Sources: `bgdef.go`, `parser.go`_

## Model-based stage
A stage rendered from a 3D model instead of 2D sprite layers — Ikemen GO's 3D stage extension. Identified by whether the stage references a model file at all; a stage with none is a traditional 2D (sprite-based) stage and every 3D-only setting stays unused.
**Do not confuse with:** BG element, which is a 2D stage's own layer concept.
_Sources: `bgdef.go`, `model.go`_

## Perspective scaling
How a character's on-screen size and vertical screen offset change with their depth (Z) position on a model-based stage — the illusion that a character farther from the camera appears smaller and higher on screen.
**Do not confuse with:** Stage boundaries, which clamp where a character may move, not how it is drawn once there.
_Sources: `scaling.go`_

## BG controller
A timed instruction a stage attaches to its backgrounds — for example showing or hiding a layer or changing a palette effect — grouped under a named `[BGCtrlDef]` group that carries a loop time and is followed by its `[BGCtrl]` blocks. Modeled by `BGCtrlDef` and `BGCtrl`; `Parse` reads them into `Stage.BGCtrlDefs`, keeping unknown types and their parameters as written.
**Do not confuse with:** BG element, the layer a controller acts on, not the instruction itself.
_Sources: `bgctrl.go`, `parser.go`_

## Controller targeting (ctrlID)
The rule deciding which BG elements a BG controller acts on: the controller's own `ctrlID` list if non-empty, else its group's; an element whose `id` is in the list is targeted, an empty list or exactly `-1` targets every element, and an explicit `0` targets the elements without an `id` (decision `014`, superseding `012`'s "0 = all"). Modeled by `BGCtrl.CtrlIDs`, `BGCtrlDef.CtrlIDs` and `BGElement.ID`.
**Do not confuse with:** the BG element's name, which is not unique and plays no part in targeting.
_Sources: `bgctrl_resolve.go`, `bgctrl.go`_

## Group period
The group period: the span of `LoopTime` ticks (a positive `looptime` of the BG controller group) after which the group's state is rebuilt, starting at `tick - tick mod LoopTime`; without a `looptime` there is a single period. Controller `time` windows are not read against it but against the raw tick (decision `016`).
**Do not confuse with:** the global playback tick, which keeps counting across loops, and the time a window is read against (the raw tick).
_Sources: `bgctrl_resolve.go`_
