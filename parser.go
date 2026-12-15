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
// PlayerStartZ for a model-based stage), "[Model]" and "[Scaling]"
// (Ikemen GO's 3D stage extension, see the roadmap's .vibe/decisions/014),
// one "[BG <name>]" section per background element (matched
// case-insensitively), and one "[Begin Action N]" section per animated BG
// element's frame sequence (Stage.Animations, keyed by action number,
// resolved independently of element order -- see .vibe/decisions/006 and
// item 009), one "[BGCtrlDef <name>]" section per background controller
// group plus the "[BGCtrl <n>]" blocks following it (Stage.BGCtrlDefs,
// matched case-insensitively, read-only; a "[BGCtrl]" before any
// "[BGCtrlDef]" is ignored). Any other section — including "[Bound]",
// "[Shadow]", "[Reflection]" — carries nothing this model represents, so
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
// error naming the offending line, as does a reader that fails outright,
// a key requiring a number whose value isn't one, or a key requiring a
// comma-separated pair whose value isn't a valid pair.
func Parse(r io.Reader) (Stage, error) {
	scanner := bufio.NewScanner(r)

	var stage Stage
	// Ikemen GO's newCamera (camera.go:79, 88) and newStage
	// (stage.go:1147-1148) defaults, whether or not the section exists.
	stage.BGdef.LocalCoordWidth, stage.BGdef.LocalCoordHeight = 320, 240
	stage.BGdef.ZoomOut, stage.BGdef.ZoomIn = 1, 1
	stage.StageBoundaries.Left, stage.StageBoundaries.Right = -1000, 1000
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

	flushCurrent := func() error {
		if current == nil {
			return nil
		}
		if err := applyBGElementKeys(current, currentKeys); err != nil {
			return err
		}
		elements = append(elements, *current)
		current = nil
		currentKeys = nil
		return nil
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
			if err := flushCurrent(); err != nil {
				return Stage{}, err
			}
			flushCurrentAnimation()
			flushCurrentCtrl()

			raw := strings.TrimSpace(line[1 : len(line)-1])
			if name, ok := bgElementName(raw); ok {
				el := newBGElement(name)
				current = &el
				currentSeen = map[string]bool{}
				currentSection = "bg"
				continue
			}
			if kind, name, ok := bgCtrlHeader(raw); ok {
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
				number, err := strconv.Atoi(m[1])
				if err != nil {
					return Stage{}, fmt.Errorf("stage: line %d: invalid action number %q: %w", lineNumber, m[1], err)
				}
				currentAnimation = &BGAnimation{}
				loopStartAtLastFrame = 0
				currentActionNumber = number
				currentSection = "beginaction"
				continue
			}
			if actionHeaderAttemptPattern.MatchString(line) {
				return Stage{}, fmt.Errorf("stage: line %d: malformed action header %q", lineNumber, line)
			}
			currentSection = strings.ToLower(raw)
			if currentSection == "stageinfo" {
				// MUGEN/Ikemen GO default an omitted xscale/yscale to 1
				// (no scaling). Applied as soon as the section starts so
				// an explicit key below overrides it; a file with no
				// "[StageInfo]" section at all leaves BGdef.XScale/YScale
				// at their Go zero value instead (see
				// TestParse_NoStageInfoSection_LeavesXScaleYScaleAtZeroValue).
				stage.BGdef.XScale = 1
				stage.BGdef.YScale = 1
			}
			if currentSection == "camera" {
				// Ikemen GO's default tension (camera.go:85), applied the
				// same section-start way as [StageInfo]'s xscale/yscale.
				stage.BGdef.Tension = 50
			}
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
				bufferBGElementLine(current, &currentKeys, currentSeen, line, lineNumber)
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

		switch currentSection {
		case "info":
			switch strings.ToLower(key) {
			case "name":
				stage.Name = value
			case "author":
				stage.Author = value
			}
		case "music":
			if strings.EqualFold(key, "bgmusic") {
				stage.MusicFile = value
			}
		case "bgdef":
			switch {
			case strings.EqualFold(key, "spr"):
				stage.BGdef.SpriteFile = value
			case strings.EqualFold(key, "model"):
				stage.BGdef.ModelFile = value
			}
		case "stageinfo":
			switch {
			case strings.EqualFold(key, "localcoord"):
				w, h, err := parseIntPair(value)
				if err != nil {
					return Stage{}, fmt.Errorf("stage: line %d: invalid localcoord %q: %w", lineNumber, value, err)
				}
				stage.BGdef.LocalCoordWidth, stage.BGdef.LocalCoordHeight = w, h
			case strings.EqualFold(key, "zoffset"):
				n, err := parseIntTolerant(value)
				if err != nil {
					return Stage{}, fmt.Errorf("stage: line %d: invalid zoffset %q: %w", lineNumber, value, err)
				}
				stage.BGdef.ZOffset = n
			case strings.EqualFold(key, "zoffsetlink"):
				n, err := strconv.Atoi(strings.TrimSpace(value))
				if err != nil {
					return Stage{}, fmt.Errorf("stage: line %d: invalid zoffsetlink %q: %w", lineNumber, value, err)
				}
				stage.BGdef.ZOffsetLink = &n
			case strings.EqualFold(key, "xscale"):
				f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				if err != nil {
					return Stage{}, fmt.Errorf("stage: line %d: invalid xscale %q: %w", lineNumber, value, err)
				}
				stage.BGdef.XScale = f
			case strings.EqualFold(key, "yscale"):
				f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				if err != nil {
					return Stage{}, fmt.Errorf("stage: line %d: invalid yscale %q: %w", lineNumber, value, err)
				}
				stage.BGdef.YScale = f
			}
		case "camera":
			if err := parseCameraKey(&stage, key, value, lineNumber); err != nil {
				return Stage{}, err
			}
		case "playerinfo":
			if err := parsePlayerInfoKey(&stage, key, value, lineNumber); err != nil {
				return Stage{}, err
			}
		case "bound":
			if err := parseBoundKey(&stage, key, value, lineNumber); err != nil {
				return Stage{}, err
			}
		case sectionBGCtrlDef:
			if currentCtrlDef == nil {
				continue
			}
			if err := parseBGCtrlDefKey(currentCtrlDef, ctrlKeysSeen, key, value, lineNumber); err != nil {
				return Stage{}, err
			}
		case sectionBGCtrl:
			if currentCtrl == nil {
				continue
			}
			if err := parseBGCtrlKey(currentCtrl, ctrlKeysSeen, key, value, lineNumber); err != nil {
				return Stage{}, err
			}
		case "model":
			if err := parseModelKey(&stage.Model, key, value, lineNumber); err != nil {
				return Stage{}, err
			}
		case "scaling":
			if err := parseScalingKey(&stage.Scaling, key, value, lineNumber); err != nil {
				return Stage{}, err
			}
		}
		// Any other, unrecognized section carries nothing this model
		// represents; its key=value lines are ignored.
	}

	if err := flushCurrent(); err != nil {
		return Stage{}, err
	}
	flushCurrentAnimation()
	flushCurrentCtrlDef()

	if err := scanner.Err(); err != nil {
		return Stage{}, fmt.Errorf("stage: reading stage definition source: %w", err)
	}

	stage.Elements = elements
	stage.BGdef.ResolvedZOffset = resolveZOffset(stage.BGdef, elements)

	return stage, nil
}

// newBGElement returns an element at Ikemen GO's newBackGround defaults
// (src/stage.go:176-181 @ 54d4148a).
func newBGElement(name string) BGElement {
	return BGElement{Name: name, NoSprite: true, NoAction: true, DeltaX: 1, DeltaY: 1, ScaleStartX: 1, ScaleStartY: 1, XScaleTop: 1, XScaleBottom: 1}
}

// bgKeyLine is a key=value line of a "[BG <name>]" section with its line
// number, buffered until the section ends.
type bgKeyLine struct {
	key, value string
	lineNumber int
}

// splitBGElementLine splits a "[BG …]" section line as Ikemen GO's
// IniSection.Parse does (src/common.go:1076-1084 @ 54d4148a): the name runs
// up to the first '=', space or tab and must be non-empty; the value is what
// follows the first '=', trimmed, and empty when the line has no '='.
func splitBGElementLine(line string) (name, value string, ok bool) {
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
func bufferBGElementLine(el *BGElement, keys *[]bgKeyLine, seen map[string]bool, line string, lineNumber int) {
	name, value, ok := splitBGElementLine(line)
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
	*keys = append(*keys, bgKeyLine{name, unquoteStage(value), lineNumber})
}

// applyBGElementKeys applies the buffered keys Ikemen GO reads for el's type,
// skipping an empty one (src/common.go:1102-1105, 1150-1153, 1190-1193 @
// 54d4148a): none for an untyped element (src/stage.go:215-217, 231-232 @
// 54d4148a), all but spriteno and actionno for a dummy or video one
// (src/stage.go:310 @ 54d4148a). A key it skips is not validated either.
func applyBGElementKeys(el *BGElement, keys []bgKeyLine) error {
	if el.Type == BGElementUntyped {
		return nil
	}
	for _, k := range keys {
		if strings.TrimSpace(k.value) == "" {
			continue
		}
		isSpriteOrAction := strings.EqualFold(k.key, "spriteno") || strings.EqualFold(k.key, "actionno")
		if isSpriteOrAction && !el.Type.readsSpriteAndAction() {
			continue
		}
		if err := parseBGElementKey(el, k.key, k.value, k.lineNumber); err != nil {
			return err
		}
	}
	return nil
}

// bgElementName reports whether raw (a section header's trimmed inner text,
// e.g. "BG floor") names a BG element section, returning the element's name
// with the "BG" keyword's original casing and surrounding whitespace
// stripped. The keyword match is case-insensitive; the name itself keeps
// whatever casing the file used.
func bgElementName(raw string) (name string, ok bool) {
	if len(raw) < 3 {
		return "", false
	}
	if !strings.EqualFold(raw[:2], "bg") {
		return "", false
	}
	if raw[2] != ' ' && raw[2] != '\t' {
		return "", false
	}
	name = strings.TrimSpace(raw[3:])
	if name == "" {
		return "", false
	}
	return name, true
}

// parseCameraKey applies a single "[Camera]" section key=value pair to
// stage's CameraBounds and BGdef.ZoomOut/ZoomIn fields.
func parseCameraKey(stage *Stage, key, value string, lineNumber int) error {
	switch {
	case strings.EqualFold(key, "boundleft"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid boundleft %q: %w", lineNumber, value, err)
		}
		stage.CameraBounds.Left = n
	case strings.EqualFold(key, "boundright"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid boundright %q: %w", lineNumber, value, err)
		}
		stage.CameraBounds.Right = n
	case strings.EqualFold(key, "boundhigh"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid boundhigh %q: %w", lineNumber, value, err)
		}
		stage.CameraBounds.High = n
	case strings.EqualFold(key, "boundlow"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid boundlow %q: %w", lineNumber, value, err)
		}
		stage.CameraBounds.Low = n
	case strings.EqualFold(key, "startx"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid startx %q: %w", lineNumber, value, err)
		}
		stage.BGdef.CameraStartX = n
	case strings.EqualFold(key, "starty"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid starty %q: %w", lineNumber, value, err)
		}
		stage.BGdef.CameraStartY = n
	case strings.EqualFold(key, "tension"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid tension %q: %w", lineNumber, value, err)
		}
		stage.BGdef.Tension = n
	case strings.EqualFold(key, "zoomout"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid zoomout %q: %w", lineNumber, value, err)
		}
		stage.BGdef.ZoomOut = f
	case strings.EqualFold(key, "zoomin"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid zoomin %q: %w", lineNumber, value, err)
		}
		stage.BGdef.ZoomIn = f
	case strings.EqualFold(key, "near"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid near %q: %w", lineNumber, value, err)
		}
		stage.BGdef.Near = f
	case strings.EqualFold(key, "far"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid far %q: %w", lineNumber, value, err)
		}
		stage.BGdef.Far = f
	case strings.EqualFold(key, "fov"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid fov %q: %w", lineNumber, value, err)
		}
		stage.BGdef.FOV = f
	case strings.EqualFold(key, "yshift"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid yshift %q: %w", lineNumber, value, err)
		}
		stage.BGdef.YShift = f
	}
	return nil
}

// parseBoundKey applies a "[Bound]" section key=value pair: the screen
// margins (Ikemen GO stage.go:1340-1344).
func parseBoundKey(stage *Stage, key, value string, lineNumber int) error {
	var target **int
	switch {
	case strings.EqualFold(key, "screenleft"):
		target = &stage.StageBoundaries.ScreenLeft
	case strings.EqualFold(key, "screenright"):
		target = &stage.StageBoundaries.ScreenRight
	default:
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fmt.Errorf("stage: line %d: invalid %s %q: %w", lineNumber, strings.ToLower(key), value, err)
	}
	*target = &n
	return nil
}

// parsePlayerInfoKey applies a single "[PlayerInfo]" section key=value pair
// to stage's StageBoundaries and PlayerStartZ fields.
func parsePlayerInfoKey(stage *Stage, key, value string, lineNumber int) error {
	switch {
	case strings.EqualFold(key, "leftbound"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid leftbound %q: %w", lineNumber, value, err)
		}
		stage.StageBoundaries.Left = n
	case strings.EqualFold(key, "rightbound"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid rightbound %q: %w", lineNumber, value, err)
		}
		stage.StageBoundaries.Right = n
	case strings.EqualFold(key, "topbound"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid topbound %q: %w", lineNumber, value, err)
		}
		stage.StageBoundaries.TopBound = f
	case strings.EqualFold(key, "botbound"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid botbound %q: %w", lineNumber, value, err)
		}
		stage.StageBoundaries.BottomBound = f
	default:
		if field := playerStartZField(&stage.PlayerStartZ, key); field != nil {
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				return fmt.Errorf("stage: line %d: invalid %s %q: %w", lineNumber, key, value, err)
			}
			*field = n
		}
	}
	return nil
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
func parseModelKey(m *Model, key, value string, lineNumber int) error {
	switch {
	case strings.EqualFold(key, "offset"):
		x, y, z, err := parseFloatTriple(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid offset %q: %w", lineNumber, value, err)
		}
		m.OffsetX, m.OffsetY, m.OffsetZ = x, y, z
	case strings.EqualFold(key, "scale"):
		x, y, z, err := parseFloatTriple(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid scale %q: %w", lineNumber, value, err)
		}
		m.ScaleX, m.ScaleY, m.ScaleZ = x, y, z
	case strings.EqualFold(key, "environment"):
		m.Environment = value
	case strings.EqualFold(key, "environmentintensity"):
		f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid environmentintensity %q: %w", lineNumber, value, err)
		}
		m.EnvironmentIntensity = f
	}
	return nil
}

// parseScalingKey applies a single "[Scaling]" section key=value pair to sc.
func parseScalingKey(sc *Scaling, key, value string, lineNumber int) error {
	target := map[string]*float64{
		"depthtoscreen": &sc.DepthToScreen,
		"topz":          &sc.TopZ,
		"botz":          &sc.BottomZ,
		"topscale":      &sc.TopScale,
		"botscale":      &sc.BottomScale,
	}
	for k, field := range target {
		if strings.EqualFold(key, k) {
			f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err != nil {
				return fmt.Errorf("stage: line %d: invalid %s %q: %w", lineNumber, key, value, err)
			}
			*field = f
			return nil
		}
	}
	return nil
}

// parseBGElementKey applies a single "[BG <name>]" section key=value pair
// to the element currently being built.
func parseBGElementKey(el *BGElement, key, value string, lineNumber int) error {
	switch {
	case strings.EqualFold(key, "id"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid id %q: %w", lineNumber, value, err)
		}
		el.ID = n
	case strings.EqualFold(key, "spriteno"):
		g, i, err := parseIntPair(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid spriteno %q: %w", lineNumber, value, err)
		}
		el.Sprite = SpriteRef{Group: g, Image: i}
		el.NoSprite = false
	case strings.EqualFold(key, "actionno"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid actionno %q: %w", lineNumber, value, err)
		}
		el.ActionNumber = n
		el.NoAction = false
	case strings.EqualFold(key, "layerno"):
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid layerno %q: %w", lineNumber, value, err)
		}
		el.LayerNo = n
	case strings.EqualFold(key, "start"):
		x, y, err := parseIntPair(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid start %q: %w", lineNumber, value, err)
		}
		el.StartX, el.StartY = x, y
	case strings.EqualFold(key, "delta"):
		x, y, err := parseFloatPair(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid delta %q: %w", lineNumber, value, err)
		}
		el.DeltaX, el.DeltaY = x, y
	case strings.EqualFold(key, "tile"):
		x, y, err := parseIntPairOrSingle(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid tile %q: %w", lineNumber, value, err)
		}
		el.TileX, el.TileY = x, y
	case strings.EqualFold(key, "tilespacing"):
		x, y, err := parseIntPairOrSingle(value)
		if err != nil {
			return fmt.Errorf("stage: line %d: invalid tilespacing %q: %w", lineNumber, value, err)
		}
		el.TileSpacingX, el.TileSpacingY = x, y
	case strings.EqualFold(key, "scalestart"):
		if err := parseFloatPairPartial(value, &el.ScaleStartX, &el.ScaleStartY); err != nil {
			return fmt.Errorf("stage: line %d: invalid scalestart %q: %w", lineNumber, value, err)
		}
	case strings.EqualFold(key, "scaledelta"):
		if err := parseFloatPairPartial(value, &el.ScaleDeltaX, &el.ScaleDeltaY); err != nil {
			return fmt.Errorf("stage: line %d: invalid scaledelta %q: %w", lineNumber, value, err)
		}
	case strings.EqualFold(key, "xscale"):
		if err := parseFloatPairPartial(value, &el.XScaleTop, &el.XScaleBottom); err != nil {
			return fmt.Errorf("stage: line %d: invalid xscale %q: %w", lineNumber, value, err)
		}
	}
	return nil
}

// resolveZOffset returns the ground line Ikemen GO uses (stage.go:1749-1761):
// bgdef.ZOffset plus int(start y * YScale) of the first element whose ID
// equals bgdef.ZOffsetLink. shortcut: "positionlink" is not modeled, so a
// linked element's start is not offset by the element it is position-linked to.
func resolveZOffset(bgdef BGdef, elements []BGElement) int {
	if bgdef.ZOffsetLink == nil {
		return bgdef.ZOffset
	}
	for _, el := range elements {
		if el.ID == *bgdef.ZOffsetLink {
			return bgdef.ZOffset + int(float64(el.StartY)*bgdef.YScale)
		}
	}
	return bgdef.ZOffset
}

// parseFloatPairPartial parses a "a[,b]" value into a and b the way Ikemen
// GO's readF32ForStage does (common.go:1192): a single value sets only a,
// leaving b at its current value.
func parseFloatPairPartial(value string, a, b *float64) error {
	parts := strings.SplitN(value, ",", 2)
	x, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return err
	}
	*a = x
	if len(parts) == 1 {
		return nil
	}
	y, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return err
	}
	*b = y
	return nil
}

// parseBGAnimFrameLine parses one "[Begin Action N]" frame line: the same
// underlying ".air"-syntax "group,image,x,y,time[,flip[,blend]]" shape
// character/air's own frame lines use (this repo cannot depend on
// character, so this is a small, local reimplementation covering only what
// BGAnimFrame models). x/y/flip/blend, if present, are validated as part
// of the minimum-field-count shape but not stored -- see
// .vibe/decisions/006.
// startsAsFrameLine is ReadAnimFrame's first check (anim.go:47-49).
func startsAsFrameLine(line string) bool {
	c := line[0]
	return c == '-' || ('0' <= c && c <= '9')
}

func parseBGAnimFrameLine(line string) (BGAnimFrame, error) {
	fields := strings.Split(line, ",")
	if len(fields) < 5 {
		return BGAnimFrame{}, fmt.Errorf("malformed frame line %q: expected at least 5 comma-separated fields", line)
	}
	group, err := strconv.Atoi(strings.TrimSpace(fields[0]))
	if err != nil {
		return BGAnimFrame{}, fmt.Errorf("malformed frame line %q: invalid group: %w", line, err)
	}
	image, err := strconv.Atoi(strings.TrimSpace(fields[1]))
	if err != nil {
		return BGAnimFrame{}, fmt.Errorf("malformed frame line %q: invalid image: %w", line, err)
	}
	// A blank time field (backlog item 007's corpus scan found a real file,
	// "XX'GARAGE'XX", with one) defaults to 0 rather than erroring — a
	// real-world authoring slip, the same "absent numeric value reads as
	// its zero value" tolerance already applied elsewhere in this parser.
	timeStr := strings.TrimSpace(fields[4])
	var timeVal int
	if timeStr != "" {
		timeVal, err = strconv.Atoi(timeStr)
		if err != nil {
			return BGAnimFrame{}, fmt.Errorf("malformed frame line %q: invalid time: %w", line, err)
		}
	}
	return BGAnimFrame{Sprite: SpriteRef{Group: group, Image: image}, Time: timeVal}, nil
}

// parseIntPair parses a "a,b" comma-separated pair of integers.
func parseIntPair(value string) (a, b int, err error) {
	parts := strings.SplitN(value, ",", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected a \"a,b\" pair")
	}
	a, err = strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, err
	}
	b, err = strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, err
	}
	return a, b, nil
}

// parseIntTolerant parses value as an integer, falling back to parsing it
// as a float and rounding to the nearest integer when the plain-integer
// parse fails. A real-file shape (backlog item 007's corpus scan, `zoffset
// = 555.0`): some stage authors write an integer-valued field with a
// redundant decimal point. Genuinely non-numeric input still errors —
// this only accepts an otherwise-valid number, never garbage.
func parseIntTolerant(value string) (int, error) {
	trimmed := strings.TrimSpace(value)
	if n, err := strconv.Atoi(trimmed); err == nil {
		return n, nil
	}
	f, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, err
	}
	return int(math.Round(f)), nil
}

// parseIntPairOrSingle parses a "a,b" comma-separated pair of integers, the
// same shape parseIntPair does — except a bare single value (no comma) is
// also accepted and applied to both a and b. A real-file shape (backlog
// item 007's corpus scan, `tile = 1` on a BG element): some stage authors
// write a single value for a symmetric property instead of the documented
// pair, matching the "a,b" pair's own convention when both axes are equal.
func parseIntPairOrSingle(value string) (a, b int, err error) {
	if !strings.Contains(value, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return 0, 0, err
		}
		return n, n, nil
	}
	return parseIntPair(value)
}

// parseFloatPair parses a "a,b" comma-separated pair of floats.
func parseFloatPair(value string) (a, b float64, err error) {
	parts := strings.SplitN(value, ",", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected a \"a,b\" pair")
	}
	a, err = strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return 0, 0, err
	}
	b, err = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return 0, 0, err
	}
	return a, b, nil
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

// parseStageKeyValueLine splits a "key = value" line on its first '=',
// trimming whitespace from both sides and removing a matching pair of
// surrounding double quotes from the value. ok is false if line has no '='
// or an empty key. Ikemen GO splits every section as splitBGElementLine
// does; moving the other sections to that rule is backlog item 031.
func parseStageKeyValueLine(line string) (key, value string, ok bool) {
	idx := strings.IndexByte(line, '=')
	if idx == -1 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:idx])
	if key == "" {
		return "", "", false
	}
	value = unquoteStage(strings.TrimSpace(line[idx+1:]))
	return key, value, true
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
