# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.44.0] - 2026-12-31

### Added

- `BGPlay`: the background of a stage as a match plays it, one tick after the other. A round puts back the places, the velocities and what is shown, and keeps the action an element was given, as Ikemen GO v1.0.0 does. Its elements (`Select`, `Change`, `SetPos`, `SetVel`, `SetAction`) and its controllers (`ChangeCtrls`, by `sctrlid`) can be changed during the match.
- `BGElement.GiveBlend`: the blend a character gives an element during a match, with its own factors for every mode.

## [0.43.0] - 2026-12-31

### Added

- `BGdef.AutoTurn` and `BGdef.ResetBG` (`[StageInfo]` `autoturn`, `resetbg`) and `Stage.Constants` (`[Constants]`), as Ikemen GO v1.0.0 reads them: read, given by `load`, and written by `Serialize` and `SerializeDef`.

### Fixed

- `StageBoundaries.Left` and `Right` of a stage that writes none follow its localcoord, as in Ikemen GO v1.0.0: 4000 each way for a 1280-wide stage, not 1000.

## [0.42.0] - 2026-12-27

### Added

- `ResolveBGFrame`: the frame of an action as Ikemen GO draws it, with its own scale and angle and what `Interpolate Offset`, `Scale` and `Angle` add at the tick. `ResolveBGBlend` applies `Interpolate Blend`. 12 of the 676 distinct stages of two real collections have such a line: Dark Sakura Hive stayed bright red and still where it fades and turns.
- `BGAnimFrame.ScaleX`, `ScaleY` and `Angle` (as written) and `BGAnimation.InterpolateOffset`, `InterpolateScale`, `InterpolateAngle` and `InterpolateBlend`: read, given by `load`, written by `Serialize`. An edit leaves the `Interpolate` lines of a file where they are.
- `BGSprite.ScaleX`, `ScaleY`, `Angle` and `InFrame`, and `BGPlacement.Angle`, `PivotX` and `PivotY`: a page that draws the placements turns each copy by `angle` about its pivot when it is not 0.
- `Stage.GroundOffset`: how far the element of `zoffsetlink` has moved the ground.

### Changed

- The state at tick T is what Ikemen GO v1.0.0 draws at its tick T, the first being 0: a velocity shows from the tick it starts, one tick earlier than before. The controllers, the sines and the animations show at the same tick numbers. A caller that counts the ticks it has run asks for that number less one (decision 023).
- `BGSprite.OffsetX` and `OffsetY` are `float64` (they were `int`). The JSON stays a number.

## [0.41.0] - 2026-12-25

### Added

- `BGdef.ClearColor` and `BGdef.DebugBG` (`bgclearcolor` and `debugbg` of `[BGDef]`), the colour behind the layers: read, written back and given by `load` (`bgDef.clearColor`, `bgDef.debugBG`). 116 of the 676 distinct stages of two real collections write `debugbg = 1`, which Ikemen GO shows as magenta; none writes a colour other than black.
- `Stage.DisplayName`, `MugenVersion` and `IkemenVersion` (`[Info]`, as written), and `Stage.Versions()`, which reads the versions as Ikemen GO does; `load` gives them too, with `versions` as numbers. `HasBGDef` (`hasBGDef` in `load`'s answer) tells a stage from another `.def`, `SectionSources` (`sectionSources` in the module) gives the lines of each section and key read, and `ResolveScaling` the `[Scaling]` in effect. docs/api.md says what each second reading of a stage's `.def` in the other repositories is replaced by.
- `BGElement.PositionLink` and `BGElement.MaskWindow` (`positionlink`, `maskwindow`), applied by `ResolveBGCtrlState`, `PlaceBGElement(s)` and `ResolvedZOffset`: a linked layer was drawn at its own start (240 px too high on the real stage rbff-south-station).
- `BGCtrlDef.NoHeader`: the `[BGCtrl]` sections before any `[BGCtrlDef]` are read, as a first group.

### Changed

- `BGElement.StartX` and `StartY` are `float64` (they were `int`): the fraction of a `start` is kept, as Ikemen GO keeps it. The JSON stays a number. A Go caller that needs an integer converts.
- `Parse`, `ParseDocument`, `load` and `save` refuse no text any more: what Ikemen GO skips is skipped (a header that does not close with its lines, a frame line with fewer than 5 fields, a `[Model]` `offset` or `scale` from its first part that is not a number). Only a reader that fails is an error.
- `Serialize` writes the versions the stage has. A stage with none that does not floor the camera still gets `mugenversion = 1.1`.

### Fixed

- A byte order mark no longer hides the first section: four real stages had no name, author or version. A save keeps the mark.
- A line over 64 KiB no longer ends the reading without an error.
- Sections are named as Ikemen GO names them: `[Info ]` and `[ Info]` are not `[Info]`, a header ends at its first `]`, and `[BGCtrlDef<tab>name]` is not a group.
- An action number written twice is read, and edited, from its first block, as in Ikemen GO: it was the last one (six real stages, `XXNEZUMIXX` among them).
- An edit that makes a layer or a controller equal to the one next to it changes its own line only: the save read it as one removed and one added, and moved their comments (four real stages, GGXXS_A.D.2172 among them, repeat a layer with one sprite number changed).
- A file without an `[Info]` section does not floor the camera position of its layers, as in Ikemen GO.
- Players 3 to 8 start at the depth of player 1 or 2 when their `pNstartz` is absent (24 real stages).

## [0.40.0] - 2026-12-25

### Added

- A page opens a sprite sheet once and takes its sprites one at a time: `OpenKakutouStage.openSheet(sffBytes)` keeps the sheet and lists its sprites with how each is stored (`format`), `resolveSheetSprite(handle, group, image)` decodes one, `closeSheet(handle)` frees the sheet. `resolveSprites` and `loadSpriteSheet` take the whole file at each call and are unchanged.
- `OpenKakutouStage.sheetSpritePNG(handle, group, image)` hands over a sprite the sheet stores as a PNG (formats 10, 11 and 12) as a PNG file that decodes to the module's own pixels: an indexed one carries the sheet's palette in the place of its own, and the chunks that would change the colours are left out. A browser decodes it in native code and outside the page's thread, where the module's decoder took most of the time a stage took to open. It answers `png: null` for a sprite stored otherwise and for a PNG a browser might not decode alike (wrong checksum, 16 bits a channel, a size that is not the sheet's), to be decoded by `resolveSheetSprite`. The 392 PNG sprites of the 49 real sheets of the collection decode to the same pixels.

### Changed

- `resolveSprites` (and `resolveSheetSprite`) hands its pixels to the page as the bytes they are instead of one by one: decoding the 276 PCX sprites of a real version 1 sheet takes 1.57 s of CPU time in Node instead of 1.89 s.

## [0.39.0] - 2026-12-24

### Fixed

- A file with no `[Scaling]` reads `depthtoscreen`, `topscale` and `botscale` as 1, as Ikemen GO does (`camera.go:90`): it read 0, and an editor that carried the zeros wrote a stage that was black in the game. `DefaultScaling()` gives them, and a save writes `[Scaling]` only when it holds something else.

## [0.38.0] - 2026-12-24

### Fixed

- A stage scale written as 0 (`xscale = 0`, `yscale = 0`) is 0, as Ikemen GO reads it (it drew a black stage with no fighter in the real program), where an absent key is 1: `BGdef.XScaleZero` and `YScaleZero` say it was written as 0, the layers of such a stage are not drawn, and `DrawScale` returns 0. A stage with no `[StageInfo]` section reads its scale as 1 (it read 0), and a stage built in code is saved with `xscale = 1` and `yscale = 1`, not 0.

## [0.37.0] - 2026-12-24

### Fixed

- The layers floor the camera position as Ikemen GO does for a stage with no `ikemenversion` (or 0.x) and a `mugenversion` other than 1.0 and 1.1, or none (`BGdef.RoundPos`, `BGElement.RoundPos`; keys `roundpos` in [BGdef] and [BG x]): they stood 1 to 3 px off whenever the camera lay between two pixels. 19 of the 58 stages of the collection floor. A stage saved from memory writes `mugenversion = 1.1` when it does not floor, and a `roundpos` on the layers that differ from their stage.

## [0.36.0] - 2026-12-24

### Added
- A video background element (`type = video`) keeps its keys: `path`, `volume`, `scalemode`, `scalefilter` and `loop` (`BGElement.Video`, `BGVideo`), read and written back as Ikemen GO reads them (src/stage.go:236-307 @ 54d4148a) and saved on their own lines. `PlaceBGElements` places a video as a sprite of the video's size when the caller gives it, as Ikemen GO draws its frames (stage.go:774-801). None of the 431 background elements of the 58 stages of the real collection is a video (212 normal, 147 anim, 72 parallax).
- Go fuzz targets for each reader (`FuzzParse`, `FuzzParseBackground`, `FuzzParseDocument`, `FuzzSerializeDef`, and `FuzzDraw` for the module's JSON entry), a short run of each in CI, and the input that crashed one kept as a seed.

### Fixed
- A tile that would ask a caller for billions of copies (an endless tile of a 0.01 pixel step on a huge view) is capped at 4096 copies along an axis (`tileRange`).
- A number past what a float holds (a delta of 1e307 times a camera) is a placement that is not drawn, not an infinity the module's JSON cannot carry: the whole frame came back as an error (found by `FuzzDraw`).

## [0.35.1] - 2026-12-24

### Fixed
- A sprite number of exactly -1 shows nothing, as Ikemen GO nulls out only -1 (src/anim.go); any other negative group or image is read as the 16-bit number it wraps to (`SpriteRef.Wrapped`, used by `Resolve` and the placer). A frame written `-2,0` used to show nothing and now shows the sprite 65534,0 when the sheet has it.

## [0.35.0] - 2026-12-24

### Changed
- Saving a stage whose `[Begin Action N]` animation was edited changes the frame lines edited only: comments, `Clsn` lines and the other lines of the block are kept; a frame added or removed is one line; `Loopstart` moves with the loop point. docs/api.md says that the caller updates `ctrlID` lists when an element is removed.

## [0.34.1] - 2026-12-24

### Fixed
- Sprite sheets of version 1 are read as Ikemen GO reads them (sff v0.12.0): a sprite that links to another shows that one, with its palette, and not the sprite before it. No stage of a real collection changes.

## [0.34.0] - 2026-12-23

### Changed
- Saving an edited stage changes the lines of the edited keys only: the comments, `[Begin Action]` blocks, `[Music]` keys, `[Reflection]`, unknown keys and sections, key order, line ends, byte order mark and encoding of the original are kept. A key the file lacks is added at the end of its section, a section it lacks after the one before it; an element, a controller or a group added, removed or moved is one section added, removed or moved. Of the 58 stages of the real collection, 524 edits that rewrote the whole file (up to 1604 lines changed for one key) now change 3 lines at most.
- `SerializeDef` returns an error naming the field, instead of a text that loses an edit, when the saved text would not read back as the stage asked for (a `;` in a name, a stage `Parse` could not give).
- `name` and `author` are written between quotes without Go escapes, so a name with a quote or a non-UTF-8 byte reads back as written.

## [0.33.0] - 2026-12-23

### Changed
- Opening an SFF v1 sheet over 100 MB takes about 0.2 s in a browser instead of 4 to 6 s (sff v0.11.0). One image that cannot be decoded no longer refuses its whole sheet: the error comes when that sprite is shown.

## [0.32.0] - 2026-12-22

### Added
- A stage's shadow and reflection settings (`[Shadow]`, `[Reflection]`) are read with Ikemen GO's defaults, and saved: colour, intensity, size, fade, offset, window, shear and the others. All 58 stage files of the real collection have a shadow section, 55 a reflection one.

## [0.31.0] - 2026-12-22

### Added
- `ParseBackground` reads a background under any name, as a storyboard scene names its own; `BGCtrlSimulation.StateInto` fills a slice of the caller's.
- The stage files a stage names for its later rounds (`round2def` and the like, `roundloop`) are read and saved.

### Changed
- An unnamed `[BG]` section is a layer, as in Ikemen GO; it was skipped.

### Fixed
- The lines of every section are cut as Ikemen GO cuts them: a name ends at the first space, and a line with no `=` counts as an empty value.

## [0.30.0] - 2026-12-22

### Added
- The web build gives all a preview draws at a tick in one call: `setStageSprites` receives the sprite sheet's table once, then `drawStage` answers the layers in order, each with its sprite, its place and its blend. 1 to 2 ms on the two heaviest stages of the real collection, against 25 to 136 for the calls it replaces, on a loaded machine.

## [0.29.0] - 2026-12-22

### Added
- The web build can open a stage once and place its layers by tick and camera (`openStage`, `placeBGElementsOf`, `closeStage`): about ten times faster than sending the stage each time, or more.
- `BGCtrlSimulation` plays a stage's background controllers tick by tick, and says when an animation restarted (`AnimElapsed`).

### Changed
- `ResolveBGCtrlState` costs more the later the tick: keep a `BGCtrlSimulation` to show successive ticks.

### Fixed
- Background controllers follow Ikemen GO over time: `posadd` and `veladd` add on every tick they are active, a loop goes on from the state it reached instead of starting over, `velset` replaces the layer's own speed, a controller that names one axis leaves the other, and `looptime = 0` disables a group.
- Every call of the web build returns its error after an internal one, instead of nothing.

## [0.28.1] - 2026-12-22

### Fixed
- The sprites of an SFF v2 sheet that reuse another sprite's image are read (sff v0.10.4).

## [0.28.0] - 2026-12-22

### Added
- The library says where each layer is drawn for a camera, its zoom and a moment: `PlaceBGElements`, and `placeBGElements` in the web build, with the size, the repeats, the slope of a parallax layer and the clipping window, as Ikemen GO draws them. The 26 real stages without a 3D model come out in the same place as in Ikemen GO.
- `ResolveBGAnimFrame` gives a frame whole, with its offset and its flips.
- Read and saved: a stage's `hires`, a layer's `zoomdelta`, `velocity`, `sin.x`, `sin.y`, a parallax layer's `width`, and the offset and flips of an animated layer's frames.

### Changed
- A layer's own `velocity` and sine movement count in `ResolveBGCtrlState`.

### Fixed
- A single value in `tile` or `tilespacing` repeats the layer sideways only, as in Ikemen GO: the trees of Otherworldly Forest were repeated up the sky.

### Removed
- `ResolveParallaxPosition`, which nothing used and which ignored most of the rule: use `PlaceBGElement`.

## [0.27.0] - 2026-12-22

### Fixed
- The ground of a stage made of a 3D model is where Ikemen GO puts it, worked out from the model's place instead of the file's `zoffset`: on 31 of 32 real 3D stages the fighters stood too low, almost off the screen on ten of them. A consumer reads it in `ResolvedZOffset`, as before.
- A 3D stage that does not write its field of view, its near and far distances or its model's scale gets Ikemen GO's defaults instead of 0. `Stage.Written3D` tells what the file wrote, and saving adds no key that was absent.

## [0.26.0] - 2026-12-22

### Added
- A layer's transparency is read and saved: `trans`, `alpha` and `mask`, and the transparency of each frame of an animated layer. `ResolveBGBlend`, and `resolveBGBlends` in the web build, give the way the layer is blended at a given moment, as Ikemen GO does.

### Fixed
- `Version` names the released version again: it had stayed at 0.22.0.

## [0.25.0] - 2026-12-22

### Added
- The web build lists the sprites of a sheet (`loadSpriteSheet`), with the same result as the `sff` library's own web build, so an app that shows stages needs only this one.

## [0.24.0] - 2026-12-22

### Added
- Where the fighters start a round is read and saved: `p1startx`, `p1starty`, `p1facing` and the same for players 2 to 8, with `partnerspacing`, each with Ikemen GO's default when the stage does not write it.
- The rest of the camera's zoom settings are read and saved: `startzoom`, `zoomanchor`, `zoomindelay`, `zoominspeed`, `zoomoutspeed`, `boundhighzoomdelta`, `verticalfollowzoomdelta`, `tensionvel` and `autocenter`. `ResolveCameraZoom` gives the zoom settings Ikemen GO ends up with, `autozoom` included.

### Fixed
- A stage without a `[Camera]` section has a tension of 50, as in Ikemen GO, instead of 0.

## [0.23.0] - 2026-12-22

### Added
- The other settings Ikemen GO reads for the camera's height and the vertical drawing of a stage are read and saved: `tensionlow` and `tensionhigh`, `overdrawhigh` and `overdrawlow`, `cuthigh` and `cutlow`, `yscrollspeed`, `lowestcap`, `zboundtop` and `zboundbot`, `autozoom`; and for a layer `window`, `windowdelta`, and a parallax layer's `yscalestart` and `yscaledelta`. A setting whose absence means something to Ikemen GO (`tensionlow`, `cutlow`, `yscrollspeed`, `window`, `yscalestart`) says when it is absent.

### Fixed
- A setting written twice keeps its first value, and a section written twice is read once, as in Ikemen GO. Of 58 real stages, Church Beach changes: its zoom and its camera tension are now the ones Ikemen GO uses.

## [0.22.0] - 2026-12-22

### Added
- The two settings that make a stage's camera follow a jumping fighter up are read and saved: `verticalfollow` (how far it follows; a stage without it says so, and Ikemen GO then uses 0.2) and `floortension`. An edited stage used to lose both when it was saved.

## [0.21.4] - 2026-12-21

### Fixed
- Background controllers act on the same frames as in Ikemen GO: a `time` list with no end, or an empty end, acts for one frame at its start; the end frame is included; a controller whose end comes before its start, or whose start is negative, never acts; a controller's own loop replaces its group's. What a controller sets stays in place after its time window ends, for every controller type. The real stages of the local collections display as before.

## [0.21.3] - 2026-12-19

### Fixed
- Stages load when a number is followed by other text, such as the Japanese full-width spaces some Guilty Gear stages put after `zoffset`: every number is read as Ikemen GO reads it, keeping its leading part, so a value with no digits reads as 0 instead of stopping the stage from loading. Background controllers with an empty value now take effect with 0, as in Ikemen GO, and a saved stage never writes a number in scientific notation.

## [0.21.2] - 2026-12-15

### Fixed
- Saving an edited stage keeps background elements that have no sprite or no action as Ikemen GO reads them: an element with neither stays empty instead of gaining sprite 0,0, and an animated element given only a sprite keeps that sprite instead of gaining action 0, which made Ikemen GO refuse the stage when no action 0 exists. A sprite an editor chooses for such an element, 0,0 included, is written.

## [0.21.1] - 2026-12-14

### Fixed
- A background element whose section repeats a key now keeps the first value, as Ikemen GO does, so a layer written with `layerno = 0` then `layerno = 1` is drawn behind the fighters instead of in front; a repeated line with a malformed value, or a key given an empty value, no longer stops the stage from loading.

## [0.21.0] - 2026-12-14

### Added
- Background elements of type video and dummy are recognised, as well as elements with no usable type, which Ikemen GO keeps but never draws.

### Fixed
- A background element's type is now read from its first letter, as Ikemen GO does, so a stage written with `type = anime` or `type = anim0` is animated instead of showing a still image; an element with no type, or a type Ikemen GO does not know, is no longer drawn, and the keys Ikemen GO ignores for it no longer stop the stage from loading.

## [0.20.1] - 2026-12-14

### Fixed
- A background controller whose section repeats `ctrlID`, `type`, `time` or `looptime` now keeps the first value, as Ikemen GO does, so it targets the same elements and plays at the same time; editing such a key in a save changes the line that is read.

## [0.20.0] - 2026-12-13

### Added
- `BGElement.NoSprite` (`noSprite` in JSON) tells whether the element's section had no `spriteno`, so a save keeps a normal element that plays an action as Ikemen GO plays it.

### Fixed
- Saving a stage keeps the animation of a parallax or normal element that names one (`actionno` and its `[Begin Action]` block), instead of replacing it with a still sprite.
- Saving an unchanged Shift-JIS or Latin-1 stage from a web app writes it back byte for byte, instead of rewriting it and losing its comments.

## [0.19.0] - 2026-12-10

### Fixed
- A stage whose background controllers name several elements (`ctrlID = 7,8`) now loads instead of failing as a whole, and those controllers act on every element they name. `ctrlID` is read as Ikemen GO reads it, and saving keeps the file byte for byte.

### Changed
- **Breaking:** `BGCtrlDef.CtrlID`/`BGCtrl.CtrlID` (`ctrlId` in JSON) become `CtrlIDs []int` (`ctrlIds`), nil when absent or empty.
- `ResolveBGCtrlState` targets by list membership as Ikemen GO does: an empty list or `-1` targets every element, and an explicit `0` now targets only the elements without an `id` (it used to target all).

### Added
- `ResolveBGCtrlState` resolves `sinx` and `siny` controllers into `OffsetX`/`OffsetY`, as Ikemen GO plays them.

## [0.18.2] - 2026-11-22

### Fixed
- A background animation whose last frame has time -1 plays its timed frames once and then holds that last frame, as in Ikemen GO, instead of showing nothing.
- A `Loopstart` after an action's last frame no longer makes the animation invisible: it falls back to the earlier loop start, as Ikemen GO does.
- Clsn, Interpolate and other lines not starting with a digit inside `[Begin Action]` are skipped as Ikemen GO skips them, instead of failing the whole stage; `Loopstart:` is recognized.

## [0.18.1] - 2026-11-22

### Fixed
- Keys a stage omits take Ikemen GO's defaults instead of 0: `localcoord` 320,240, `zoomout` and `zoomin` 1, `leftbound`/`rightbound` -1000/1000, and a BG element's `delta` 1,1. A layer without `delta` now scrolls with the camera, and saving such a stage no longer writes `localcoord = 0,0`, `zoomout = 0` or `delta = 0,0` into it.

## [0.18.0] - 2026-11-21

### Added
- The `[Bound]` section's `screenleft` and `screenright` (the distance a character keeps from each screen edge, Ikemen GO stage.go:1340-1344) are read into `StageBoundaries.ScreenLeft` / `ScreenRight`, left unset (nil) when the file gives none, and written back.

## [0.17.0] - 2026-11-19

### Added

- Stages now expose the camera's tension and starting position, each background layer's starting scale, scale change and top/bottom horizontal scale, and the ground line resolved from the layer the stage links it to, with Ikemen GO's values when the stage file leaves them out. They are also returned by the web build and written back when a stage is saved.

## [0.16.0] - 2026-11-07

### Added

- A stage's animated-background controllers can now be played at any moment: for each background layer, the library tells whether it is shown or hidden, where it is offset and which animation it plays, following the loop and timing of both MUGEN and Ikemen GO stages, and the web build returns this for many moments and all layers in a single call. Background layers now keep the identifier written in the stage file, which is how controllers find their layers.

## [0.15.0] - 2026-11-07

### Added

- Animated-background controllers are now written back out when a stage is saved, so a newly created stage keeps them, and editing a controller in an existing stage changes only that controller's own lines while comments and the rest of the file stay as they were.

## [0.14.0] - 2026-11-06

### Added

- Stages now keep their animated-background controllers (the groups and timed effects such as showing or hiding a layer) instead of silently dropping them when a stage is read. Unknown controller types are kept as written, and saving an unmodified stage still reproduces the original file exactly.

## [0.13.0] - 2026-09-26

### Added

- Stages can now expose their background music file path, so consuming apps (starting with `mode-quick-versus`) can actually play a stage's music instead of it being silently dropped.

## [0.12.0] - 2026-09-04

### Added

- Stages that author their background art at a resolution other than the stage's own coordinate space, and rely on a horizontal/vertical scale-down factor to draw it correctly, now have that factor read and preserved instead of silently dropped — fixing background layers rendering hugely oversized (or undersized) and overflowing the visible area on affected stages.

## [0.11.1] - 2026-09-02

### Fixed

- Now uses the latest version of the underlying sprite sheet library, which fixes two real-file loading bugs: a sprite sheet's last sprite could fail to load entirely when it reused an earlier sprite's palette, and legitimate extreme-aspect-ratio sprites were rejected as implausibly large.

## [0.11.0] - 2026-09-02

### Added

- Consuming apps can now resolve a stage's background sprites into actual displayable pixels directly through the WASM build, for as many sprites as needed in a single call, with support for previewing an alternate color palette. A sprite that doesn't exist, or a corrupted sprite sheet, is reported with a clear error instead of breaking the preview.

### Fixed

- Loading is now validated against a large corpus of real MUGEN/Ikemen GO stage files, and three real-file loading bugs this uncovered are fixed: a background layer's tiling settings written as a single shorthand value, a stage's ground-level setting written with a decimal point, and a background animation frame with a blank timing value all now load correctly instead of being rejected.

## [0.10.0] - 2026-08-29

### Added

- Consuming apps can now resolve which frame an animated background element should currently show, for as many elements as needed in a single call, without reimplementing the frame-timing logic themselves.

## [0.9.0] - 2026-08-28

### Added

- Animated background elements now get their actual frame sequence read from the stage file, wherever in the file it's declared, instead of only carrying a reference nothing resolves. Saving a stage writes that frame data back out for every animated element that still uses it. A malformed frame line or animation block header shows a clear error naming the exact line instead of failing silently or corrupting the rest of the stage.

## [0.8.0] - 2026-08-26

### Added

- A stage's name and author (when the file sets them) are now read and kept when the file is loaded or saved.

## [0.7.0] - 2026-08-25

### Added

- A stage can now be loaded and saved from a web browser, without needing Go installed: a WebAssembly build of this library is published as a downloadable file on every release. Saving an unedited stage reproduces the original file exactly; saving an edited one writes out the changes.

## [0.6.0] - 2026-08-25

### Added

- Scrolling background layers now compute their real on-screen position from the camera's position and their configured scroll speed, giving parallax (depth) layers the correct offset as the camera moves. Animated background layers now resolve which sprite frame should currently be shown from elapsed time, including looping back once the sequence finishes, instead of only being able to show a single static image.

## [0.5.0] - 2026-08-23

### Added

- Stages can now use Ikemen GO's 3D model-based extension: a stage can reference a 3D model file with its own placement, scaling, and lighting settings, plus depth-based (Z-axis) camera perspective, character movement limits, and per-player starting positions. A stage that doesn't use any of this reads and writes exactly as before.

## [0.4.0] - 2026-08-20

### Added

- Stage background layers can now resolve their sprite reference to real pixel data from a loaded `.sff` sprite sheet, working with either the older or newer `.sff` file format transparently. A layer referencing a sprite missing from the sheet is reported with a clear error instead of silently showing nothing.

## [0.3.0] - 2026-08-19

### Added

- Stages can now be written back out as MUGEN/Ikemen GO `.def` text, ready for a `stage-editor` save: a fresh-write path producing valid, readable output equivalent to the original data, and a format-preserving path that reproduces an unmodified file's comments, section ordering, and unrecognized sections byte-for-byte instead of overwriting them.

## [0.2.0] - 2026-08-18

### Added

- MUGEN/Ikemen GO stage `.def` files can now be read into the stage data model: camera scroll limits, character movement limits, sprite sheet and coordinate-space settings, and every background layer (static, parallax, or animated), including Ikemen GO's tiling extension. Unrecognized sections and keys are tolerated rather than rejected, and a malformed file reports a clear, line-numbered error instead of crashing.

## [0.1.0] - 2026-08-09

### Added

- Defined the stage data model (`Stage`, `BGdef`, `BGElement`, `CameraBounds`, `StageBoundaries`) that will represent MUGEN/Ikemen GO stage backgrounds — layers, camera scroll limits, and character movement limits — once `.def` stage file reading is implemented

[Unreleased]: https://github.com/openkakutou/stage/compare/v0.44.0...HEAD
[0.44.0]: https://github.com/openkakutou/stage/compare/v0.43.0...v0.44.0
[0.43.0]: https://github.com/openkakutou/stage/compare/v0.42.0...v0.43.0
[0.42.0]: https://github.com/openkakutou/stage/compare/v0.41.0...v0.42.0
[0.41.0]: https://github.com/openkakutou/stage/compare/v0.40.0...v0.41.0
[0.40.0]: https://github.com/openkakutou/stage/compare/v0.39.0...v0.40.0
[0.39.0]: https://github.com/openkakutou/stage/compare/v0.38.0...v0.39.0
[0.38.0]: https://github.com/openkakutou/stage/compare/v0.37.0...v0.38.0
[0.37.0]: https://github.com/openkakutou/stage/compare/v0.36.0...v0.37.0
[0.36.0]: https://github.com/openkakutou/stage/compare/v0.35.1...v0.36.0
[0.35.1]: https://github.com/openkakutou/stage/compare/v0.35.0...v0.35.1
[0.35.0]: https://github.com/openkakutou/stage/compare/v0.34.1...v0.35.0
[0.34.1]: https://github.com/openkakutou/stage/compare/v0.34.0...v0.34.1
[0.34.0]: https://github.com/openkakutou/stage/compare/v0.33.0...v0.34.0
[0.33.0]: https://github.com/openkakutou/stage/compare/v0.32.0...v0.33.0
[0.32.0]: https://github.com/openkakutou/stage/compare/v0.31.0...v0.32.0
[0.31.0]: https://github.com/openkakutou/stage/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/openkakutou/stage/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/openkakutou/stage/compare/v0.28.1...v0.29.0
[0.28.1]: https://github.com/openkakutou/stage/compare/v0.28.0...v0.28.1
[0.28.0]: https://github.com/openkakutou/stage/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/openkakutou/stage/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/openkakutou/stage/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/openkakutou/stage/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/openkakutou/stage/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/openkakutou/stage/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/openkakutou/stage/compare/v0.21.4...v0.22.0
[0.21.4]: https://github.com/openkakutou/stage/compare/v0.21.3...v0.21.4
[0.21.3]: https://github.com/openkakutou/stage/compare/v0.21.2...v0.21.3
[0.21.2]: https://github.com/openkakutou/stage/compare/v0.21.1...v0.21.2
[0.21.1]: https://github.com/openkakutou/stage/compare/v0.21.0...v0.21.1
[0.21.0]: https://github.com/openkakutou/stage/compare/v0.20.1...v0.21.0
[0.20.1]: https://github.com/openkakutou/stage/compare/v0.20.0...v0.20.1
[0.20.0]: https://github.com/openkakutou/stage/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/openkakutou/stage/compare/v0.18.2...v0.19.0
[0.18.2]: https://github.com/openkakutou/stage/compare/v0.18.1...v0.18.2
[0.18.1]: https://github.com/openkakutou/stage/compare/v0.18.0...v0.18.1
[0.18.0]: https://github.com/openkakutou/stage/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/openkakutou/stage/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/openkakutou/stage/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/openkakutou/stage/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/openkakutou/stage/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/openkakutou/stage/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/openkakutou/stage/compare/v0.11.1...v0.12.0
[0.11.1]: https://github.com/openkakutou/stage/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/openkakutou/stage/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/openkakutou/stage/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/openkakutou/stage/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/openkakutou/stage/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/openkakutou/stage/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/openkakutou/stage/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/openkakutou/stage/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/openkakutou/stage/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/openkakutou/stage/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/openkakutou/stage/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/openkakutou/stage/releases/tag/v0.1.0
