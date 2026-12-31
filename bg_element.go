package stage

// BGElementType is a BG element's rendering behavior. Parse reads the .def
// "type" key by its first letter, as Ikemen GO does; the constants are the
// tokens a save writes.
type BGElementType string

const (
	// BGElementUntyped is the zero value: an element whose "type" key is
	// absent, empty or starts with an unknown letter. Ikemen GO keeps such an
	// element in the list at its defaults, reads none of its other keys and
	// draws nothing (src/stage.go:215-217, 231-232 @ 54d4148a). Parse resets
	// it to those defaults.
	BGElementUntyped BGElementType = ""
	// BGElementNormal is a static sprite background element (.def BG
	// element "type" = "normal").
	BGElementNormal BGElementType = "normal"
	// BGElementParallax is a background element that scales and scrolls
	// to simulate depth (.def BG element "type" = "parallax").
	BGElementParallax BGElementType = "parallax"
	// BGElementAnim is a background element driven by an .air animation
	// action rather than a single static sprite (.def BG element "type" =
	// "anim").
	BGElementAnim BGElementType = "anim"
	// BGElementVideo is a video background element (.def BG element "type"
	// = "video"). Ikemen GO reads neither its spriteno nor its actionno
	// (src/stage.go:310 @ 54d4148a).
	BGElementVideo BGElementType = "video"
	// BGElementDummy is a background element that draws nothing but keeps
	// its id and position for BGCtrl (.def BG element "type" = "dummy").
	// Ikemen GO reads neither its spriteno nor its actionno (src/stage.go:310
	// @ 54d4148a).
	BGElementDummy BGElementType = "dummy"
)

// readsSpriteAndAction reports whether Ikemen GO reads spriteno and actionno
// for an element of this type: only normal, parallax and anim do
// (src/stage.go:310 @ 54d4148a).
func (t BGElementType) readsSpriteAndAction() bool {
	return t == BGElementNormal || t == BGElementParallax || t == BGElementAnim
}

// SpriteRef identifies a sprite within the stage's sprite sheet by its
// (group, image) pair (.def BG element "spriteno").
type SpriteRef struct {
	Group int `json:"group"`
	Image int `json:"image"`
}

// BGElement is a single background element (a "[BG element_name]" section
// of a .def file): what to draw, where, on which layer, and how it scrolls
// and tiles.
type BGElement struct {
	// RoundPos is whether this element floors the camera position it scrolls
	// against: its own "roundpos" key, else the stage's BGdef.RoundPos
	// (stage.go:508-510, 637-649).
	RoundPos bool `json:"roundPos"`
	// roundPosKey is the element's own roundpos key, nil when absent.
	roundPosKey *bool
	// givenBlend is the blend a character gave the element during a match (GiveBlend), nil before.
	givenBlend *BGBlend
	// Name is this element's section name, e.g. the "floor" in a
	// "[BG floor]" header (.def "[BG <name>]" section header).
	Name string `json:"name"`
	// ID is this element's "id" key, the number BGCtrl controllers target
	// through their ctrlID; 0 when absent, which an explicit ctrlID 0 targets.
	ID int `json:"id"`
	// Type selects how this element is drawn and animated (.def BG
	// element "type").
	Type BGElementType `json:"type"`
	// Sprite identifies the static sprite shown by a normal or parallax
	// element, and by an anim element read with spriteno and no actionno
	// (.def BG element "spriteno"). It is zero, with NoSprite true, for a
	// dummy, video or untyped element, whose spriteno Ikemen GO does not read.
	Sprite SpriteRef `json:"sprite"`
	// NoSprite is true when no spriteno was read: the key is absent, or the
	// type (dummy, video, untyped) does not read it. Ikemen GO plays the
	// action of a normal element only when spriteno is absent
	// (src/stage.go:312-323 @ 54d4148a), so a save must not write one, and
	// an element with neither spriteno nor actionno draws nothing
	// (src/stage.go:310-338 @ 54d4148a). An editor that chooses a sprite for
	// an element read without one clears NoSprite (sprite 0,0 included) or
	// sets a non-zero Sprite; either makes a save write spriteno.
	NoSprite bool `json:"noSprite"`
	// ActionNumber is the .air animation action number this element plays
	// when Type is BGElementAnim (.def BG element "actionno"). Ikemen GO
	// also plays it for a parallax element, or a normal one without
	// spriteno (src/stage.go:312-316 @ 54d4148a). Parse leaves it 0 for a
	// dummy, video or untyped element, whose actionno Ikemen GO does not read.
	ActionNumber int `json:"actionNumber"`
	// NoAction is true when no actionno was read: the key is absent, or the
	// type (dummy, video, untyped) does not read it. It tells an anim
	// element given only a spriteno from one given actionno 0
	// (src/stage.go:310-338 @ 54d4148a). An editor that chooses an action
	// for an element read without one clears NoAction.
	NoAction bool `json:"noAction"`
	// LayerNo selects draw order relative to characters: 0 draws behind
	// characters, 1 draws in front of them (.def BG element "layerno").
	LayerNo int `json:"layerNo"`
	// StartX and StartY are this element's starting position, in the
	// stage's local coordinate units (.def BG element "start"), counted from
	// another element's with PositionLink.
	StartX float64 `json:"startX"`
	StartY float64 `json:"startY"`
	// PositionLink makes the element follow the nearest one before it that has
	// no PositionLink (.def BG element "positionlink", src/stage.go:341-353,
	// 1654-1664, 1749-1756 @ 54d4148a): its start is counted from that one's,
	// it scrolls by that one's delta, moves by that one's velocity unless it
	// writes its own, and takes that one's sine too. The fields here stay as
	// written; ResolveBGCtrlState, PlaceBGElement(s) and ResolvedZOffset apply
	// the link. DeltaX and DeltaY are then not used.
	PositionLink bool `json:"positionLink"`
	// DeltaX and DeltaY are the scroll ratio applied per unit of camera
	// movement: 1,1 scrolls at the same speed as the camera, values below
	// 1 scroll slower to simulate distance (a parallax "delta"). Values
	// are fractional (.def BG element "delta").
	DeltaX float64 `json:"deltaX"`
	DeltaY float64 `json:"deltaY"`
	// TileX and TileY control tiling of the element's sprite on each
	// axis: 0 disables tiling on that axis, 1 tiles infinitely, and any
	// value above 1 repeats the tile that many times (.def BG element
	// "tile").
	TileX int `json:"tileX"`
	TileY int `json:"tileY"`
	// TileSpacingX and TileSpacingY are the pixel gap between repeated
	// tiles on each axis, used only when tiling is enabled (.def BG
	// element "tilespacing").
	TileSpacingX int `json:"tileSpacingX"`
	TileSpacingY int `json:"tileSpacingY"`
	// ScaleStartX and ScaleStartY are the element's draw scale (.def BG
	// element "scalestart", stage.go:354); Parse defaults them to 1
	// (stage.go:181).
	ScaleStartX float64 `json:"scaleStartX"`
	ScaleStartY float64 `json:"scaleStartY"`
	// ScaleDeltaX and ScaleDeltaY change the scale per unit of camera
	// movement (.def BG element "scaledelta", stage.go:355); 0 when absent.
	ScaleDeltaX float64 `json:"scaleDeltaX"`
	ScaleDeltaY float64 `json:"scaleDeltaY"`
	// XScaleTop and XScaleBottom are a parallax element's horizontal scale
	// at its top and bottom edges (.def BG element "xscale", Ikemen GO's
	// rasterx, stage.go:445); Parse defaults them to 1 (stage.go:179).
	// Ikemen GO reads them only for a parallax element without "width".
	XScaleTop    float64 `json:"xScaleTop"`
	XScaleBottom float64 `json:"xScaleBottom"`
	// YScaleStart is a parallax element's vertical scale reference (.def BG
	// element "yscalestart", stage.go:447). nil when the key is absent:
	// Ikemen GO then uses DefaultYScaleStart (stage.go:181), so a consumer
	// reads "nil means DefaultYScaleStart", never "nil means 0". Ikemen GO
	// draws the element at a vertical scale of 100 / (YScaleStart +
	// YScaleDelta * camera height), camera height being the camera's y less a
	// positive boundhigh scaled by the element's delta (stage.go:653-667).
	// Read for a parallax element only.
	YScaleStart *float64 `json:"yScaleStart"`
	// YScaleDelta changes a parallax element's vertical scale per unit of
	// camera height (.def BG element "yscaledelta", stage.go:448); 0 when
	// absent. Read for a parallax element only, next to YScaleStart.
	YScaleDelta float64 `json:"yScaleDelta"`
	// WidthTop and WidthBottom are a parallax element's width in stage units
	// at its top and bottom edges (.def BG element "width", stage.go:442). 0
	// when absent: the sprite's own width is then scaled by XScaleTop and
	// XScaleBottom. Read for a parallax element only.
	WidthTop    int `json:"widthTop"`
	WidthBottom int `json:"widthBottom"`
	// ZoomDelta is how much of the camera's zoom the element follows, per
	// axis (.def BG element "zoomdelta", stage.go:373-378): 1 follows it as
	// the camera does, 0 not at all. nil when the key is absent, which Ikemen
	// GO reads as 1,1 (stage.go:177), not as the element's delta. A missing
	// second value repeats the first.
	ZoomDelta *[2]float64 `json:"zoomDelta"`
	// VelocityX and VelocityY are the element's own starting velocity, in
	// stage units per tick (.def BG element "velocity", stage.go:503): the
	// element moves by it every tick, as a "velset" controller would move it.
	VelocityX float64 `json:"velocityX"`
	VelocityY float64 `json:"velocityY"`
	// SinX and SinY are the element's own sine movement on each axis (.def BG
	// element "sin.x" and "sin.y", stage.go:504-526). nil when the key is
	// absent.
	SinX *BGSine `json:"sinX"`
	SinY *BGSine `json:"sinY"`
	// Window is the rectangle (x1, y1, x2, y2, inclusive, in the stage's
	// localcoord units) the element is clipped to (.def BG element "window",
	// stage.go:471-472). nil when absent or given fewer than four values, which
	// Ikemen GO ignores: the element is then not clipped.
	Window *[4]int `json:"window"`
	// MaskWindow is the same rectangle as Window with x counted from the middle
	// of the view and x2 and y2 left out (.def BG element "maskwindow", src/
	// stage.go:473-476, 703-716 @ 54d4148a). It takes the place of Window when
	// both are written; nil when absent or given fewer than four values.
	MaskWindow *[4]int `json:"maskWindow"`
	// WindowDeltaX and WindowDeltaY move the window with the camera (.def BG
	// element "windowdelta", stage.go:477); 0 when absent.
	WindowDeltaX float64 `json:"windowDeltaX"`
	WindowDeltaY float64 `json:"windowDeltaY"`
	// Trans is the "trans" word as written (.def BG element "trans", read by
	// Ikemen GO as add, add1, addalpha, sub, subadd, none or default, in any
	// case, stage.go:381-421). nil when the key is absent. Use ResolveBGBlend
	// for the factors in effect.
	Trans *string `json:"trans"`
	// Alpha is the "alpha" key as written, unclamped, a missing second part
	// replaced by the trans word's default (.def BG element "alpha"). nil when
	// the key is absent. Ikemen GO reads it only after add, add1, addalpha and
	// sub (stage.go:425-433); ResolveBGBlend gives the factors in effect.
	Alpha *[2]int `json:"alpha"`
	// Mask is the "mask" key as written (.def BG element "mask"); nil when
	// absent. Ikemen GO reads it for a layer that draws a single sprite only:
	// non-zero makes palette index 0 transparent (stage.go:331-337).
	Mask *int `json:"mask"`
	// Video is the keys of a video element ("type = video"), nil when the
	// element is not one or writes none of them. Ikemen GO reads them for a
	// video element only (src/stage.go:236-307 @ 54d4148a).
	Video *BGVideo `json:"video"`
}

// BGVideo is the keys Ikemen GO reads for a background element of type video,
// each as written (src/stage.go:236-307 @ 54d4148a). A nil pointer or an empty
// path is a key that is absent. Ikemen GO plays a video only when there is a
// path, looked up in the stage's folder, "data/" and "video/"; it draws the
// video's frames in place of a sprite, with the element's other keys placing
// them.
type BGVideo struct {
	// Path is the "path" key: the video file.
	Path string `json:"path"`
	// Volume is the "volume" key, 100 when absent (stage.go:248-251).
	Volume *int `json:"volume"`
	// ScaleMode is the "scalemode" key, lower case in Ikemen GO's table:
	// none, stretch, fit, fitwidth, fitheight or zoomfill (stage.go:253-271);
	// anything else makes Ikemen GO refuse the stage.
	ScaleMode *string `json:"scaleMode"`
	// ScaleFilter is the "scalefilter" key: fastbilinear, bilinear, bicubic,
	// experimental, neighbor, area, bicublin, gauss, sinc, lanczos or spline
	// (stage.go:273-298); anything else makes Ikemen GO refuse the stage.
	ScaleFilter *string `json:"scaleFilter"`
	// Loop is the "loop" key read as a boolean (stage.go:300-301).
	Loop *bool `json:"loop"`
}

// BGSine is a sine movement: the element is moved by Radius times the sine of
// a angle that goes round once every LoopTime ticks, from Phase degrees
// (.def BG element "sin.x" and "sin.y" = radius, looptime, phase). A LoopTime
// of 0 or less gives no movement.
type BGSine struct {
	Radius   float64 `json:"radius"`
	LoopTime int     `json:"loopTime"`
	Phase    float64 `json:"phase"`
}

// DefaultYScaleStart is the vertical scale reference Ikemen GO gives a
// parallax element without a "yscalestart" key (stage.go:181 @ 54d4148a).
const DefaultYScaleStart = 100.0
