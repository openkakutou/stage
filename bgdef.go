package stage

// BGdef holds stage-level settings that apply to the whole stage rather
// than to any single BG element: which sprite sheet the stage's elements
// draw from, the coordinate space element positions are expressed in, the
// ground level, and the camera's zoom range.
//
// BGdef is distinct from CameraBounds: BGdef.ZoomOut/ZoomIn are the
// camera's scale range, while CameraBounds is the box the camera's
// position (not its zoom) is clamped to.
type BGdef struct {
	// SpriteFile is the path to this stage's sprite sheet (.sff) file
	// (.def [BGDef] "spr").
	SpriteFile string `json:"spriteFile"`
	// ClearColor is the colour the game fills the view with before it draws the
	// stage (.def [BGDef] "bgclearcolor", "r,g,b", src/stage.go:1508, src/
	// system.go:3706-3727 @ 54d4148a), black when absent. Each channel is the
	// low byte of the number written, as Ikemen GO draws it. DebugBG and a
	// fighter's NoBG flag have the last word.
	ClearColor RGB `json:"clearColor"`
	// DebugBG makes that colour magenta (255,0,255) whatever ClearColor is
	// (.def [BGDef] "debugbg", src/system.go:3713-3714 @ 54d4148a).
	DebugBG bool `json:"debugBG"`
	// LocalCoordWidth and LocalCoordHeight define the coordinate space BG
	// element positions and this stage's other pixel-based fields are
	// expressed in (.def [StageInfo] "localcoord", stored as two ints
	// rather than one width,height pair for direct field access).
	LocalCoordWidth  int `json:"localCoordWidth"`
	LocalCoordHeight int `json:"localCoordHeight"`
	// ZOffset is the ground level's vertical distance from the top of the
	// stage's local coordinate space, in pixels (.def [StageInfo]
	// "zoffset").
	ZOffset int `json:"zOffset"`
	// ZOffsetLink is the BG element id the ground line follows (.def
	// [StageInfo] "zoffsetlink"); nil when absent (Ikemen GO's -1,
	// stage.go:1151). ZOffset keeps the value as written.
	ZOffsetLink *int `json:"zOffsetLink"`
	// ResolvedZOffset is the ground line Ikemen GO actually uses. For a
	// stage with a model file and a "[Model]" section it is worked out from
	// the model's place and ignores ZOffset (stage.go:1526-1527); otherwise
	// it starts from ZOffset. A link then adds int(start y * YScale) of the
	// first BG element whose ID equals ZOffsetLink (stage.go:1749-1761); with
	// no link or no such element nothing is added. Computed by Parse;
	// Serialize ignores it.
	ResolvedZOffset int `json:"resolvedZOffset"`
	// CameraStartX and CameraStartY are the camera's starting position
	// (.def [Camera] "startx"/"starty"), 0 when absent (stage.go:1374).
	CameraStartX int `json:"cameraStartX"`
	CameraStartY int `json:"cameraStartY"`
	// Tension is the distance from the screen edge at which a player
	// pushes the camera (.def [Camera] "tension", stage.go:1384). Parse
	// defaults it to Ikemen GO's 50 (camera.go:85) whenever the key is
	// absent, with or without a "[Camera]" section, so a Tension of 0 is a
	// written 0: no tension, as Ikemen GO reads it (camera.go:361, which
	// also reads a negative value as 0). In the stage's localcoord units.
	Tension int `json:"tension"`
	// TensionVel is the speed at which the camera follows the fighters
	// pushing it sideways (.def [Camera] "tensionvel", stage.go:1386). nil
	// when absent: Ikemen GO then uses 1 (camera.go:86). Its camera clamps
	// the value to 0-20 (camera.go:167).
	TensionVel *float64 `json:"tensionVel"`
	// AutoCenter makes the camera keep the fighters centred (.def [Camera]
	// "autocenter", stage.go:1397, camera.go:365); false when absent.
	AutoCenter bool `json:"autoCenter"`
	// StartZoom is the zoom the camera starts at (.def [Camera] "startzoom",
	// stage.go:1392, camera.go:203). nil when absent: Ikemen GO then uses 1
	// (camera.go:88), whatever AutoZoom says.
	StartZoom *float64 `json:"startZoom"`
	// ZoomAnchorBottom is whether the zoom keeps the bottom of the screen
	// fixed (.def [Camera] "zoomanchor" with the value "bottom", compared
	// case-insensitively, stage.go:1412-1415). nil when the key is absent,
	// which matters: AutoZoom then makes it true (stage.go:1430-1432). A key
	// written with any other value is a non-nil false.
	ZoomAnchorBottom *bool `json:"zoomAnchorBottom"`
	// ZoomInDelay, ZoomInSpeed, ZoomOutSpeed and BoundHighZoomDelta are the
	// zoom timing keys (.def [Camera] "zoomindelay", "zoominspeed",
	// "zoomoutspeed", "boundhighzoomdelta", stage.go:1438-1441). nil when
	// absent: Ikemen GO then uses 0, 1, 1 and 0 (camera.go:87-93), or 25,
	// 0.4, 0.4 and 1 when AutoZoom is on (stage.go:1433-1436). ResolveCameraZoom
	// gives the value in effect.
	ZoomInDelay        *float64 `json:"zoomInDelay"`
	ZoomInSpeed        *float64 `json:"zoomInSpeed"`
	ZoomOutSpeed       *float64 `json:"zoomOutSpeed"`
	BoundHighZoomDelta *float64 `json:"boundHighZoomDelta"`
	// VerticalFollowZoomDelta adds to the vertical follow as the zoom grows
	// (.def [Camera] "verticalfollowzoomdelta", stage.go:1400, camera.go:482);
	// 0 when absent, a negative value reading as 0.
	VerticalFollowZoomDelta float64 `json:"verticalFollowZoomDelta"`
	// VerticalFollow is how far the camera follows a fighter up (.def
	// [Camera] "verticalfollow", stage.go:1382). nil when the key is absent,
	// with or without a "[Camera]" section: Ikemen GO then uses
	// DefaultVerticalFollow (camera.go:81), so a consumer reads
	// "nil means DefaultVerticalFollow", never "nil means 0". A non-nil
	// value is the one written, 0 included (no follow). Serialize writes
	// the key only when it is non-nil.
	VerticalFollow *float64 `json:"verticalFollow"`
	// FloorTension is the vertical offset added to the highest fighter
	// before VerticalFollow applies (.def [Camera] "floortension",
	// stage.go:1383), 0 when absent (Ikemen GO's zero value). Serialize
	// writes the key only when it is non-zero.
	FloorTension int `json:"floorTension"`
	// TensionLow is the distance from the bottom of the screen at which the
	// camera starts to zoom out (.def [Camera] "tensionlow", stage.go:1442).
	// nil when the key is absent. Its presence, not its value, switches
	// Ikemen GO to the other way of following height, which ignores
	// VerticalFollow and FloorTension (stage.go:1442-1445, camera.go:413,
	// 477-543); a written 0 is non-nil and switches it too. A negative
	// VerticalFollow switches it as well (camera.go:169-171). In the stage's
	// localcoord units, as every camera number here.
	TensionLow *int `json:"tensionLow"`
	// TensionHigh is the matching distance from the top (.def [Camera]
	// "tensionhigh", stage.go:1444), 0 when absent. Ikemen GO reads it only
	// when "tensionlow" is also written, wherever each stands in the section,
	// so a consumer ignores it while TensionLow is nil.
	TensionHigh int `json:"tensionHigh"`
	// OverdrawHigh and OverdrawLow are the pixels (localcoord units) that
	// stage layers may be drawn beyond the top and bottom of the screen
	// (.def [Camera] "overdrawhigh"/"overdrawlow", stage.go:1388-1389), 0
	// when absent. A negative value reads as 0 (stage.go:2201-2202).
	OverdrawHigh int `json:"overdrawHigh"`
	OverdrawLow  int `json:"overdrawLow"`
	// CutHigh and CutLow share how much of a stage taller than the screen is
	// cropped at the top and at the bottom (.def [Camera] "cuthigh"/"cutlow",
	// stage.go:1390-1391, camera.go:145-160). CutHigh is 0 when absent.
	// CutLow is nil when absent: Ikemen GO then computes it from the stage,
	// as localcoord height - zoffset - 5% of the localcoord height
	// (camera.go:145-147), so a consumer reads "nil means computed", never
	// "nil means 0"; a written 0 is non-nil.
	CutHigh int  `json:"cutHigh"`
	CutLow  *int `json:"cutLow"`
	// YScrollSpeed damps the camera's vertical movement (.def [Camera]
	// "yscrollspeed", stage.go:1399). nil when the key is absent, with or
	// without a "[Camera]" section: Ikemen GO then uses DefaultYScrollSpeed
	// (camera.go:92). A value below 0 or from 1 up has no damping
	// (camera.go:704).
	YScrollSpeed *float64 `json:"yScrollSpeed"`
	// LowestCap keeps the camera's lowest point from rising above what
	// BGdef's boundhigh allows (.def [Camera] "lowestcap", stage.go:1401,
	// camera.go:357); false when absent.
	LowestCap bool `json:"lowestCap"`
	// ZBoundTop and ZBoundBot bound the camera's depth offset
	// (.def [Camera] "zboundtop"/"zboundbot", stage.go:1380-1381,
	// camera.go:473-474), 0 when absent.
	ZBoundTop int `json:"zBoundTop"`
	ZBoundBot int `json:"zBoundBot"`
	// AutoZoom turns on Ikemen GO's automatic zoom range and zoom speeds
	// (.def [Camera] "autozoom", stage.go:1417-1437); false when absent.
	// The zoom fields keep what the file wrote; ResolveCameraZoom applies
	// the autozoom values.
	AutoZoom bool `json:"autoZoom"`
	// ZoomOut is the camera's maximum zoom-out scale factor, e.g. 0.75
	// means the camera can shrink the view to 75% (.def [Camera]
	// "zoomout").
	ZoomOut float64 `json:"zoomOut"`
	// ZoomIn is the camera's maximum zoom-in scale factor, e.g. 1.5 means
	// the camera can enlarge the view to 150% (.def [Camera] "zoomin").
	ZoomIn float64 `json:"zoomIn"`
	// ModelFile is the path to this stage's 3D model file (.gltf/.glb),
	// Ikemen GO's 3D stage extension (.def [BGDef] "model"). Empty for a
	// traditional 2D sprite-based stage, mirroring how SpriteFile is the
	// analogous reference for a 2D stage's sprite sheet.
	ModelFile string `json:"modelFile"`
	// Near, Far, FOV, and YShift are 3D-only camera settings applied when
	// rendering a model-based stage, alongside the existing ZoomOut/ZoomIn
	// (.def [Camera] "near"/"far"/"fov"/"yshift"). For a model stage Parse
	// gives the value in effect: the one written, else Ikemen GO's
	// DefaultNear, DefaultFar and DefaultFOV (YShift 0); Stage.Written3D
	// tells which were written. Zero-valued (unused) for a traditional 2D
	// stage.
	Near   float64 `json:"near"`
	Far    float64 `json:"far"`
	FOV    float64 `json:"fov"`
	YShift float64 `json:"yShift"`
	// XScale and YScale are the horizontal and vertical factors applied
	// when drawing this stage's 2D BG element sprites (.def [StageInfo]
	// "xscale"/"yscale"), letting a stage author sprite art at a
	// resolution other than LocalCoordWidth/LocalCoordHeight and scale it
	// down (or up) at draw time — e.g. hi-res art authored at roughly 3x
	// LocalCoordWidth/Height with xscale/yscale around 0.35. Parse
	// defaults both to 1 (no scaling) when a "[StageInfo]" section is
	// present but omits these keys, matching MUGEN/Ikemen GO's own
	// default; the Go zero value (0) is only ever observed on a BGdef
	// built directly rather than through Parse.
	XScale float64 `json:"xScale"`
	YScale float64 `json:"yScale"`
	// XScaleWritten and YScaleWritten are whether the key was written, for a
	// hires stage only (Parse leaves them false for any other): Ikemen GO
	// doubles a written scale for a hires stage, and not an absent one
	// (src/stage.go:1296-1307 @ 54d4148a). An editor that sets XScale or
	// YScale of a hires stage sets the flag with it; Serialize omits the key of
	// a hires stage while it is false, so that a save does not double the
	// scale.
	XScaleWritten bool `json:"xScaleWritten"`
	YScaleWritten bool `json:"yScaleWritten"`
	// XScaleZero and YScaleZero are whether the key was written as 0: Ikemen GO
	// reads a written 0 as 0 and draws nothing (src/stage.go:1296-1307 @ 54d4148a;
	// run on a stage made with `xscale = 0`: black, no fighter), where an absent
	// key is 1. XScale 0 with the flag false is a BGdef built in code, read as 1.
	XScaleZero bool `json:"xScaleZero"`
	YScaleZero bool `json:"yScaleZero"`
	// Hires is [StageInfo] "hires" (stage.go:1291): the art is drawn at half
	// its size, and a written XScale and YScale count twice. See DrawScale.
	Hires bool `json:"hires"`
	// AutoTurn is whether the fighters turn to face each other by themselves,
	// and ResetBG whether the backgrounds start again with each round (.def
	// [StageInfo] "autoturn", "resetbg", v1.0.0, stage.go:1127-1128). nil when
	// absent, which is true for Ikemen GO.
	AutoTurn *bool `json:"autoTurn"`
	ResetBG  *bool `json:"resetBG"`
	// RoundPos is whether the stage's layers floor the camera position, as Ikemen
	// GO does for a stage of an old MUGEN version (stage.go:1233-1237): no
	// ikemenversion (or 0.x) and a mugenversion other than 1.0 and 1.1, unless
	// [BGdef] roundpos says otherwise (stage.go:1509); a file without an [Info]
	// section does not floor. An element's own
	// roundpos key has the last word (BGElement.RoundPos).
	RoundPos bool `json:"roundPos"`
}

// DrawScale is the horizontal and vertical factor Ikemen GO draws the stage's
// art at: XScale and YScale, each doubled for a hires stage when written
// (src/stage.go:1296-1307 @ 54d4148a). A BGdef built in code without them
// reads as 1; one written as 0 is 0.
func (b BGdef) DrawScale() (x, y float64) {
	x, y = b.XScale, b.YScale
	if x == 0 && !b.XScaleZero {
		x = 1
	}
	if y == 0 && !b.YScaleZero {
		y = 1
	}
	if b.Hires && b.XScaleWritten {
		x *= 2
	}
	if b.Hires && b.YScaleWritten {
		y *= 2
	}
	return x, y
}

// Ikemen GO's defaults for a model stage's absent keys (camera.go:91 and
// model.go:422 @ 54d4148a).
const (
	DefaultFOV        = 40.0
	DefaultNear       = 0.1
	DefaultFar        = 10000.0
	DefaultModelScale = 1.0
)

// DefaultVerticalFollow is the vertical follow Ikemen GO applies when a stage
// has no "verticalfollow" key (camera.go:81 @ 54d4148a).
const DefaultVerticalFollow = 0.2

// DefaultYScrollSpeed is the vertical scroll speed Ikemen GO applies when a
// stage has no "yscrollspeed" key (camera.go:92 @ 54d4148a).
const DefaultYScrollSpeed = 1.0
