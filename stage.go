package stage

// Stage is a MUGEN/Ikemen GO stage (background): its name/author, BGdef
// settings, BG elements/layers, camera bounds, and stage boundaries — the
// read-path pure-data model for a stage .def file's content.
//
// This is the read-path surface — the stable vocabulary a library consumer
// (viewer, editor) works with. It carries no .def parsing, file I/O, or
// write-only (format-preservation) logic; per CLAUDE.md's read/write
// separation constraint, that lives elsewhere so importing this data model
// alone never pulls in write-only dependencies. No parser populates it yet
// (see backlog item 002).
//
// A zero-value Stage is valid and usable: Elements is nil (ranges over it
// safely) and every nested settings/bounds type is itself zero-value-safe.
type Stage struct {
	// Name is the stage's display name (.def [Info] "name"). Empty when
	// the source .def has no [Info] section, or omits the key.
	Name string `json:"name"`
	// DisplayName is the name the stage select shows in the place of Name (.def
	// [Info] "displayname"), "" when the source omits it or leaves it empty.
	DisplayName string `json:"displayName"`
	// MugenVersion and IkemenVersion are the .def [Info] "mugenversion" and
	// "ikemenversion" as written, "" when absent. Versions reads them as Ikemen
	// GO does.
	MugenVersion  string `json:"mugenVersion"`
	IkemenVersion string `json:"ikemenVersion"`
	// Author is the stage's author/creator (.def [Info] "author"). Empty
	// when the source .def has no [Info] section, or omits the key.
	Author string `json:"author"`
	// RoundDefs are the stage files this stage names for the rounds of a match
	// (.def [Info] "round<N>def", as Ikemen GO reads them: see RoundDef), in
	// file order. Nil when it names none.
	RoundDefs []RoundDef `json:"roundDefs"`
	// RoundLoop is whether the rounds take the stage files in turn, whatever
	// their number (.def [Info] "roundloop"); false when absent.
	RoundLoop bool `json:"roundLoop"`
	// MusicFile is the path to this stage's background music file
	// (typically .mp3/.ogg), relative to the stage's own folder, the same
	// convention BGdef.SpriteFile uses for the sprite sheet reference
	// (.def [Music] "bgmusic"). Empty when the source .def has no [Music]
	// section, omits the key, or leaves it blank.
	MusicFile string `json:"musicFile"`
	// BGdef holds this stage's stage-level settings (sprite sheet,
	// coordinate space, ground level, camera zoom range).
	BGdef BGdef `json:"bgDef"`
	// Constants are the numbers of "[Constants]" by their lower-case key, which
	// a character reads with StageConst (v1.0.0, stage.go:1157-1162). Nil when
	// there are none.
	Constants map[string]float64 `json:"constants"`
	// Elements are this stage's BG elements/layers, in .def file order.
	Elements []BGElement `json:"elements"`
	// Animations holds every "[Begin Action N]" block this stage's .def
	// declared, keyed by action number -- resolve a BGElementAnim's
	// ActionNumber against this map (then ResolveAnimationFrame) to find
	// its currently-visible sprite. Nil when the stage declares no such
	// blocks, mirroring Elements's own nil-when-empty convention. A
	// "[Begin Action N]" block can appear anywhere in the file, not
	// necessarily next to the element(s) that reference it.
	Animations map[int]BGAnimation `json:"animations"`
	// BGCtrlDefs holds every "[BGCtrlDef <name>]" group of the .def, each with
	// the "[BGCtrl <n>]" blocks following it, in file order. Nil when the
	// stage declares none. Read-only: Serialize does not write it back.
	BGCtrlDefs []BGCtrlDef `json:"bgCtrlDefs"`
	// CameraBounds is the box the camera's own position is clamped to.
	CameraBounds CameraBounds `json:"cameraBounds"`
	// StageBoundaries is the x-range (and, for a model-based stage,
	// z-range) characters are allowed to move within, distinct from
	// CameraBounds.
	StageBoundaries StageBoundaries `json:"stageBoundaries"`
	// Model is this stage's 3D model placement/lighting settings, Ikemen
	// GO's 3D stage extension. Zero-valued (unused) unless BGdef.ModelFile
	// names a model file.
	Model Model `json:"model"`
	// Written3D records which of the 3D keys the source wrote, since
	// BGdef.Near/Far/FOV/YShift and Model's offset and scale hold the value
	// in effect (Ikemen GO's default when absent). Serialize writes a key
	// only when it was written or its value differs from the default.
	Written3D Written3DKeys `json:"written3D"`
	// Scaling is this stage's perspective-scaling settings as written.
	// ResolveScaling gives the ones in effect: Ikemen GO ignores the section of
	// a MUGEN 1.0 or 1.1 stage.
	Scaling Scaling `json:"scaling"`
	// PlayerStartZ holds each player's starting depth (Z) position on a
	// model-based stage. Zero-valued (unused) unless BGdef.ModelFile names
	// a model file.
	PlayerStartZ PlayerStartZ `json:"playerStartZ"`
	// PlayerStarts holds where the fighters start a round and how they face
	// (.def [PlayerInfo] "partnerspacing", "p1startx" and the like).
	PlayerStarts PlayerStarts `json:"playerStarts"`
	// Shadow is what "[Shadow]" says of the fighters' shadows, Ikemen GO's
	// defaults when the section or a key is absent.
	Shadow FighterImage `json:"shadow"`
	// Reflection is what "[Reflection]" says of the fighters' reflections,
	// Ikemen GO's defaults when the section or a key is absent: with the
	// default intensity of 0 there is none.
	Reflection Reflection `json:"reflection"`
}

// RoundDef is one "round<N>def" key of a stage's "[Info]" section: the stage
// file Ikemen GO loads for round N. It reads the key in the main stage only
// and refuses the stage when a file cannot be loaded (src/stage.go:1264-1281
// @ 54d4148a); the file is looked for next to the main stage file, then from
// the content's root, then in its "data/" folder (SearchFile, src/common.go:
// 646-757 @ 54d4148a), which is not done here.
type RoundDef struct {
	// Round is the number in the key, "round02def" being 2.
	Round int `json:"round"`
	// File is the value, its surrounding quotes removed, as written.
	File string `json:"file"`
}
