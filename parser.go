package stage

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// actionHeaderPattern matches a "[Begin Action N]" line and captures the
// action number -- same shape character/air's own actionHeaderPattern
// uses, since the underlying file syntax is identical (this repo cannot
// depend on character, so the pattern is duplicated rather than shared).
var actionHeaderPattern = regexp.MustCompile(`(?i)^\[\s*begin\s+action\s+(-?\d+)\s*\]`)

// actionHeaderAttemptPattern recognizes any bracket line that starts with
// the "begin" keyword, whether or not it goes on to match
// actionHeaderPattern -- used to tell a malformed "[Begin Action N]"
// header apart from a genuinely unrelated bracket section.
var actionHeaderAttemptPattern = regexp.MustCompile(`(?i)^\[\s*begin(\s|\]|$)`)

// Parse reads MUGEN/Ikemen GO stage .def text from r and returns the Stage
// it describes.
//
// Only sections this data model has a place for are recognized:
// "[Info]" (Stage.Name/Author), "[Music]" (Stage.MusicFile, backlog item
// 013), "[BGDef]" (BGdef.SpriteFile plus, for a model-based stage, its
// ModelFile), "[StageInfo]" (BGdef's local coordinate space, ground level,
// and 2D BG element draw-time scale factor — xscale/yscale default to 1
// when the section is present but omits them), "[Camera]" (CameraBounds
// plus BGdef's zoom range and, for a model-based stage, its Near/Far/FOV/
// YShift), "[PlayerInfo]" (StageBoundaries, plus its z-axis extension and
// PlayerStartZ for a model-based stage), "[Bound]" (the screen margins in
// StageBoundaries), "[Model]" and "[Scaling]"
// (Ikemen GO's 3D stage extension, see the roadmap's .vibe/decisions/014),
// one "[BG <name>]" section per background element (matched
// case-insensitively), and one "[Begin Action N]" section per animated BG
// element's frame sequence (Stage.Animations, keyed by action number,
// resolved independently of element order -- see .vibe/decisions/006 and
// item 009), one "[BGCtrlDef <name>]" section per background controller
// group plus the "[BGCtrl <n>]" blocks following it (Stage.BGCtrlDefs,
// matched case-insensitively, read-only; a "[BGCtrl]" before any
// "[BGCtrlDef]" is ignored), "[Shadow]" and "[Reflection]" (Stage.Shadow and
// Stage.Reflection, with Ikemen GO's defaults whether or not the sections
// exist). Any other section carries nothing this model represents, so
// its lines are skipped without validation, the same way def.Parse/
// cns.Parse in the character repo skip unrecognized sections rather than
// aborting the read. Within a recognized section, an unrecognized key is
// likewise ignored (e.g. "[Music]"'s own "bgvolume" key, which this model
// has no field for), and a content line that isn't a valid "key = value"
// pair is ignored rather than erroring — real MUGEN/Ikemen engines
// tolerate both. Comment lines (';', whole-line or trailing) are stripped
// before parsing, and values may optionally be wrapped in double quotes,
// which are removed.
//
// A BG element's "type" is read by the first letter of its value, as Ikemen
// GO does. A section whose type is absent, empty or starts with another
// letter yields an untyped element (Type ""), reset to its defaults since
// Ikemen GO reads none of its other keys.
//
// An empty input returns a zero-value Stage and a nil error. A malformed
// section header (missing closing bracket) still returns a descriptive
// error naming the offending line, as does a reader that fails outright, a
// frame line with fewer than 5 fields, or a "[Model]" offset or scale that
// isn't a triple of numbers. Every other number is read as Ikemen GO's Atoi
// and Atof read it (see atoi and atof), so it never fails the parse.
func Parse(r io.Reader) (Stage, error) {
	return parseBackground(r, stageBackgroundName)
}

// stageBackgroundName is the name a stage file gives its background: its
// sections are [BGDef], [BG <name>], [BGCtrlDef <name>] and [BGCtrl <n>].
const stageBackgroundName = "bg"

// ParseBackground reads the background called name from .def text, as Parse
// reads a stage's, whose name is "BG": Ikemen GO reads a background under any
// name (loadBGDef, src/bgdef.go:46-150 @ 54d4148a), so a storyboard scene's
// "bg.name = intro" has its sections "[IntroDef]", "[Intro <name>]" (or a bare
// "[Intro]"), "[IntroCtrlDef <name>]" and "[IntroCtrl <n>]". The name is
// matched case-insensitively. Every other section and "[Begin Action N]" are
// read as Parse reads them, and a section of another background name ("[BG
// ...]" when name is "intro") is left out. An empty name is an error.
func ParseBackground(r io.Reader, name string) (Stage, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return Stage{}, fmt.Errorf("stage: empty background name")
	}
	return parseBackground(r, name)
}

// parseBackground is Parse for the background called background, lower case.
func parseBackground(r io.Reader, background string) (Stage, error) {
	scanner := bufio.NewScanner(r)

	var stage Stage
	// Ikemen GO's newCamera (camera.go:79, 88) and newStage
	// (stage.go:1147-1148) defaults, whether or not the section exists.
	stage.BGdef.LocalCoordWidth, stage.BGdef.LocalCoordHeight = 320, 240
	stage.BGdef.ZoomOut, stage.BGdef.ZoomIn = 1, 1
	stage.StageBoundaries.Left, stage.StageBoundaries.Right = -1000, 1000
	// Ikemen GO's default tension (camera.go:85) and player starts
	// (stage.go:1161-1174), also whether or not their section exists.
	stage.BGdef.Tension = 50
	stage.PlayerStarts.PartnerSpacing = defaultPartnerSpacing
	stage.PlayerStarts.Players[0].X, stage.PlayerStarts.Players[1].X = -70, 70
	stage.Shadow = defaultShadow()
	stage.Reflection = defaultReflection()
	// Ikemen GO reads an absent xscale/yscale as 1 (stage.go:1299-1307), with a
	// [StageInfo] section or without one; a key written below overrides it.
	stage.BGdef.XScale, stage.BGdef.YScale = 1, 1
	// Ikemen GO's z-axis scaling when [Scaling] or a key of it is absent
	// (camera.go:90 @ 54d4148a): depthtoscreen 1, topscale 1, botscale 1.
	stage.Scaling = DefaultScaling()
	var startKeys playerStartKeys
	var mugenVersion, ikemenVersion string
	var bgdefRoundPos *bool
	var elements []BGElement
	var current *BGElement
	// currentKeys buffers the first occurrence of each of the current
	// element's keys, other than the type, until the section ends (the type
	// line may follow them); currentSeen records the keys met so far.
	var currentKeys []bgKeyLine
	currentSeen := map[string]bool{}
	var currentSection string
	var currentAnimation *BGAnimation
	var currentActionNumber int
	var currentCtrlDef *BGCtrlDef
	var currentCtrl *BGCtrl
	// ctrlKeysSeen holds the typed keys met in the current [BGCtrlDef] or
	// [BGCtrl] section, where the first occurrence of a key wins.
	ctrlKeysSeen := map[string]bool{}
	bgdefSection := background + "def"
	// seenSections holds the names of the sections met so far that are not
	// BG, BGCtrlDef, BGCtrl or action sections, and keysSeen the keys met in
	// the current one: Ikemen GO reads only the first section of a name
	// (src/stage.go:1206-1214 @ 54d4148a) and the first line of a key
	// (src/common.go:1085-1088 @ 54d4148a).
	seenSections := map[string]bool{}
	keysSeen := map[string]bool{}

	flushCurrent := func() {
		if current == nil {
			return
		}
		applyBGElementKeys(current, currentKeys)
		elements = append(elements, *current)
		current = nil
		currentKeys = nil
	}
	// loopStartAtLastFrame is the loop start in effect when the current
	// action's last frame was read (Ikemen GO's ols, anim.go:383).
	loopStartAtLastFrame := 0
	flushCurrentAnimation := func() {
		if currentAnimation != nil {
			if currentAnimation.LoopStart >= len(currentAnimation.Frames) {
				currentAnimation.LoopStart = loopStartAtLastFrame
			}
			if stage.Animations == nil {
				stage.Animations = make(map[int]BGAnimation)
			}
			stage.Animations[currentActionNumber] = *currentAnimation
			currentAnimation = nil
		}
	}

	flushCurrentCtrl := func() {
		if currentCtrl != nil && currentCtrlDef != nil {
			currentCtrlDef.Controllers = append(currentCtrlDef.Controllers, *currentCtrl)
		}
		currentCtrl = nil
	}
	flushCurrentCtrlDef := func() {
		flushCurrentCtrl()
		if currentCtrlDef != nil {
			stage.BGCtrlDefs = append(stage.BGCtrlDefs, *currentCtrlDef)
			currentCtrlDef = nil
		}
	}

	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := stripStageComment(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return Stage{}, fmt.Errorf("stage: line %d: malformed section header %q", lineNumber, line)
			}
			flushCurrent()
			flushCurrentAnimation()
			flushCurrentCtrl()

			raw := strings.TrimSpace(line[1 : len(line)-1])
			if name, ok := bgElementName(raw, background); ok {
				el := newBGElement(name)
				current = &el
				currentSeen = map[string]bool{}
				currentSection = "bg"
				continue
			}
			if kind, name, ok := bgCtrlHeader(raw, background); ok {
				currentSection = kind
				ctrlKeysSeen = map[string]bool{}
				if kind == sectionBGCtrlDef {
					flushCurrentCtrlDef()
					currentCtrlDef = &BGCtrlDef{Name: name}
				} else if currentCtrlDef != nil {
					currentCtrl = &BGCtrl{}
				}
				continue
			}
			if m := actionHeaderPattern.FindStringSubmatch(line); m != nil {
				currentAnimation = &BGAnimation{}
				loopStartAtLastFrame = 0
				currentActionNumber = atoi(m[1])
				currentSection = "beginaction"
				continue
			}
			if actionHeaderAttemptPattern.MatchString(line) {
				return Stage{}, fmt.Errorf("stage: line %d: malformed action header %q", lineNumber, line)
			}
			currentSection = strings.ToLower(raw)
			if currentSection == "bg" || currentSection == sectionBGCtrlDef || currentSection == sectionBGCtrl {
				// A section named as one of the background's kinds above, for
				// another background name, is no part of this one.
				currentSection = ""
			}
			keysSeen = map[string]bool{}
			if seenSections[currentSection] {
				// A later section of the same name is never read, so its
				// keys do not even reset the section's defaults below.
				currentSection = ""
				continue
			}
			seenSections[currentSection] = true
			continue
		}

		if currentSection == "beginaction" {
			if currentAnimation == nil {
				continue
			}
			// Ikemen GO matches loopstart as a prefix (anim.go:395) and
			// skips any other line not starting with a digit or '-'
			// (ReadAnimFrame, anim.go:47-49): Clsn, Interpolate.
			if strings.HasPrefix(strings.ToLower(line), "loopstart") {
				currentAnimation.LoopStart = len(currentAnimation.Frames)
				continue
			}
			if !startsAsFrameLine(line) {
				continue
			}
			frame, err := parseBGAnimFrameLine(line)
			if err != nil {
				return Stage{}, fmt.Errorf("stage: line %d: %w", lineNumber, err)
			}
			loopStartAtLastFrame = currentAnimation.LoopStart
			currentAnimation.Frames = append(currentAnimation.Frames, frame)
			continue
		}

		if currentSection == "bg" {
			if current != nil {
				bufferBGElementLine(current, &currentKeys, currentSeen, line)
			}
			continue
		}

		key, value, ok := parseStageKeyValueLine(line)
		if !ok {
			// A content line inside a recognized section that isn't a valid
			// key=value pair (a decorative separator, a truncated leftover
			// key) is ignored, the same tolerance def.Parse/cns.Parse apply.
			continue
		}

		// The BGCtrlDef and BGCtrl sections apply the rule themselves, to
		// their typed keys only: they keep the other keys in order.
		isCtrlSection := currentSection == sectionBGCtrlDef || currentSection == sectionBGCtrl
		if !isCtrlSection && !isFirstOccurrence(keysSeen, strings.ToLower(key)) {
			continue
		}

		switch currentSection {
		case "info":
			switch strings.ToLower(key) {
			case "name":
				stage.Name = value
			case "author":
				stage.Author = value
			case "roundloop":
				readBool(value, &stage.RoundLoop)
			case "mugenversion":
				mugenVersion = value
			case "ikemenversion":
				ikemenVersion = value
			default:
				round, isRoundDef := roundDefNumber(strings.ToLower(key))
				if isRoundDef {
					stage.RoundDefs = append(stage.RoundDefs, RoundDef{Round: round, File: unquoteRoundDef(value)})
				}
			}
		case "music":
			if strings.EqualFold(key, "bgmusic") {
				stage.MusicFile = value
			}
		case bgdefSection:
			switch {
			case strings.EqualFold(key, "spr"):
				stage.BGdef.SpriteFile = value
			case strings.EqualFold(key, "model"):
				stage.BGdef.ModelFile = value
			case strings.EqualFold(key, "roundpos"):
				var on bool
				readBool(value, &on)
				bgdefRoundPos = &on
			}
		case "stageinfo":
			switch {
			case strings.EqualFold(key, "localcoord"):
				readIntsForStage(value, &stage.BGdef.LocalCoordWidth, &stage.BGdef.LocalCoordHeight)
			case strings.EqualFold(key, "zoffset"):
				readInts(value, &stage.BGdef.ZOffset)
			case strings.EqualFold(key, "zoffsetlink"):
				readOptionalInt(value, &stage.BGdef.ZOffsetLink)
			case strings.EqualFold(key, "hires"):
				readBool(value, &stage.BGdef.Hires)
			case strings.EqualFold(key, "xscale"):
				readFloats(value, &stage.BGdef.XScale)
				stage.BGdef.XScaleWritten = true
				stage.BGdef.XScaleZero = stage.BGdef.XScale == 0
			case strings.EqualFold(key, "yscale"):
				readFloats(value, &stage.BGdef.YScale)
				stage.BGdef.YScaleWritten = true
				stage.BGdef.YScaleZero = stage.BGdef.YScale == 0
			}
		case "camera":
			parseCameraKey(&stage, key, value)
		case "playerinfo":
			parsePlayerInfoKey(&stage, &startKeys, key, value)
		case "bound":
			parseBoundKey(&stage, key, value)
		case sectionBGCtrlDef:
			if currentCtrlDef == nil {
				continue
			}
			parseBGCtrlDefKey(currentCtrlDef, ctrlKeysSeen, key, value)
		case sectionBGCtrl:
			if currentCtrl == nil {
				continue
			}
			parseBGCtrlKey(currentCtrl, ctrlKeysSeen, key, value)
		case "model":
			if err := parseModelKey(&stage, key, value, lineNumber); err != nil {
				return Stage{}, err
			}
		case "scaling":
			parseScalingKey(&stage.Scaling, key, value)
		case "shadow":
			parseFighterImageKey(&stage.Shadow, key, value)
		case "reflection":
			parseReflectionKey(&stage.Reflection, key, value)
		}
		// Any other, unrecognized section carries nothing this model
		// represents; its key=value lines are ignored.
	}

	flushCurrent()
	flushCurrentAnimation()
	flushCurrentCtrlDef()

	if err := scanner.Err(); err != nil {
		return Stage{}, fmt.Errorf("stage: reading stage definition source: %w", err)
	}

	applyPlayerStartDefaults(&stage, startKeys, seenSections["playerinfo"])
	stage.Elements = elements
	stage.Written3D.ModelSection = seenSections["model"]
	applyModelDefaults(&stage)
	if !stage.BGdef.Hires {
		stage.BGdef.XScaleWritten, stage.BGdef.YScaleWritten = false, false
	}
	stage.BGdef.ResolvedZOffset = resolveZOffset(stage)
	stage.BGdef.RoundPos = oldMugenStage(mugenVersion, ikemenVersion)
	if bgdefRoundPos != nil {
		stage.BGdef.RoundPos = *bgdefRoundPos
	}
	for i := range stage.Elements {
		el := &stage.Elements[i]
		el.RoundPos = stage.BGdef.RoundPos
		if el.roundPosKey != nil {
			el.RoundPos = *el.roundPosKey
		}
	}

	return stage, nil
}

// newBGElement returns an element at Ikemen GO's newBackGround defaults
// (src/stage.go:176-181 @ 54d4148a).
func newBGElement(name string) BGElement {
	return BGElement{Name: name, NoSprite: true, NoAction: true, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1}
}

// bgKeyLine is a key=value line of a "[BG <name>]" section, buffered until
// the section ends.
type bgKeyLine struct {
	key, value string
}

// splitStageLine splits a section line, of any section, as Ikemen GO's
// IniSection.Parse does (src/common.go:1076-1084 @ 54d4148a): the name runs
// up to the first '=', space or tab and must be non-empty; the value is what
// follows the first '=', trimmed, and empty when the line has no '='.
func splitStageLine(line string) (name, value string, ok bool) {
	end := strings.IndexAny(line, "= \t")
	if end <= 0 {
		return "", "", false
	}
	eq := strings.IndexByte(line, '=')
	if eq >= 0 {
		value = strings.TrimSpace(line[eq+1:])
	}
	return line[:end], value, true
}

// bufferBGElementLine reads one line of el's section. Only the first
// occurrence of a key counts (src/common.go:1085-1088 @ 54d4148a), even when
// its value is empty, so a later duplicate is neither read nor validated. The
// type is set at once, from its raw value, quotes included (src/stage.go:218
// @ 54d4148a); any other key is buffered in keys until the section ends.
func bufferBGElementLine(el *BGElement, keys *[]bgKeyLine, seen map[string]bool, line string) {
	name, value, ok := splitStageLine(line)
	if !ok {
		return
	}
	lower := strings.ToLower(name)
	if !isFirstOccurrence(seen, lower) {
		return
	}
	if lower == "type" {
		el.Type = bgElementTypeFromValue(value)
		return
	}
	*keys = append(*keys, bgKeyLine{name, unquoteStage(value)})
}

// applyBGElementKeys applies the buffered keys Ikemen GO reads for el's type,
// skipping an empty one (src/common.go:1102-1105, 1150-1153, 1190-1193 @
// 54d4148a): none for an untyped element (src/stage.go:215-217, 231-232 @
// 54d4148a), all but spriteno and actionno for a dummy or video one
// (src/stage.go:310 @ 54d4148a).
func applyBGElementKeys(el *BGElement, keys []bgKeyLine) {
	if el.Type == BGElementUntyped {
		return
	}
	alpha := ""
	for _, k := range keys {
		if strings.TrimSpace(k.value) == "" {
			continue
		}
		if strings.EqualFold(k.key, "alpha") {
			alpha = k.value
			continue
		}
		isSpriteOrAction := strings.EqualFold(k.key, "spriteno") || strings.EqualFold(k.key, "actionno")
		if isSpriteOrAction && !el.Type.readsSpriteAndAction() {
			continue
		}
		parseBGElementKey(el, k.key, k.value)
	}
	if alpha != "" {
		readBGElementAlpha(el, alpha)
	}
}

// readBGElementAlpha reads an "alpha" value once "trans" is known: Ikemen GO
// starts from the trans word's factors, so a missing part keeps that default
// (src/stage.go:425-433 @ 54d4148a).
func readBGElementAlpha(el *BGElement, value string) {
	word := ""
	if el.Trans != nil {
		word = *el.Trans
	}
	alpha := [2]int{255, layerBlendOf(word).dst}
	readIntsForStage(value, &alpha[0], &alpha[1])
	el.Alpha = &alpha
}

// bgElementName reports whether raw (a section header's trimmed inner text,
// e.g. "BG floor") names an element section of the background called
// background (lower case), returning the element's name with the keyword's
// original casing and surrounding whitespace stripped. The keyword match is
// case-insensitive; the name itself keeps whatever casing the file used. A
// header that is the keyword alone ("[BG]") is an element with no name, as
// Ikemen GO reads it (src/stage.go:1190-1197, src/bgdef.go:55-64 @ 54d4148a).
func bgElementName(raw, background string) (name string, ok bool) {
	if strings.EqualFold(raw, background) {
		return "", true
	}
	n := len(background)
	if len(raw) <= n || !strings.EqualFold(raw[:n], background) {
		return "", false
	}
	if raw[n] != ' ' && raw[n] != '\t' {
		return "", false
	}
	return strings.TrimSpace(raw[n+1:]), true
}

// roundDefNumber reports whether lower is a "round<N>def" key, as Ikemen GO's
// "^round[0-9]+def$" (src/stage.go:1266 @ 54d4148a), and reads N with atoi.
func roundDefNumber(lower string) (round int, ok bool) {
	digits, found := strings.CutPrefix(lower, "round")
	if !found {
		return 0, false
	}
	digits, found = strings.CutSuffix(digits, "def")
	if !found || digits == "" {
		return 0, false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, false
		}
	}
	return atoi(digits), true
}

// unquoteRoundDef removes the matching pair of single quotes LoadFile accepts
// around a path, after the double quotes Parse already removed
// (src/common.go:758-766 @ 54d4148a).
func unquoteRoundDef(value string) string {
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return value[1 : len(value)-1]
	}
	return value
}

// parseCameraKey applies a single "[Camera]" section key=value pair to
// stage's CameraBounds and BGdef.ZoomOut/ZoomIn fields. Ikemen GO reads each
// with ReadI32 or ReadF32 (src/stage.go:1374-1403 @ 54d4148a).
func parseCameraKey(stage *Stage, key, value string) {
	switch {
	case strings.EqualFold(key, "boundleft"):
		readInts(value, &stage.CameraBounds.Left)
	case strings.EqualFold(key, "boundright"):
		readInts(value, &stage.CameraBounds.Right)
	case strings.EqualFold(key, "boundhigh"):
		readInts(value, &stage.CameraBounds.High)
	case strings.EqualFold(key, "boundlow"):
		readInts(value, &stage.CameraBounds.Low)
	case strings.EqualFold(key, "startx"):
		readInts(value, &stage.BGdef.CameraStartX)
	case strings.EqualFold(key, "starty"):
		readInts(value, &stage.BGdef.CameraStartY)
	case strings.EqualFold(key, "tension"):
		readInts(value, &stage.BGdef.Tension)
	case strings.EqualFold(key, "verticalfollow"):
		readOptionalFloat(value, &stage.BGdef.VerticalFollow)
	case strings.EqualFold(key, "floortension"):
		readInts(value, &stage.BGdef.FloorTension)
	case strings.EqualFold(key, "tensionlow"):
		readPresentInt(value, &stage.BGdef.TensionLow)
	case strings.EqualFold(key, "tensionhigh"):
		readInts(value, &stage.BGdef.TensionHigh)
	case strings.EqualFold(key, "overdrawhigh"):
		readInts(value, &stage.BGdef.OverdrawHigh)
	case strings.EqualFold(key, "overdrawlow"):
		readInts(value, &stage.BGdef.OverdrawLow)
	case strings.EqualFold(key, "cuthigh"):
		readInts(value, &stage.BGdef.CutHigh)
	case strings.EqualFold(key, "cutlow"):
		readOptionalInt(value, &stage.BGdef.CutLow)
	case strings.EqualFold(key, "yscrollspeed"):
		readOptionalFloat(value, &stage.BGdef.YScrollSpeed)
	case strings.EqualFold(key, "lowestcap"):
		readBool(value, &stage.BGdef.LowestCap)
	case strings.EqualFold(key, "zboundtop"):
		readInts(value, &stage.BGdef.ZBoundTop)
	case strings.EqualFold(key, "zboundbot"):
		readInts(value, &stage.BGdef.ZBoundBot)
	case strings.EqualFold(key, "autozoom"):
		readBool(value, &stage.BGdef.AutoZoom)
	case strings.EqualFold(key, "startzoom"):
		readOptionalFloat(value, &stage.BGdef.StartZoom)
	case strings.EqualFold(key, "zoomanchor"):
		anchor := strings.EqualFold(strings.TrimSpace(value), "bottom")
		stage.BGdef.ZoomAnchorBottom = &anchor
	case strings.EqualFold(key, "zoomindelay"):
		readOptionalFloat(value, &stage.BGdef.ZoomInDelay)
	case strings.EqualFold(key, "zoominspeed"):
		readOptionalFloat(value, &stage.BGdef.ZoomInSpeed)
	case strings.EqualFold(key, "zoomoutspeed"):
		readOptionalFloat(value, &stage.BGdef.ZoomOutSpeed)
	case strings.EqualFold(key, "boundhighzoomdelta"):
		readOptionalFloat(value, &stage.BGdef.BoundHighZoomDelta)
	case strings.EqualFold(key, "verticalfollowzoomdelta"):
		readFloats(value, &stage.BGdef.VerticalFollowZoomDelta)
	case strings.EqualFold(key, "tensionvel"):
		readOptionalFloat(value, &stage.BGdef.TensionVel)
	case strings.EqualFold(key, "autocenter"):
		readBool(value, &stage.BGdef.AutoCenter)
	case strings.EqualFold(key, "zoomout"):
		readFloats(value, &stage.BGdef.ZoomOut)
	case strings.EqualFold(key, "zoomin"):
		readFloats(value, &stage.BGdef.ZoomIn)
	case strings.EqualFold(key, "near"):
		stage.Written3D.Near = true
		readFloats(value, &stage.BGdef.Near)
	case strings.EqualFold(key, "far"):
		stage.Written3D.Far = true
		readFloats(value, &stage.BGdef.Far)
	case strings.EqualFold(key, "fov"):
		stage.Written3D.FOV = true
		readFloats(value, &stage.BGdef.FOV)
	case strings.EqualFold(key, "yshift"):
		stage.Written3D.YShift = true
		readFloats(value, &stage.BGdef.YShift)
	}
}

// parseBoundKey applies a "[Bound]" section key=value pair: the screen
// margins (ReadI32, Ikemen GO stage.go:1342-1343 @ 54d4148a).
func parseBoundKey(stage *Stage, key, value string) {
	switch {
	case strings.EqualFold(key, "screenleft"):
		readOptionalInt(value, &stage.StageBoundaries.ScreenLeft)
	case strings.EqualFold(key, "screenright"):
		readOptionalInt(value, &stage.StageBoundaries.ScreenRight)
	}
}

// parsePlayerInfoKey applies a single "[PlayerInfo]" section key=value pair
// to stage's StageBoundaries, PlayerStarts and PlayerStartZ fields, recording
// in written which start keys the file gives. Ikemen GO reads the
// four bounds as floats (ReadF32, src/stage.go:1366-1369 @ 54d4148a) and the
// start z values as integers (ReadI32, stage.go:1362); the integer bounds
// here keep the float's whole part.
func parsePlayerInfoKey(stage *Stage, written *playerStartKeys, key, value string) {
	switch {
	case strings.EqualFold(key, "partnerspacing"):
		readPlayerStart(value, &stage.PlayerStarts.PartnerSpacing, &written.spacing)
	case strings.EqualFold(key, "leftbound"):
		readFloatAsInt(value, &stage.StageBoundaries.Left)
	case strings.EqualFold(key, "rightbound"):
		readFloatAsInt(value, &stage.StageBoundaries.Right)
	case strings.EqualFold(key, "topbound"):
		readFloats(value, &stage.StageBoundaries.TopBound)
	case strings.EqualFold(key, "botbound"):
		readFloats(value, &stage.StageBoundaries.BottomBound)
	default:
		if field := playerStartZField(&stage.PlayerStartZ, key); field != nil {
			readInts(value, field)
		}
		if field, flag := playerStartField(&stage.PlayerStarts, written, key); field != nil {
			readPlayerStart(value, field, flag)
		}
	}
}

// defaultPartnerSpacing is Ikemen GO's partnerspacing default
// (stage.go:1162 @ 54d4148a), before the localcoord scaling.
const defaultPartnerSpacing = 25

// playerStartKeys records which start keys the file gives, so that the others
// can take their default once everything is read.
type playerStartKeys struct {
	spacing bool
	x, y    [8]bool
	facing  [8]bool
}

// readPlayerStart reads a start value as ReadI32 does and records that the
// key gave one: a blank first part writes nothing.
func readPlayerStart(value string, out *int, written *bool) {
	first, _, _ := strings.Cut(value, ",")
	if strings.TrimSpace(first) == "" {
		return
	}
	readInts(value, out)
	*written = true
}

// playerStartField returns the field and the written flag of the start key
// named by key ("p1startx" through "p8facing"), case-insensitively, or nil.
func playerStartField(p *PlayerStarts, written *playerStartKeys, key string) (*int, *bool) {
	for i := range p.Players {
		switch {
		case strings.EqualFold(key, fmt.Sprintf("p%dstartx", i+1)):
			return &p.Players[i].X, &written.x[i]
		case strings.EqualFold(key, fmt.Sprintf("p%dstarty", i+1)):
			return &p.Players[i].Y, &written.y[i]
		case strings.EqualFold(key, fmt.Sprintf("p%dfacing", i+1)):
			return &p.Players[i].Facing, &written.facing[i]
		}
	}
	return nil, nil
}

// scaleToLocalcoord scales a start default by the localcoord width over 320,
// as Ikemen GO does (stage.go:1310-1319 @ 54d4148a).
func scaleToLocalcoord(n, localWidth int) int {
	if localWidth == 320 {
		return n
	}
	ratio := float32(localWidth) / 320
	return int(int32(float32(n) * ratio))
}

// defaultPlayerStart is the start Ikemen GO gives player i (from 0) when its
// keys are absent, given the starts of the players before it and the
// spacing in p (stage.go:1173-1174, 1310-1319, 1351-1356 @ 54d4148a). Players
// 1 and 2 have a fixed x, scaled by the localcoord width, and no facing.
func defaultPlayerStart(p PlayerStarts, i, localWidth int) PlayerStart {
	if i < 2 {
		return PlayerStart{X: scaleToLocalcoord(140*i-70, localWidth)}
	}
	side := 2*(i%2) - 1
	return PlayerStart{
		X:      p.Players[i-2].X + p.PartnerSpacing*side,
		Y:      p.Players[i%2].Y,
		Facing: -side,
	}
}

// applyPlayerStartDefaults gives every start key the file does not write its
// Ikemen GO default. The scaled defaults of players 1 and 2 and of the
// spacing need the localcoord, which may be read after [PlayerInfo]; players
// 3 and up are derived only when the file has a [PlayerInfo] section
// (stage.go:1348-1356), and in order, as each follows the one two places
// before it.
func applyPlayerStartDefaults(stage *Stage, written playerStartKeys, hasPlayerInfo bool) {
	p := &stage.PlayerStarts
	width := stage.BGdef.LocalCoordWidth
	if !written.spacing {
		p.PartnerSpacing = scaleToLocalcoord(defaultPartnerSpacing, width)
	}
	for i := range p.Players {
		if i >= 2 && !hasPlayerInfo {
			return
		}
		def := defaultPlayerStart(*p, i, width)
		if !written.x[i] {
			p.Players[i].X = def.X
		}
		if !written.y[i] {
			p.Players[i].Y = def.Y
		}
		if !written.facing[i] {
			p.Players[i].Facing = def.Facing
		}
	}
}

// playerStartZField returns a pointer to the field of p that key names
// ("p1startz" through "p8startz"), case-insensitively, or nil if key names
// none of them.
func playerStartZField(p *PlayerStartZ, key string) *int {
	fields := [8]*int{&p.P1, &p.P2, &p.P3, &p.P4, &p.P5, &p.P6, &p.P7, &p.P8}
	for i, f := range fields {
		if strings.EqualFold(key, fmt.Sprintf("p%dstartz", i+1)) {
			return f
		}
	}
	return nil
}

// parseModelKey applies a single "[Model]" section key=value pair to m.
// offset and scale stay strict, as in Ikemen GO (strconv.ParseFloat,
// src/stage.go:1519, 1533 @ 54d4148a).
func parseModelKey(stage *Stage, key, value string, lineNumber int) error {
	m := &stage.Model
	switch {
	case strings.EqualFold(key, "offset"):
		x, y, z, err := parseFloatTriple(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid offset %q: %w", lineNumber, value, err)
		}
		m.OffsetX, m.OffsetY, m.OffsetZ = x, y, z
		stage.Written3D.ModelOffset = true
	case strings.EqualFold(key, "scale"):
		x, y, z, err := parseFloatTriple(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid scale %q: %w", lineNumber, value, err)
		}
		m.ScaleX, m.ScaleY, m.ScaleZ = x, y, z
		stage.Written3D.ModelScale = true
	case strings.EqualFold(key, "environment"):
		m.Environment = value
	case strings.EqualFold(key, "environmentintensity"):
		readFloats(value, &m.EnvironmentIntensity)
	}
	return nil
}

// parseScalingKey applies a single "[Scaling]" section key=value pair to sc
// (ReadF32, Ikemen GO src/stage.go:1332-1336 @ 54d4148a).
func parseScalingKey(sc *Scaling, key, value string) {
	target := map[string]*float64{
		"depthtoscreen": &sc.DepthToScreen,
		"topz":          &sc.TopZ,
		"botz":          &sc.BottomZ,
		"topscale":      &sc.TopScale,
		"botscale":      &sc.BottomScale,
	}
	for k, field := range target {
		if strings.EqualFold(key, k) {
			readFloats(value, field)
			return
		}
	}
}

// parseBGElementKey applies a single "[BG <name>]" section key=value pair
// to the element currently being built, with the reader Ikemen GO uses for
// it (src/stage.go:235-479 @ 54d4148a).
func parseBGElementKey(el *BGElement, key, value string) {
	switch {
	case strings.EqualFold(key, "id"):
		readInts(value, &el.ID)
	case strings.EqualFold(key, "spriteno"):
		readIntsForStage(value, &el.Sprite.Group, &el.Sprite.Image)
		el.NoSprite = false
	case strings.EqualFold(key, "actionno"):
		readInts(value, &el.ActionNumber)
		el.NoAction = false
	case strings.EqualFold(key, "layerno"):
		readInts(value, &el.LayerNo)
	case strings.EqualFold(key, "start"):
		x, y := float64(el.StartX), float64(el.StartY)
		readFloatsForStage(value, &x, &y)
		el.StartX, el.StartY = int(x), int(y)
	case strings.EqualFold(key, "roundpos"):
		var on bool
		readBool(value, &on)
		el.roundPosKey = &on
	case strings.EqualFold(key, "delta"):
		readFloatsForStage(value, &el.DeltaX, &el.DeltaY)
	case strings.EqualFold(key, "tile"):
		readIntsForStage(value, &el.TileX, &el.TileY)
	case strings.EqualFold(key, "tilespacing"):
		readInts(value, &el.TileSpacingX, &el.TileSpacingY)
	case strings.EqualFold(key, "scalestart"):
		readFloatsForStage(value, &el.ScaleStartX, &el.ScaleStartY)
	case strings.EqualFold(key, "scaledelta"):
		readFloatsForStage(value, &el.ScaleDeltaX, &el.ScaleDeltaY)
	case strings.EqualFold(key, "xscale"):
		readFloatsForStage(value, &el.XScaleTop, &el.XScaleBottom)
	case strings.EqualFold(key, "yscalestart") && el.Type == BGElementParallax:
		readOptionalFloat(value, &el.YScaleStart)
	case strings.EqualFold(key, "yscaledelta") && el.Type == BGElementParallax:
		readFloats(value, &el.YScaleDelta)
	case strings.EqualFold(key, "width") && el.Type == BGElementParallax:
		readIntsForStage(value, &el.WidthTop, &el.WidthBottom)
	case strings.EqualFold(key, "zoomdelta"):
		readZoomDelta(value, el)
	case strings.EqualFold(key, "velocity"):
		readFloatsForStage(value, &el.VelocityX, &el.VelocityY)
	case strings.EqualFold(key, "sin.x"):
		el.SinX = readSine(value)
	case strings.EqualFold(key, "sin.y"):
		el.SinY = readSine(value)
	case strings.EqualFold(key, "window"):
		readWindow(value, &el.Window)
	case strings.EqualFold(key, "windowdelta"):
		readFloatsForStage(value, &el.WindowDeltaX, &el.WindowDeltaY)
	case strings.EqualFold(key, "trans"):
		word := value
		el.Trans = &word
	case strings.EqualFold(key, "mask"):
		mask := 0
		readInts(value, &mask)
		el.Mask = &mask
	case el.Type == BGElementVideo:
		readBGVideoKey(el, key, value)
	}
}

// readBGVideoKey reads one of a video element's keys: path, volume, scalemode,
// scalefilter and loop, kept as written (src/stage.go:236-307 @ 54d4148a).
func readBGVideoKey(el *BGElement, key, value string) {
	switch {
	case strings.EqualFold(key, "path"):
		videoOf(el).Path = value
	case strings.EqualFold(key, "volume"):
		volume := 0
		readInts(value, &volume)
		videoOf(el).Volume = &volume
	case strings.EqualFold(key, "scalemode"):
		mode := strings.TrimSpace(value)
		videoOf(el).ScaleMode = &mode
	case strings.EqualFold(key, "scalefilter"):
		filter := strings.TrimSpace(value)
		videoOf(el).ScaleFilter = &filter
	case strings.EqualFold(key, "loop"):
		loop := false
		readBool(value, &loop)
		videoOf(el).Loop = &loop
	}
}

// videoOf is el's video keys, made when there are none yet.
func videoOf(el *BGElement) *BGVideo {
	if el.Video == nil {
		el.Video = &BGVideo{}
	}
	return el.Video
}

// readSine reads a "sin.x" or "sin.y" value as Ikemen GO does: the radius and
// the phase as floats and the loop time as an integer, a missing one being 0
// (src/stage.go:504-526 @ 54d4148a).
func readSine(value string) *BGSine {
	sine := BGSine{}
	readFloatsForStage(value, &sine.Radius, new(float64), &sine.Phase)
	readIntsForStage(value, new(int), &sine.LoopTime)
	return &sine
}

// readZoomDelta reads a "zoomdelta" value from Ikemen GO's default of 1 for
// the first value; a second value that is absent or blank repeats the first
// (src/stage.go:373-378 @ 54d4148a).
func readZoomDelta(value string, el *BGElement) {
	first, second := 1.0, math.NaN()
	readFloatsForStage(value, &first, &second)
	if math.IsNaN(second) {
		second = first
	}
	el.ZoomDelta = &[2]float64{first, second}
}

// defaultWindow is the rectangle an element has without a "window" key
// (src/stage.go:192 @ 54d4148a).
var defaultWindow = [4]int{-32768, -32768, 65535, 65535}

// readWindow reads a "window" value as Ikemen GO's readI32ForStageMinLength
// does (src/common.go:1170-1190 @ 54d4148a): fewer than four non-blank parts
// write nothing, so *out stays nil; otherwise the list is read from the
// default rectangle.
func readWindow(value string, out **[4]int) {
	parts := 0
	for _, part := range strings.Split(value, ",") {
		if strings.TrimSpace(part) != "" {
			parts++
		}
	}
	if parts < len(defaultWindow) {
		return
	}
	rect := defaultWindow
	readIntsForStage(value, &rect[0], &rect[1], &rect[2], &rect[3])
	*out = &rect
}

// resolveZOffset returns the ground line Ikemen GO uses. A stage with a model
// file and a "[Model]" section gets the one worked out from the model's place
// (modelZOffset, stage.go:1513-1527), whatever "zoffset" says; any other
// stage keeps its written one. Then bgdef.ZOffsetLink, when 0 or more, adds
// int(start y * YScale) of the first element whose ID equals it
// (stage.go:1749-1761). shortcut: "positionlink" is not modeled, so a
// linked element's start is not offset by the element it is position-linked
// to.
func resolveZOffset(stage Stage) int {
	bgdef := stage.BGdef
	ground := bgdef.ZOffset
	if bgdef.ModelFile != "" && stage.Written3D.ModelSection {
		modelGround, ok := modelZOffset(stage)
		if ok {
			ground = modelGround
		}
	}
	if bgdef.ZOffsetLink == nil || *bgdef.ZOffsetLink < 0 {
		return ground
	}
	for _, el := range stage.Elements {
		if el.ID == *bgdef.ZOffsetLink {
			_, scaleY := bgdef.DrawScale()
			return ground + int(float64(el.StartY)*scaleY)
		}
	}
	return ground
}

// modelZOffset works the ground line out from the model's place as Ikemen GO
// does (src/stage.go:1526-1527 @ 54d4148a), in float32 and truncated to an
// integer, H being the localcoord height:
//
//	posMul = tan(fov/2) * -offset.z / (H/2)
//	zoffset = int(H/2 - offset.y/posMul - yshift*H/2)
//
// ok is false when the result is not a finite integer (offset.z of 0, the
// default, divides by zero): Ikemen GO then converts a NaN or an infinity,
// which Go leaves to the platform. shortcut: yshift*H/2 stands for Ikemen GO's
// yshift*(screen height/2)/game height*H/height scale, equal for an even
// screen height; revisit if a window with an odd height matters.
func modelZOffset(stage Stage) (int, bool) {
	height := float32(stage.BGdef.LocalCoordHeight)
	fov := float32(stage.BGdef.FOV)
	yshift := float32(stage.BGdef.YShift)
	offsetY := float32(stage.Model.OffsetY)
	offsetZ := float32(stage.Model.OffsetZ)
	halfFOV := float64(fov*math.Pi/180) / 2
	posMul := float32(math.Tan(halfFOV)) * -offsetZ / (height / 2)
	ground := height/2 - offsetY/posMul - yshift*height/2
	if math.IsNaN(float64(ground)) || math.Abs(float64(ground)) > math.MaxInt32 {
		return 0, false
	}
	return int(int32(ground)), true
}

// applyModelDefaults gives a model stage the values Ikemen GO uses for the
// 3D keys the source did not write: fov 40, near 0.1, far 10000 (camera.go:91)
// and a model scale of 1 (model.go:422). A stage without a model file keeps
// them at 0: it has no use for them.
func applyModelDefaults(stage *Stage) {
	if stage.BGdef.ModelFile == "" {
		return
	}
	if !stage.Written3D.FOV {
		stage.BGdef.FOV = DefaultFOV
	}
	if !stage.Written3D.Near {
		stage.BGdef.Near = DefaultNear
	}
	if !stage.Written3D.Far {
		stage.BGdef.Far = DefaultFar
	}
	if !stage.Written3D.ModelScale {
		stage.Model.ScaleX, stage.Model.ScaleY, stage.Model.ScaleZ = DefaultModelScale, DefaultModelScale, DefaultModelScale
	}
}

// startsAsFrameLine is ReadAnimFrame's first check (anim.go:47-49).
func startsAsFrameLine(line string) bool {
	c := line[0]
	return c == '-' || ('0' <= c && c <= '9')
}

// parseBGAnimFrameLine parses one "[Begin Action N]" frame line: the same
// underlying ".air"-syntax "group,image,x,y,time[,flip[,blend]]" shape
// character/air's own frame lines use (this repo cannot depend on
// character, so this is a small, local reimplementation covering only what
// BGAnimFrame models): x, y, the H and V flip letters and the blend (seventh
// field) -- see .vibe/decisions/006. Any other flip letter is ignored, where
// Ikemen GO reports an error. Group, image, x, y and time are read with Atoi,
// so a blank or trailing-text field never fails (ReadAnimFrame, anim.go:45-70 @
// 54d4148a); only fewer than 5 fields does.
func parseBGAnimFrameLine(line string) (BGAnimFrame, error) {
	fields := strings.Split(line, ",")
	if len(fields) < 5 {
		return BGAnimFrame{}, fmt.Errorf("malformed frame line %q: expected at least 5 comma-separated fields", line)
	}
	sprite := SpriteRef{Group: atoi(fields[0]), Image: atoi(fields[1])}
	frame := BGAnimFrame{Sprite: sprite, Time: atoi(fields[4]), OffsetX: atoi(fields[2]), OffsetY: atoi(fields[3])}
	if len(fields) > 5 {
		flips := strings.ToUpper(fields[5])
		frame.FlipH = strings.Contains(flips, "H")
		frame.FlipV = strings.Contains(flips, "V")
	}
	if len(fields) > 6 {
		frame.Blend = strings.TrimSpace(fields[6])
	}
	return frame, nil
}

// parseFloatTriple parses a "a,b,c" comma-separated triple of floats, used
// by [Model]'s "offset" and "scale" keys.
func parseFloatTriple(value string) (a, b, c float64, err error) {
	parts := strings.SplitN(value, ",", 3)
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("expected a \"a,b,c\" triple")
	}
	a, err = strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return 0, 0, 0, err
	}
	b, err = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return 0, 0, 0, err
	}
	c, err = strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	if err != nil {
		return 0, 0, 0, err
	}
	return a, b, c, nil
}

// stripStageComment removes a ".def" comment from line — everything from
// the first ';' to the end of the line, whether the comment stands on its
// own line or trails after real content — and trims surrounding whitespace
// from what remains.
func stripStageComment(line string) string {
	if idx := strings.IndexByte(line, ';'); idx != -1 {
		line = line[:idx]
	}
	return strings.TrimSpace(line)
}

// parseStageKeyValueLine splits a section line with splitStageLine and
// removes a matching pair of surrounding double quotes from the value. ok is
// false for a line Ikemen GO ignores: one with no name.
func parseStageKeyValueLine(line string) (key, value string, ok bool) {
	key, value, ok = splitStageLine(line)
	if !ok {
		return "", "", false
	}
	return key, unquoteStage(value), true
}

// unquoteStage removes a matching pair of surrounding double quotes from s,
// if present.
func unquoteStage(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

// bgElementTypeFromValue maps a "type" value to an element type by its
// first letter, case-insensitive, as Ikemen GO does (src/stage.go:211-232
// @ 54d4148a). Any other first letter, or an empty value, is untyped.
func bgElementTypeFromValue(value string) BGElementType {
	value = strings.TrimSpace(value)
	if value == "" {
		return BGElementUntyped
	}
	switch value[0] {
	case 'n', 'N':
		return BGElementNormal
	case 'a', 'A':
		return BGElementAnim
	case 'p', 'P':
		return BGElementParallax
	case 'v', 'V':
		return BGElementVideo
	case 'd', 'D':
		return BGElementDummy
	}
	return BGElementUntyped
}

// oldMugenStage is whether a stage's [Info] versions make Ikemen GO floor the
// camera for its layers by default (stage.go:1233-1237): no ikemenversion, or
// 0.x, and a mugenversion that is neither 1.0 nor 1.1.
func oldMugenStage(mugenVersion, ikemenVersion string) bool {
	if ikemenMajorOrMinor(ikemenVersion) {
		return false
	}
	major, minor, readable := mugenMajorMinor(mugenVersion)
	return !(readable && major == 1 && (minor == 0 || minor == 1))
}

// ikemenMajorOrMinor is whether an ikemenversion value has a major or a minor
// above 0: the parts are read in order up to the first one that is not a
// number, and a third part does not count (common.go ParseIkemenVersion).
func ikemenMajorOrMinor(value string) bool {
	for i, part := range strings.Split(value, ".") {
		if i >= 2 {
			return false
		}
		n, err := strconv.ParseUint(strings.TrimSpace(part), 10, 16)
		if err != nil {
			return false
		}
		if n > 0 {
			return true
		}
	}
	return false
}

// mugenMajorMinor reads the first two parts of a mugenversion value; readable
// is false when one of them is not a number (common.go ParseMugenVersion reads
// that as WinMugen, and so does any version but 1.0 and 1.1).
func mugenMajorMinor(value string) (major, minor uint64, readable bool) {
	var parts [2]uint64
	for i, part := range strings.Split(value, ".") {
		if i >= len(parts) {
			break
		}
		n, err := strconv.ParseUint(strings.TrimSpace(part), 10, 16)
		if err != nil {
			return 0, 0, false
		}
		parts[i] = n
	}
	return parts[0], parts[1], true
}
