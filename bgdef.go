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
	// ResolvedZOffset is the ground line Ikemen GO actually uses: ZOffset
	// plus int(start y * YScale) of the first BG element whose ID equals
	// ZOffsetLink (stage.go:1749-1761), or ZOffset when there is no link
	// or no such element. Computed by Parse; Serialize ignores it.
	ResolvedZOffset int `json:"resolvedZOffset"`
	// CameraStartX and CameraStartY are the camera's starting position
	// (.def [Camera] "startx"/"starty"), 0 when absent (stage.go:1374).
	CameraStartX int `json:"cameraStartX"`
	CameraStartY int `json:"cameraStartY"`
	// Tension is the distance from the screen edge at which a player
	// pushes the camera (.def [Camera] "tension", stage.go:1384). Parse
	// defaults it to Ikemen GO's 50 (camera.go:85) when a "[Camera]"
	// section omits it.
	Tension int `json:"tension"`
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
	// (.def [Camera] "near"/"far"/"fov"/"yshift"). Zero-valued (unused) for
	// a traditional 2D stage.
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
}

// DefaultVerticalFollow is the vertical follow Ikemen GO applies when a stage
// has no "verticalfollow" key (camera.go:81 @ 54d4148a).
const DefaultVerticalFollow = 0.2
