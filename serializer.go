package stage

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Serialize writes s to w as MUGEN/Ikemen GO stage .def text: an "[Info]"
// section, a "[Music]" section (omitted entirely when s.MusicFile is
// empty), a "[BGDef]" section, a "[Model]" section, a "[StageInfo]"
// section, a "[Camera]" section, a "[Scaling]" section, a "[PlayerInfo]"
// section, then one "[BG <name>]" section per element in slice order.
//
// This is a first-pass write path: it does not attempt a byte-exact
// round-trip of any original file's formatting, comments, or unrecognized
// sections (a separate, format-preserving concern — see Document) — it only
// guarantees valid, readable output that Parse reads back into an
// equivalent Stage. Name and Author are always quoted, matching character's
// def.Serialize convention for the same fields, and are omitted from
// "[Info]" when empty; BGdef.SpriteFile is likewise omitted from "[BGDef]"
// when empty; every other field is numeric, so it is always written, since a
// zero value there (e.g. ZOffset 0, an element's Delta 0,0) is meaningful
// data rather than an "unset" sentinel. A BGElement's spriteno and
// actionno (and the action block) are written as Ikemen GO reads them back:
// see writesSprite and writesAction. A dummy or video element writes
// neither, and an untyped one only its header.
//
// "[Model]", "[Scaling]", the "[Camera]" section's Near/Far/FOV/YShift
// keys, and the "[PlayerInfo]" section's z-axis keys (topbound/botbound/
// pNstartz) are written only when s.BGdef.ModelFile is non-empty: an
// s.BGdef.ModelFile-less (2D) Stage serializes byte-for-byte the same way
// it did before this 3D stage extension existed, since none of it applies
// to a 2D stage.
//
// After everything above, each s.BGCtrlDefs group is written as a
// "[BGCtrlDef <name>]" section followed by one "[BGCtrl <n>]" section per
// controller (ctrlID omitted when empty, looptime/time when zero, Params in order);
// Parse reads them back into an equal BGCtrlDefs, except for values that
// contain ';' or a line break.
//
// A stage with no version that does not floor the camera (BGdef.RoundPos false),
// as a new one, is given "mugenversion = 1.1": a file with none floors it.
func Serialize(w io.Writer, s Stage) error {
	if s.MugenVersion == "" && s.IkemenVersion == "" && !s.BGdef.RoundPos {
		s.MugenVersion = "1.1"
	}
	return writeStage(w, s)
}

// writeStage is Serialize with the versions as s has them: a RoundPos they do
// not give is written as [BGDef] "roundpos".
func writeStage(w io.Writer, s Stage) error {
	is3D := s.BGdef.ModelFile != ""

	if err := writeInfoSection(w, s); err != nil {
		return err
	}
	if err := writeMusicSection(w, s); err != nil {
		return err
	}
	if err := writeBGDefSection(w, s); err != nil {
		return err
	}
	if is3D && modelSectionIsWritten(s) {
		if err := writeModelSection(w, s); err != nil {
			return err
		}
	}
	if err := writeStageInfoSection(w, s.BGdef); err != nil {
		return err
	}
	if err := writeConstantsSection(w, s.Constants); err != nil {
		return err
	}
	if err := writeCameraSection(w, s); err != nil {
		return err
	}
	if is3D && s.Scaling != DefaultScaling() {
		// Absent, [Scaling] is Ikemen GO's defaults: a key nobody chose is not written.
		if err := writeScalingSection(w, s.Scaling); err != nil {
			return err
		}
	}
	if err := writePlayerInfoSection(w, s); err != nil {
		return err
	}
	if err := writeBoundSection(w, s.StageBoundaries); err != nil {
		return err
	}
	if err := writeImageSections(w, s); err != nil {
		return err
	}
	for _, el := range s.Elements {
		if err := writeBGElementSection(w, el, s.BGdef.RoundPos); err != nil {
			return err
		}
	}
	if err := writeBGAnimationBlocks(w, s); err != nil {
		return err
	}
	return writeBGCtrlDefs(w, s.BGCtrlDefs)
}

// writeBGCtrlDefs writes every group as "[BGCtrlDef <name>]" (no trailing
// name when empty) followed by its controllers as "[BGCtrl <n>]", n being
// the controller's 1-based index in its group (Parse ignores the name).
// ctrlID is omitted when empty, looptime and time when zero, matching Parse's absent
// default, except a looptime written as 0 when ZeroLoopTime says so; Params follow in order.
func writeBGCtrlDefs(w io.Writer, defs []BGCtrlDef) error {
	var b strings.Builder
	for group, def := range defs {
		// Only the first group can stand without a header: written after another,
		// its controllers would join that one.
		if !def.NoHeader || group > 0 {
			writeBGCtrlDefHeader(&b, def)
		}
		for i, c := range def.Controllers {
			fmt.Fprintf(&b, "[BGCtrl %d]\ntype = %s\n", i+1, formatBGCtrlValue(c.Type))
			writeBGCtrlIDs(&b, c.CtrlIDs)
			writeBGCtrlInt(&b, "time", c.Time)
			for _, p := range c.Params {
				fmt.Fprintf(&b, "%s = %s\n", p.Key, formatBGCtrlValue(p.Value))
			}
			b.WriteString("\n")
		}
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("stage: writing BGCtrlDef sections: %w", err)
	}
	return nil
}

// writeBGCtrlDefHeader writes a "[BGCtrlDef]" section without its controllers.
func writeBGCtrlDefHeader(b *strings.Builder, def BGCtrlDef) {
	b.WriteString("[BGCtrlDef")
	if def.Name != "" {
		b.WriteString(" " + def.Name)
	}
	b.WriteString("]\n")
	writeBGCtrlIDs(b, def.CtrlIDs)
	if def.ZeroLoopTime && def.LoopTime == 0 {
		b.WriteString("looptime = 0\n")
	}
	writeBGCtrlInt(b, "looptime", def.LoopTime)
	b.WriteString("\n")
}

// writeBGCtrlIDs writes a "ctrlID" line, omitted when the list is empty.
func writeBGCtrlIDs(b *strings.Builder, ids []int) {
	if len(ids) > 0 {
		fmt.Fprintf(b, "ctrlID = %s\n", formatCtrlIDs(ids))
	}
}

func writeBGCtrlInt(b *strings.Builder, key string, n int) {
	if n != 0 {
		fmt.Fprintf(b, "%s = %d\n", key, n)
	}
}

// formatBGCtrlValue renders a raw BGCtrl value so Parse reads it back
// unchanged: a value Parse would trim or unquote is wrapped in quotes.
// shortcut: a value containing ';' or a line break cannot be represented,
// it is written as-is and will not round-trip.
func formatBGCtrlValue(v string) string {
	if v != strings.TrimSpace(v) || (len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"') {
		return `"` + v + `"`
	}
	return v
}

func writeInfoSection(w io.Writer, s Stage) error {
	if _, err := fmt.Fprintln(w, "[Info]"); err != nil {
		return fmt.Errorf("stage: writing [Info] header: %w", err)
	}
	if s.Name != "" {
		if _, err := fmt.Fprintf(w, "name = \"%s\"\n", s.Name); err != nil {
			return fmt.Errorf("stage: writing name: %w", err)
		}
	}
	if s.DisplayName != "" {
		if _, err := fmt.Fprintf(w, "displayname = \"%s\"\n", s.DisplayName); err != nil {
			return fmt.Errorf("stage: writing displayname: %w", err)
		}
	}
	if s.Author != "" {
		if _, err := fmt.Fprintf(w, "author = \"%s\"\n", s.Author); err != nil {
			return fmt.Errorf("stage: writing author: %w", err)
		}
	}
	for _, def := range s.RoundDefs {
		if _, err := fmt.Fprintf(w, "round%ddef = %s\n", def.Round, def.File); err != nil {
			return fmt.Errorf("stage: writing round%ddef: %w", def.Round, err)
		}
	}
	if s.RoundLoop {
		if _, err := fmt.Fprintln(w, "roundloop = 1"); err != nil {
			return fmt.Errorf("stage: writing roundloop: %w", err)
		}
	}
	versions := []struct{ key, value string }{{"mugenversion", s.MugenVersion}, {"ikemenversion", s.IkemenVersion}}
	for _, version := range versions {
		if version.value == "" {
			continue
		}
		if _, err := fmt.Fprintf(w, "%s = %s\n", version.key, version.value); err != nil {
			return fmt.Errorf("stage: writing %s: %w", version.key, err)
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

// writeMusicSection writes a "[Music]" section holding s.MusicFile's
// "bgmusic" line, or nothing at all when MusicFile is empty — unlike
// "[Info]" (always emitted even when empty), "[Music]" is a genuinely
// optional section in real .def files, so an unedited stage with no
// background music serializes with no "[Music]" section at all rather than
// an empty one.
func writeMusicSection(w io.Writer, s Stage) error {
	if s.MusicFile == "" {
		return nil
	}
	if _, err := fmt.Fprintln(w, "[Music]"); err != nil {
		return fmt.Errorf("stage: writing [Music] header: %w", err)
	}
	if _, err := fmt.Fprintf(w, "bgmusic = %s\n", s.MusicFile); err != nil {
		return fmt.Errorf("stage: writing bgmusic: %w", err)
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

func writeBGDefSection(w io.Writer, s Stage) error {
	bgdef := s.BGdef
	if _, err := fmt.Fprintln(w, "[BGDef]"); err != nil {
		return fmt.Errorf("stage: writing [BGDef] header: %w", err)
	}
	if bgdef.SpriteFile != "" {
		if _, err := fmt.Fprintf(w, "spr = %s\n", bgdef.SpriteFile); err != nil {
			return fmt.Errorf("stage: writing spr: %w", err)
		}
	}
	if bgdef.ModelFile != "" {
		if _, err := fmt.Fprintf(w, "model = %s\n", bgdef.ModelFile); err != nil {
			return fmt.Errorf("stage: writing model: %w", err)
		}
	}
	if bgdef.ClearColor != (RGB{}) {
		c := bgdef.ClearColor
		if _, err := fmt.Fprintf(w, "bgclearcolor = %d,%d,%d\n", c.R, c.G, c.B); err != nil {
			return fmt.Errorf("stage: writing bgclearcolor: %w", err)
		}
	}
	if bgdef.DebugBG {
		if _, err := fmt.Fprintln(w, "debugbg = 1"); err != nil {
			return fmt.Errorf("stage: writing debugbg: %w", err)
		}
	}
	if bgdef.RoundPos != oldMugenStage(s) {
		if _, err := fmt.Fprintf(w, "roundpos = %d\n", boolDigit(bgdef.RoundPos)); err != nil {
			return fmt.Errorf("stage: writing roundpos: %w", err)
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

// boolDigit is a boolean as a .def writes it.
func boolDigit(on bool) int {
	if on {
		return 1
	}
	return 0
}

// modelSectionIsWritten tells whether "[Model]" has anything to say: it was
// in the source, or the stage has a model placement that differs from Ikemen
// GO's. An empty "[Model]" is not written, because its presence alone makes
// Ikemen GO work the ground line out from the model (stage.go:1513-1527).
func modelSectionIsWritten(s Stage) bool {
	return s.Written3D.ModelSection || modelOffsetIsWritten(s) || modelScaleIsWritten(s) ||
		s.Model.Environment != "" || s.Model.EnvironmentIntensity != 0
}

func modelOffsetIsWritten(s Stage) bool {
	m := s.Model
	return s.Written3D.ModelOffset || m.OffsetX != 0 || m.OffsetY != 0 || m.OffsetZ != 0
}

func modelScaleIsWritten(s Stage) bool {
	m := s.Model
	return s.Written3D.ModelScale || m.ScaleX != DefaultModelScale || m.ScaleY != DefaultModelScale || m.ScaleZ != DefaultModelScale
}

func writeModelSection(w io.Writer, s Stage) error {
	m := s.Model
	if _, err := fmt.Fprintln(w, "[Model]"); err != nil {
		return fmt.Errorf("stage: writing [Model] header: %w", err)
	}
	if modelOffsetIsWritten(s) {
		if _, err := fmt.Fprintf(w, "offset = %s,%s,%s\n", formatStageFloat(m.OffsetX), formatStageFloat(m.OffsetY), formatStageFloat(m.OffsetZ)); err != nil {
			return fmt.Errorf("stage: writing offset: %w", err)
		}
	}
	if modelScaleIsWritten(s) {
		if _, err := fmt.Fprintf(w, "scale = %s,%s,%s\n", formatStageFloat(m.ScaleX), formatStageFloat(m.ScaleY), formatStageFloat(m.ScaleZ)); err != nil {
			return fmt.Errorf("stage: writing scale: %w", err)
		}
	}
	if m.Environment != "" {
		if _, err := fmt.Fprintf(w, "environment = %s\n", m.Environment); err != nil {
			return fmt.Errorf("stage: writing environment: %w", err)
		}
	}
	if _, err := fmt.Fprintf(w, "environmentintensity = %s\n", formatStageFloat(m.EnvironmentIntensity)); err != nil {
		return fmt.Errorf("stage: writing environmentintensity: %w", err)
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

func writeScalingSection(w io.Writer, sc Scaling) error {
	if _, err := fmt.Fprintln(w, "[Scaling]"); err != nil {
		return fmt.Errorf("stage: writing [Scaling] header: %w", err)
	}
	fields := []struct {
		key   string
		value float64
	}{
		{"depthtoscreen", sc.DepthToScreen},
		{"topz", sc.TopZ},
		{"botz", sc.BottomZ},
		{"topscale", sc.TopScale},
		{"botscale", sc.BottomScale},
	}
	for _, f := range fields {
		if _, err := fmt.Fprintf(w, "%s = %s\n", f.key, formatStageFloat(f.value)); err != nil {
			return fmt.Errorf("stage: writing %s: %w", f.key, err)
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

// writeConstantsSection writes "[Constants]", its keys in alphabetical order, when there are any.
func writeConstantsSection(w io.Writer, constants map[string]float64) error {
	if len(constants) == 0 {
		return nil
	}
	if _, err := fmt.Fprintln(w, "[Constants]"); err != nil {
		return fmt.Errorf("stage: writing [Constants] header: %w", err)
	}
	for _, key := range slices.Sorted(maps.Keys(constants)) {
		if _, err := fmt.Fprintf(w, "%s = %s\n", key, formatStageFloat(constants[key])); err != nil {
			return fmt.Errorf("stage: writing constant %s: %w", key, err)
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

func writeStageInfoSection(w io.Writer, bgdef BGdef) error {
	if _, err := fmt.Fprintln(w, "[StageInfo]"); err != nil {
		return fmt.Errorf("stage: writing [StageInfo] header: %w", err)
	}
	if _, err := fmt.Fprintf(w, "localcoord = %d,%d\n", bgdef.LocalCoordWidth, bgdef.LocalCoordHeight); err != nil {
		return fmt.Errorf("stage: writing localcoord: %w", err)
	}
	if _, err := fmt.Fprintf(w, "zoffset = %d\n", bgdef.ZOffset); err != nil {
		return fmt.Errorf("stage: writing zoffset: %w", err)
	}
	if bgdef.ZOffsetLink != nil {
		if _, err := fmt.Fprintf(w, "zoffsetlink = %d\n", *bgdef.ZOffsetLink); err != nil {
			return fmt.Errorf("stage: writing zoffsetlink: %w", err)
		}
	}
	if bgdef.Hires {
		if _, err := fmt.Fprintln(w, "hires = 1"); err != nil {
			return fmt.Errorf("stage: writing hires: %w", err)
		}
	}
	for _, line := range []struct {
		key   string
		value *bool
	}{{"autoturn", bgdef.AutoTurn}, {"resetbg", bgdef.ResetBG}} {
		if line.value == nil {
			continue
		}
		digit := 0
		if *line.value {
			digit = 1
		}
		if _, err := fmt.Fprintf(w, "%s = %d\n", line.key, digit); err != nil {
			return fmt.Errorf("stage: writing %s: %w", line.key, err)
		}
	}
	// A hires stage's absent scale is 1 and a written one counts twice, so an
	// absent key stays absent.
	xScale, yScale := bgdef.XScale, bgdef.YScale
	if xScale == 0 && !bgdef.XScaleZero {
		xScale = 1 // built in code without one: read as 1, so written as 1
	}
	if yScale == 0 && !bgdef.YScaleZero {
		yScale = 1
	}
	if !bgdef.Hires || bgdef.XScaleWritten {
		if _, err := fmt.Fprintf(w, "xscale = %s\n", formatStageFloat(xScale)); err != nil {
			return fmt.Errorf("stage: writing xscale: %w", err)
		}
	}
	if !bgdef.Hires || bgdef.YScaleWritten {
		if _, err := fmt.Fprintf(w, "yscale = %s\n", formatStageFloat(yScale)); err != nil {
			return fmt.Errorf("stage: writing yscale: %w", err)
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

// writeCameraHeightKeys writes the "[Camera]" keys that move the camera
// vertically, each only when it differs from what Ikemen GO does without the
// key: a nil pointer is absent, and a zero or false is the default. An
// absent "tensionlow" or "cutlow" must stay absent, since writing either
// changes how the camera behaves.
func writeCameraHeightKeys(w io.Writer, b BGdef) error {
	lines := []struct {
		key     string
		written bool
		value   string
	}{
		{"tensionlow", b.TensionLow != nil, intPointerText(b.TensionLow)},
		{"tensionhigh", b.TensionHigh != 0, strconv.Itoa(b.TensionHigh)},
		{"overdrawhigh", b.OverdrawHigh != 0, strconv.Itoa(b.OverdrawHigh)},
		{"overdrawlow", b.OverdrawLow != 0, strconv.Itoa(b.OverdrawLow)},
		{"cuthigh", b.CutHigh != 0, strconv.Itoa(b.CutHigh)},
		{"cutlow", b.CutLow != nil, intPointerText(b.CutLow)},
		{"yscrollspeed", b.YScrollSpeed != nil, floatPointerText(b.YScrollSpeed)},
		{"lowestcap", b.LowestCap, "1"},
		{"zboundtop", b.ZBoundTop != 0, strconv.Itoa(b.ZBoundTop)},
		{"zboundbot", b.ZBoundBot != 0, strconv.Itoa(b.ZBoundBot)},
		{"autozoom", b.AutoZoom, "1"},
	}
	for _, line := range lines {
		if !line.written {
			continue
		}
		if _, err := fmt.Fprintf(w, "%s = %s\n", line.key, line.value); err != nil {
			return fmt.Errorf("stage: writing %s: %w", line.key, err)
		}
	}
	return nil
}

// writeCameraZoomKeys writes the "[Camera]" zoom and follow keys, each only
// when it differs from what Ikemen GO does without the key. An absent key
// must stay absent: under autozoom it selects another value than the default.
func writeCameraZoomKeys(w io.Writer, b BGdef) error {
	lines := []struct {
		key     string
		written bool
		value   string
	}{
		{"startzoom", b.StartZoom != nil, floatPointerText(b.StartZoom)},
		{"zoomanchor", b.ZoomAnchorBottom != nil, zoomAnchorText(b.ZoomAnchorBottom)},
		{"zoomindelay", b.ZoomInDelay != nil, floatPointerText(b.ZoomInDelay)},
		{"zoominspeed", b.ZoomInSpeed != nil, floatPointerText(b.ZoomInSpeed)},
		{"zoomoutspeed", b.ZoomOutSpeed != nil, floatPointerText(b.ZoomOutSpeed)},
		{"boundhighzoomdelta", b.BoundHighZoomDelta != nil, floatPointerText(b.BoundHighZoomDelta)},
		{"verticalfollowzoomdelta", b.VerticalFollowZoomDelta != 0, formatStageFloat(b.VerticalFollowZoomDelta)},
		{"tensionvel", b.TensionVel != nil, floatPointerText(b.TensionVel)},
		{"autocenter", b.AutoCenter, "1"},
	}
	for _, line := range lines {
		if !line.written {
			continue
		}
		if _, err := fmt.Fprintf(w, "%s = %s\n", line.key, line.value); err != nil {
			return fmt.Errorf("stage: writing %s: %w", line.key, err)
		}
	}
	return nil
}

// zoomAnchorText is the "zoomanchor" value for bottom: Ikemen GO compares it
// with "bottom" only, so any other word reads as the top.
func zoomAnchorText(bottom *bool) string {
	if bottom == nil || !*bottom {
		return "top"
	}
	return "bottom"
}

// intPointerText is the text of *n, or "" for nil.
func intPointerText(n *int) string {
	if n == nil {
		return ""
	}
	return strconv.Itoa(*n)
}

// floatPointerText is the text of *f, or "" for nil.
func floatPointerText(f *float64) string {
	if f == nil {
		return ""
	}
	return formatStageFloat(*f)
}

func writeCameraSection(w io.Writer, s Stage) error {
	if _, err := fmt.Fprintln(w, "[Camera]"); err != nil {
		return fmt.Errorf("stage: writing [Camera] header: %w", err)
	}
	fields := []struct {
		key   string
		value int
	}{
		{"boundleft", s.CameraBounds.Left},
		{"boundright", s.CameraBounds.Right},
		{"boundhigh", s.CameraBounds.High},
		{"boundlow", s.CameraBounds.Low},
		{"startx", s.BGdef.CameraStartX},
		{"starty", s.BGdef.CameraStartY},
		{"tension", s.BGdef.Tension},
	}
	for _, f := range fields {
		if _, err := fmt.Fprintf(w, "%s = %d\n", f.key, f.value); err != nil {
			return fmt.Errorf("stage: writing %s: %w", f.key, err)
		}
	}
	if s.BGdef.VerticalFollow != nil {
		if _, err := fmt.Fprintf(w, "verticalfollow = %s\n", formatStageFloat(*s.BGdef.VerticalFollow)); err != nil {
			return fmt.Errorf("stage: writing verticalfollow: %w", err)
		}
	}
	if s.BGdef.FloorTension != 0 {
		if _, err := fmt.Fprintf(w, "floortension = %d\n", s.BGdef.FloorTension); err != nil {
			return fmt.Errorf("stage: writing floortension: %w", err)
		}
	}
	if err := writeCameraHeightKeys(w, s.BGdef); err != nil {
		return err
	}
	if err := writeCameraZoomKeys(w, s.BGdef); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "zoomout = %s\n", formatStageFloat(s.BGdef.ZoomOut)); err != nil {
		return fmt.Errorf("stage: writing zoomout: %w", err)
	}
	if _, err := fmt.Fprintf(w, "zoomin = %s\n", formatStageFloat(s.BGdef.ZoomIn)); err != nil {
		return fmt.Errorf("stage: writing zoomin: %w", err)
	}
	if s.BGdef.ModelFile != "" {
		threeDFields := []struct {
			key          string
			value        float64
			defaultValue float64
			written      bool
		}{
			{"near", s.BGdef.Near, DefaultNear, s.Written3D.Near},
			{"far", s.BGdef.Far, DefaultFar, s.Written3D.Far},
			{"fov", s.BGdef.FOV, DefaultFOV, s.Written3D.FOV},
			{"yshift", s.BGdef.YShift, 0, s.Written3D.YShift},
		}
		for _, f := range threeDFields {
			if !f.written && f.value == f.defaultValue {
				continue
			}
			if _, err := fmt.Fprintf(w, "%s = %s\n", f.key, formatStageFloat(f.value)); err != nil {
				return fmt.Errorf("stage: writing %s: %w", f.key, err)
			}
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

// writeBoundSection writes [Bound] when the stage sets a screen margin.
func writeBoundSection(w io.Writer, b StageBoundaries) error {
	if b.ScreenLeft == nil && b.ScreenRight == nil {
		return nil
	}
	var sb strings.Builder
	sb.WriteString("[Bound]\n")
	if b.ScreenLeft != nil {
		fmt.Fprintf(&sb, "screenleft = %d\n", *b.ScreenLeft)
	}
	if b.ScreenRight != nil {
		fmt.Fprintf(&sb, "screenright = %d\n", *b.ScreenRight)
	}
	sb.WriteString("\n")
	if _, err := io.WriteString(w, sb.String()); err != nil {
		return fmt.Errorf("stage: writing [Bound]: %w", err)
	}
	return nil
}

// writePlayerStartKeys writes the "[PlayerInfo]" start keys that differ from
// the default Ikemen GO derives for them from the rest of the stage, so a
// stage that gave none gains none while an edited value is kept. The derived
// defaults of players 3 and up apply because Serialize always writes the
// section.
func writePlayerStartKeys(w io.Writer, s Stage) error {
	p := s.PlayerStarts
	// Parse always gives a spacing: an empty value is a stage built without
	// player starts, which keeps Ikemen GO's defaults.
	if p == (PlayerStarts{}) {
		return nil
	}
	width := s.BGdef.LocalCoordWidth
	if p.PartnerSpacing != scaleToLocalcoord(defaultPartnerSpacing, width) {
		if _, err := fmt.Fprintf(w, "partnerspacing = %d\n", p.PartnerSpacing); err != nil {
			return fmt.Errorf("stage: writing partnerspacing: %w", err)
		}
	}
	for i, start := range p.Players {
		def := defaultPlayerStart(p, i, width)
		keys := []struct {
			name         string
			value, wants int
		}{
			{"startx", start.X, def.X},
			{"starty", start.Y, def.Y},
			{"facing", start.Facing, def.Facing},
		}
		for _, k := range keys {
			if k.value == k.wants {
				continue
			}
			if _, err := fmt.Fprintf(w, "p%d%s = %d\n", i+1, k.name, k.value); err != nil {
				return fmt.Errorf("stage: writing p%d%s: %w", i+1, k.name, err)
			}
		}
	}
	return nil
}

func writePlayerInfoSection(w io.Writer, s Stage) error {
	bounds := s.StageBoundaries
	if _, err := fmt.Fprintln(w, "[PlayerInfo]"); err != nil {
		return fmt.Errorf("stage: writing [PlayerInfo] header: %w", err)
	}
	if _, err := fmt.Fprintf(w, "leftbound = %d\n", bounds.Left); err != nil {
		return fmt.Errorf("stage: writing leftbound: %w", err)
	}
	if _, err := fmt.Fprintf(w, "rightbound = %d\n", bounds.Right); err != nil {
		return fmt.Errorf("stage: writing rightbound: %w", err)
	}
	if err := writePlayerStartKeys(w, s); err != nil {
		return err
	}
	if s.BGdef.ModelFile != "" {
		if _, err := fmt.Fprintf(w, "topbound = %s\n", formatStageFloat(bounds.TopBound)); err != nil {
			return fmt.Errorf("stage: writing topbound: %w", err)
		}
		if _, err := fmt.Fprintf(w, "botbound = %s\n", formatStageFloat(bounds.BottomBound)); err != nil {
			return fmt.Errorf("stage: writing botbound: %w", err)
		}
		for i, z := range s.PlayerStartZ.fields() {
			// Players 3 and up start at the depth of player 1 or 2 without a key.
			if i >= 2 && *z == s.PlayerStartZ.defaultOf(i) {
				continue
			}
			if _, err := fmt.Fprintf(w, "p%dstartz = %d\n", i+1, *z); err != nil {
				return fmt.Errorf("stage: writing p%dstartz: %w", i+1, err)
			}
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

func writeBGElementSection(w io.Writer, el BGElement, stageRoundPos bool) error {
	if _, err := fmt.Fprintf(w, "[BG %s]\n", el.Name); err != nil {
		return fmt.Errorf("stage: writing [BG %s] header: %w", el.Name, err)
	}
	// An untyped element is only its header: Ikemen GO reads an absent type
	// as untyped and none of the other keys (src/stage.go:215-217 @ 54d4148a).
	if el.Type == BGElementUntyped {
		if _, err := fmt.Fprintln(w); err != nil {
			return fmt.Errorf("stage: writing section separator: %w", err)
		}
		return nil
	}
	if _, err := fmt.Fprintf(w, "type = %s\n", el.Type); err != nil {
		return fmt.Errorf("stage: writing type: %w", err)
	}
	if el.RoundPos != stageRoundPos {
		if _, err := fmt.Fprintf(w, "roundpos = %d\n", boolDigit(el.RoundPos)); err != nil {
			return fmt.Errorf("stage: writing [BG %s] roundpos: %w", el.Name, err)
		}
	}
	if el.ID != 0 {
		if _, err := fmt.Fprintf(w, "id = %d\n", el.ID); err != nil {
			return fmt.Errorf("stage: writing id: %w", err)
		}
	}
	if writesSprite(el) {
		if _, err := fmt.Fprintf(w, "spriteno = %d,%d\n", el.Sprite.Group, el.Sprite.Image); err != nil {
			return fmt.Errorf("stage: writing spriteno: %w", err)
		}
	}
	if writesAction(el) {
		if _, err := fmt.Fprintf(w, "actionno = %d\n", el.ActionNumber); err != nil {
			return fmt.Errorf("stage: writing actionno: %w", err)
		}
	}
	if _, err := fmt.Fprintf(w, "layerno = %d\n", el.LayerNo); err != nil {
		return fmt.Errorf("stage: writing layerno: %w", err)
	}
	if _, err := fmt.Fprintf(w, "start = %s,%s\n", formatStageFloat(el.StartX), formatStageFloat(el.StartY)); err != nil {
		return fmt.Errorf("stage: writing start: %w", err)
	}
	if el.PositionLink {
		if _, err := fmt.Fprintln(w, "positionlink = 1"); err != nil {
			return fmt.Errorf("stage: writing positionlink: %w", err)
		}
	}
	if _, err := fmt.Fprintf(w, "delta = %s,%s\n", formatStageFloat(el.DeltaX), formatStageFloat(el.DeltaY)); err != nil {
		return fmt.Errorf("stage: writing delta: %w", err)
	}
	if _, err := fmt.Fprintf(w, "tile = %d,%d\n", el.TileX, el.TileY); err != nil {
		return fmt.Errorf("stage: writing tile: %w", err)
	}
	if _, err := fmt.Fprintf(w, "tilespacing = %d,%d\n", el.TileSpacingX, el.TileSpacingY); err != nil {
		return fmt.Errorf("stage: writing tilespacing: %w", err)
	}
	scalePairs := []struct {
		key  string
		a, b float64
	}{
		{"scalestart", el.ScaleStartX, el.ScaleStartY},
		{"scaledelta", el.ScaleDeltaX, el.ScaleDeltaY},
		{"xscale", el.XScaleTop, el.XScaleBottom},
	}
	for _, p := range scalePairs {
		if _, err := fmt.Fprintf(w, "%s = %s,%s\n", p.key, formatStageFloat(p.a), formatStageFloat(p.b)); err != nil {
			return fmt.Errorf("stage: writing %s: %w", p.key, err)
		}
	}
	if err := writeBGElementWindowKeys(w, el); err != nil {
		return err
	}
	if err := writeBGVideoKeys(w, el); err != nil {
		return err
	}
	if err := writeBGElementBlendKeys(w, el); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing section separator: %w", err)
	}
	return nil
}

// writeBGElementWindowKeys writes el's "yscalestart" and "yscaledelta" and
// "width" (a parallax element only, the one type Ikemen GO reads them for),
// "zoomdelta", "velocity", "sin.x", "sin.y", "window" and "windowdelta", each only when it differs from the default: an absent window
// is not a written rectangle, since Ikemen GO ignores one with fewer than four
// values.
func writeBGElementWindowKeys(w io.Writer, el BGElement) error {
	if el.Type == BGElementParallax && el.YScaleStart != nil {
		if _, err := fmt.Fprintf(w, "yscalestart = %s\n", formatStageFloat(*el.YScaleStart)); err != nil {
			return fmt.Errorf("stage: writing yscalestart: %w", err)
		}
	}
	if el.Type == BGElementParallax && el.YScaleDelta != 0 {
		if _, err := fmt.Fprintf(w, "yscaledelta = %s\n", formatStageFloat(el.YScaleDelta)); err != nil {
			return fmt.Errorf("stage: writing yscaledelta: %w", err)
		}
	}
	if el.Type == BGElementParallax && (el.WidthTop != 0 || el.WidthBottom != 0) {
		if _, err := fmt.Fprintf(w, "width = %d,%d\n", el.WidthTop, el.WidthBottom); err != nil {
			return fmt.Errorf("stage: writing width: %w", err)
		}
	}
	if el.ZoomDelta != nil {
		if _, err := fmt.Fprintf(w, "zoomdelta = %s,%s\n", formatStageFloat(el.ZoomDelta[0]), formatStageFloat(el.ZoomDelta[1])); err != nil {
			return fmt.Errorf("stage: writing zoomdelta: %w", err)
		}
	}
	if el.VelocityX != 0 || el.VelocityY != 0 {
		if _, err := fmt.Fprintf(w, "velocity = %s,%s\n", formatStageFloat(el.VelocityX), formatStageFloat(el.VelocityY)); err != nil {
			return fmt.Errorf("stage: writing velocity: %w", err)
		}
	}
	for _, axis := range []struct {
		key  string
		sine *BGSine
	}{{"sin.x", el.SinX}, {"sin.y", el.SinY}} {
		if axis.sine == nil {
			continue
		}
		if _, err := fmt.Fprintf(w, "%s = %s,%d,%s\n", axis.key, formatStageFloat(axis.sine.Radius), axis.sine.LoopTime, formatStageFloat(axis.sine.Phase)); err != nil {
			return fmt.Errorf("stage: writing %s: %w", axis.key, err)
		}
	}
	if el.Window != nil {
		if _, err := fmt.Fprintf(w, "window = %d,%d,%d,%d\n", el.Window[0], el.Window[1], el.Window[2], el.Window[3]); err != nil {
			return fmt.Errorf("stage: writing window: %w", err)
		}
	}
	if el.MaskWindow != nil {
		if _, err := fmt.Fprintf(w, "maskwindow = %d,%d,%d,%d\n", el.MaskWindow[0], el.MaskWindow[1], el.MaskWindow[2], el.MaskWindow[3]); err != nil {
			return fmt.Errorf("stage: writing maskwindow: %w", err)
		}
	}
	if el.WindowDeltaX != 0 || el.WindowDeltaY != 0 {
		if _, err := fmt.Fprintf(w, "windowdelta = %s,%s\n", formatStageFloat(el.WindowDeltaX), formatStageFloat(el.WindowDeltaY)); err != nil {
			return fmt.Errorf("stage: writing windowdelta: %w", err)
		}
	}
	return nil
}

// hasSprite reports whether a sprite was read for el or chosen since: an
// element built in code (NoSprite false) or given a non-zero Sprite has one,
// while one read without spriteno keeps none until an editor clears NoSprite.
func hasSprite(el BGElement) bool {
	return !el.NoSprite || el.Sprite != (SpriteRef{})
}

// writesAction reports whether el's actionno line is written: for an anim
// element read with actionno or built in code (an anim read with only a
// spriteno has no action, src/stage.go:310-338 @ 54d4148a), and for a normal
// or parallax element whose ActionNumber is set, since Ikemen GO plays the
// action of a parallax element, or of a normal one without spriteno
// (src/stage.go:312-316 @ 54d4148a). Action 0 on a non-anim element cannot be
// told from an absent key and is not written. A dummy, video or untyped
// element never writes one, as Ikemen GO does not read it
// (src/stage.go:310, 215-217 @ 54d4148a).
func writesAction(el BGElement) bool {
	if !el.Type.readsSpriteAndAction() {
		return false
	}
	if el.Type == BGElementAnim {
		return !el.NoAction || el.ActionNumber != 0
	}
	return el.ActionNumber != 0
}

// writesSprite reports whether el's spriteno line is written: for a normal
// or parallax element that has a sprite (see hasSprite), so one read with
// neither spriteno nor actionno stays empty and draws nothing, and a normal
// one that plays an action, whose section had no spriteno, gets none: Ikemen
// GO plays the action of a normal element only when spriteno is absent
// (src/stage.go:312-323 @ 54d4148a). An anim element writes its spriteno only
// when it writes no actionno, as Ikemen GO reads spriteno only without an
// action (src/stage.go:310-338 @ 54d4148a). A dummy, video or untyped element
// never writes one.
func writesSprite(el BGElement) bool {
	if !el.Type.readsSpriteAndAction() {
		return false
	}
	if el.Type == BGElementAnim {
		return !writesAction(el) && hasSprite(el)
	}
	return hasSprite(el)
}

// writeBGAnimationBlocks writes one "[Begin Action N]" block per distinct
// action number actually referenced by an element that writes actionno (in
// first-reference order, not s.Animations' own randomized map-iteration
// order), skipping a referenced number with no matching s.Animations entry
// rather than erroring -- see .vibe/decisions/006.
func writeBGAnimationBlocks(w io.Writer, s Stage) error {
	written := make(map[int]bool)
	for _, el := range s.Elements {
		if !writesAction(el) || written[el.ActionNumber] {
			continue
		}
		anim, ok := s.Animations[el.ActionNumber]
		if !ok {
			continue
		}
		written[el.ActionNumber] = true
		if err := writeBGAnimationBlock(w, el.ActionNumber, anim); err != nil {
			return err
		}
	}
	return nil
}

// writeBGAnimationBlock writes one "[Begin Action N]" block: a frame line
// per BGAnimFrame, its Interpolate lines and a "Loopstart" marker only when
// LoopStart is non-zero, mirroring character/air's own Serialize
// convention for the identical underlying syntax.
func writeBGAnimationBlock(w io.Writer, actionNumber int, anim BGAnimation) error {
	if _, err := fmt.Fprintf(w, "[Begin Action %d]\n", actionNumber); err != nil {
		return fmt.Errorf("stage: writing action %d header: %w", actionNumber, err)
	}

	for i, frame := range anim.Frames {
		if anim.LoopStart != 0 && anim.LoopStart == i {
			if _, err := fmt.Fprintln(w, "Loopstart"); err != nil {
				return fmt.Errorf("stage: writing Loopstart marker for action %d: %w", actionNumber, err)
			}
		}
		if err := writeInterpolateLines(w, actionNumber, anim, i); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%d,%d, %d,%d, %d%s\n", frame.Sprite.Group, frame.Sprite.Image, frame.OffsetX, frame.OffsetY, frame.Time, frameSuffix(frame)); err != nil {
			return fmt.Errorf("stage: writing action %d frame %d: %w", actionNumber, i, err)
		}
	}

	// LoopStart may point past the last frame; that marker has no frame
	// line to precede, so it's written once the frame loop above is done.
	if anim.LoopStart != 0 && anim.LoopStart == len(anim.Frames) {
		if _, err := fmt.Fprintln(w, "Loopstart"); err != nil {
			return fmt.Errorf("stage: writing Loopstart marker for action %d: %w", actionNumber, err)
		}
	}

	if _, err := fmt.Fprintln(w); err != nil {
		return fmt.Errorf("stage: writing action %d separator: %w", actionNumber, err)
	}
	return nil
}

// writeInterpolateLines writes the Interpolate lines that stand before frame.
func writeInterpolateLines(w io.Writer, actionNumber int, anim BGAnimation, frame int) error {
	for _, directive := range anim.interpolateLines() {
		if !slices.Contains(*directive.frames, frame) {
			continue
		}
		if _, err := fmt.Fprintln(w, directive.word); err != nil {
			return fmt.Errorf("stage: writing %s for action %d: %w", directive.word, actionNumber, err)
		}
	}
	return nil
}

// frameSuffix is what a frame line ends with after its time: the flip letters,
// the blend, the scale and the angle, up to the last one the frame has.
func frameSuffix(frame BGAnimFrame) string {
	flips := ""
	if frame.FlipH {
		flips += "H"
	}
	if frame.FlipV {
		flips += "V"
	}
	fields := []string{flips, frame.Blend, frame.ScaleX, frame.ScaleY, frame.Angle}
	for len(fields) > 0 && fields[len(fields)-1] == "" {
		fields = fields[:len(fields)-1]
	}
	suffix := ""
	for _, field := range fields {
		suffix += ", " + field
	}
	return suffix
}

// writeBGVideoKeys writes a video element's keys, each only when the element
// has it: an absent key stays absent.
func writeBGVideoKeys(w io.Writer, el BGElement) error {
	v := el.Video
	if v == nil || el.Type != BGElementVideo {
		return nil
	}
	var lines []string
	if v.Path != "" {
		lines = append(lines, "path = "+v.Path)
	}
	if v.Volume != nil {
		lines = append(lines, fmt.Sprintf("volume = %d", *v.Volume))
	}
	if v.ScaleMode != nil {
		lines = append(lines, "scalemode = "+*v.ScaleMode)
	}
	if v.ScaleFilter != nil {
		lines = append(lines, "scalefilter = "+*v.ScaleFilter)
	}
	if v.Loop != nil {
		lines = append(lines, fmt.Sprintf("loop = %d", boolDigit(*v.Loop)))
	}
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return fmt.Errorf("stage: writing video key: %w", err)
		}
	}
	return nil
}

// writeBGElementBlendKeys writes el's "trans", "alpha" and "mask", each only
// when the element has it: an absent key stays absent.
func writeBGElementBlendKeys(w io.Writer, el BGElement) error {
	if el.Trans != nil {
		if _, err := fmt.Fprintf(w, "trans = %s\n", *el.Trans); err != nil {
			return fmt.Errorf("stage: writing trans: %w", err)
		}
	}
	if el.Alpha != nil {
		if _, err := fmt.Fprintf(w, "alpha = %d,%d\n", el.Alpha[0], el.Alpha[1]); err != nil {
			return fmt.Errorf("stage: writing alpha: %w", err)
		}
	}
	if el.Mask != nil {
		if _, err := fmt.Fprintf(w, "mask = %d\n", *el.Mask); err != nil {
			return fmt.Errorf("stage: writing mask: %w", err)
		}
	}
	return nil
}

// formatStageFloat formats f without a trailing ".0" for whole numbers
// (matching common .def authoring style, e.g. "1" rather than "1.0") and
// never with an exponent, which atof would read back as a different number
// when the exponent is negative and the number signed.
func formatStageFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// writeImageSections writes "[Shadow]" and "[Reflection]" with the keys whose
// value is not Ikemen GO's default, and no section when there is none, so a
// stage that wrote neither gains neither.
func writeImageSections(w io.Writer, s Stage) error {
	for _, sec := range imageSections(s) {
		keys := sec.differing()
		if len(keys) == 0 {
			continue
		}
		var b strings.Builder
		b.WriteString("[" + sec.header + "]\n")
		for _, k := range keys {
			b.WriteString(k.key + " = " + k.value + "\n")
		}
		b.WriteString("\n")
		if _, err := io.WriteString(w, b.String()); err != nil {
			return fmt.Errorf("stage: writing [%s]: %w", sec.header, err)
		}
	}
	return nil
}
