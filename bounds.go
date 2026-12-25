package stage

// CameraBounds is the box the camera's own position is clamped to as it
// scrolls: it constrains the camera, not characters. See StageBoundaries
// for the distinct, character-facing concept (.def [Camera] section).
//
// This deliberately models only the four scroll-clamp edges, not the
// camera's zoom range — zoom belongs to BGdef (.def [Camera]
// "zoomout"/"zoomin"), a separate stage-level setting rather than a bound
// on position.
type CameraBounds struct {
	// Left and Right are the minimum and maximum x-position the camera can
	// scroll to. Left is conventionally negative (.def [Camera]
	// "boundleft"/"boundright").
	Left  int `json:"left"`
	Right int `json:"right"`
	// High and Low are the minimum and maximum y-position the camera can
	// scroll to. High is conventionally negative or zero (.def [Camera]
	// "boundhigh"/"boundlow").
	High int `json:"high"`
	Low  int `json:"low"`
}

// StageBoundaries is the x-range (and, for a model-based stage, z-range)
// characters are allowed to move within: it constrains characters, not the
// camera. See CameraBounds for the distinct, camera-facing concept (.def
// [PlayerInfo] section).
//
// No vertical (top/bottom, y-axis) movement bound is modeled: mainline
// MUGEN/Ikemen GO defines none — see
// .vibe/decisions/001-stage-boundaries-model-left-right-only.md. TopBound
// and BottomBound below are Ikemen GO's later, distinct z-axis (depth)
// extension for model-based stages, per that decision's own 2026-08-09
// update.
type StageBoundaries struct {
	// Left and Right are the minimum and maximum x-position a character
	// may move to (.def [PlayerInfo] "leftbound"/"rightbound").
	Left  int `json:"left"`
	Right int `json:"right"`
	// TopBound and BottomBound are the minimum and maximum z-position
	// (depth) a character may move to on a model-based stage (.def
	// [PlayerInfo] "topbound"/"botbound"), Ikemen GO's 3D stage extension.
	// Zero-valued (unused) for a traditional 2D stage. Named TopBound/
	// BottomBound rather than bare Top/Bottom to stay clearly distinct from
	// Scaling's TopZ/BottomZ, a different concept (perspective-scaling
	// anchor points, not a movement clamp) sourced from a different .def
	// section.
	TopBound    float64 `json:"topBound"`
	BottomBound float64 `json:"bottomBound"`
	// ScreenLeft and ScreenRight are the distances a character keeps from
	// the left and right screen edges (.def [Bound] "screenleft" /
	// "screenright", Ikemen GO stage.go:1340-1344); nil when the file gives
	// none, the engine's default (15 at a 320-wide localcoord) then applies.
	ScreenLeft  *int `json:"screenLeft,omitempty"`
	ScreenRight *int `json:"screenRight,omitempty"`
}

// PlayerStartZ holds each of up to 8 players' starting position on the
// depth (Z) axis (.def [PlayerInfo] "p1startz".."p8startz"), Ikemen GO's 3D
// stage extension. Unlike StageBoundaries, which is one pair of clamps
// shared by every character, this is a genuinely per-player value — kept as
// its own type rather than folded into StageBoundaries for that reason,
// even though both are sourced from the same [PlayerInfo] section.
//
// Parse gives the depth in effect: 0 for players 1 and 2 without a key, and
// theirs for the others of their side, when the file has a [PlayerInfo] section.
type PlayerStartZ struct {
	P1 int `json:"p1"`
	P2 int `json:"p2"`
	P3 int `json:"p3"`
	P4 int `json:"p4"`
	P5 int `json:"p5"`
	P6 int `json:"p6"`
	P7 int `json:"p7"`
	P8 int `json:"p8"`
}

// fields lists the eight fields, player 1 first.
func (p *PlayerStartZ) fields() [8]*int {
	return [8]*int{&p.P1, &p.P2, &p.P3, &p.P4, &p.P5, &p.P6, &p.P7, &p.P8}
}

// defaultOf is the depth player i (from 0) starts at without a key: 0 for
// players 1 and 2, theirs for the others of their side (src/stage.go:1350-1356
// @ 54d4148a).
func (p PlayerStartZ) defaultOf(i int) int {
	if i < 2 {
		return 0
	}
	return *p.fields()[i%2]
}

// PlayerStart is one fighter's start of a round, in the stage's localcoord
// units: .def [PlayerInfo] "pNstartx", "pNstarty" and "pNfacing"
// (stage.go:1358-1364 @ 54d4148a).
type PlayerStart struct {
	X int `json:"x"`
	Y int `json:"y"`
	// Facing is 1 to face right and -1 to face left. Ikemen GO gives players
	// 1 and 2 no default, so it is 0 when their key is absent
	// (stage.go:1083, 1351-1356); players 3 to 8 default to 1 on the left
	// side and -1 on the right.
	Facing int `json:"facing"`
}

// PlayerStarts is [PlayerInfo]'s start positions, with Ikemen GO's defaults
// applied, so a consumer reads the position in effect (stage.go:1161-1174,
// 1310-1319, 1348-1365 @ 54d4148a). Players are indexed from 0: 0 and 1 are
// the first player of each side, 2 and 3 their partners, and so on up to the
// eighth. Ikemen GO also reads p9 to p12, which are attached characters, and
// this library does not.
//
// The defaults, each overridden by its key:
//   - players 1 and 2 start at x -70 and 70, scaled by the localcoord width
//     over 320 when it is not 320, and at y 0;
//   - PartnerSpacing is 25, scaled the same way;
//   - players 3 and up start PartnerSpacing further out than the player two
//     places before them, at the y of player 1 or 2, facing by side - but
//     only when the file has a [PlayerInfo] section: without one they stay
//     at 0, 0 and 0.
//
// A written value is never scaled.
type PlayerStarts struct {
	PartnerSpacing int            `json:"partnerSpacing"`
	Players        [8]PlayerStart `json:"players"`
}
