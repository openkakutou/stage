package stage

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// fieldRow is one edit of one model field, with the exact change the saved
// bytes must show: old is the text of the fixture that must go and new the
// text that must take its place ("" when the lines go away).
type fieldRow struct {
	path string
	edit func(*Stage)
	old  string
	new  string
	in   string // the section the lines are in, when other sections hold the same lines
}

// imageKeyRow is one key of a [Shadow] or [Reflection] section: the line in
// the fixture, the line after the edit, and the edit.
type imageKeyRow struct {
	path string // below the image: "Color.R"
	old  string
	new  string
	edit func(*FighterImage)
}

var paramOld = [16]string{"0.5", "1", "1.5", "2", "2.5", "3", "3.5", "4", "4.5", "5", "5.5", "6", "6.5", "7", "7.5", "8"}
var paramNew = [16]string{"10.5", "11", "11.5", "12", "12.5", "13", "13.5", "14", "14.5", "15", "15.5", "16", "16.5", "17", "17.5", "18"}

func imageKeyRows() []imageKeyRow {
	rows := []imageKeyRow{
		{"Intensity", "intensity = 100\n", "intensity = 110\n", func(i *FighterImage) { i.Intensity = 110 }},
		{"Color.R", "color = 10, 20, 30\n", "color = 11, 20, 30\n", func(i *FighterImage) { i.Color.R = 11 }},
		{"Color.G", "color = 10, 20, 30\n", "color = 10, 21, 30\n", func(i *FighterImage) { i.Color.G = 21 }},
		{"Color.B", "color = 10, 20, 30\n", "color = 10, 20, 31\n", func(i *FighterImage) { i.Color.B = 31 }},
		{"XScale", "xscale = 2\n", "xscale = 3\n", func(i *FighterImage) { i.XScale = 3 }},
		{"YScale", "yscale = 3 ; tall\n", "yscale = 4 ; tall\n", func(i *FighterImage) { i.YScale = 4 }},
		{"FadeEnd", "fade.range = 5, 6\n", "fade.range = 7, 6\n", func(i *FighterImage) { i.FadeEnd = 7 }},
		{"FadeBegin", "fade.range = 5, 6\n", "fade.range = 5, 8\n", func(i *FighterImage) { i.FadeBegin = 8 }},
		{"XShear", "xshear = 0.5\n", "xshear = 0.6\n", func(i *FighterImage) { i.XShear = 0.6 }},
		{"Angle", "angle = 10\n", "angle = 11\n", func(i *FighterImage) { i.Angle = 11 }},
		{"XAngle", "xangle = 12\n", "xangle = 13\n", func(i *FighterImage) { i.XAngle = 13 }},
		{"YAngle", "yangle = 14\n", "yangle = 15\n", func(i *FighterImage) { i.YAngle = 15 }},
		{"FocalLength", "focallength = 300\n", "focallength = 310\n", func(i *FighterImage) { i.FocalLength = 310 }},
		{"Projection", "projection = perspective\n", "projection = perspective2\n", func(i *FighterImage) { i.Projection = ProjectionPerspective2 }},
		{"OffsetX", "offset = 1, 2\n", "offset = 3, 2\n", func(i *FighterImage) { i.OffsetX = 3 }},
		{"OffsetY", "offset = 1, 2\n", "offset = 1, 4\n", func(i *FighterImage) { i.OffsetY = 4 }},
		{"Window[0]", "window = 1, 2, 3, 4\n", "window = 5, 2, 3, 4\n", func(i *FighterImage) { i.Window[0] = 5 }},
		{"Window[1]", "window = 1, 2, 3, 4\n", "window = 1, 6, 3, 4\n", func(i *FighterImage) { i.Window[1] = 6 }},
		{"Window[2]", "window = 1, 2, 3, 4\n", "window = 1, 2, 7, 4\n", func(i *FighterImage) { i.Window[2] = 7 }},
		{"Window[3]", "window = 1, 2, 3, 4\n", "window = 1, 2, 3, 8\n", func(i *FighterImage) { i.Window[3] = 8 }},
		{"YDelta", "ydelta = 2\n", "ydelta = 2.5\n", func(i *FighterImage) { i.YDelta = 2.5 }},
		{"Shader.Name", "shader.name = \"myshader\"\n", "shader.name = \"other\"\n", func(i *FighterImage) { i.Shader.Name = "other" }},
		{"Shader.Textures[0].Anim", "shader.tex1.anim = 5\n", "shader.tex1.anim = 6\n", func(i *FighterImage) { i.Shader.Textures[0].Anim = 6 }},
		{"Shader.Textures[0].Sprite.Group", "shader.tex1.spr = 3, 4\n", "shader.tex1.spr = 7, 4\n", func(i *FighterImage) { i.Shader.Textures[0].Sprite.Group = 7 }},
		{"Shader.Textures[0].Sprite.Image", "shader.tex1.spr = 3, 4\n", "shader.tex1.spr = 3, 8\n", func(i *FighterImage) { i.Shader.Textures[0].Sprite.Image = 8 }},
		{"Shader.Textures[1].Anim", "shader.tex2.anim = 7\n", "shader.tex2.anim = 8\n", func(i *FighterImage) { i.Shader.Textures[1].Anim = 8 }},
		{"Shader.Textures[1].Sprite.Group", "shader.tex2.spr = 5, 6\n", "shader.tex2.spr = 9, 6\n", func(i *FighterImage) { i.Shader.Textures[1].Sprite.Group = 9 }},
		{"Shader.Textures[1].Sprite.Image", "shader.tex2.spr = 5, 6\n", "shader.tex2.spr = 5, 10\n", func(i *FighterImage) { i.Shader.Textures[1].Sprite.Image = 10 }},
	}
	for n := range paramOld {
		n := n
		rows = append(rows, imageKeyRow{
			fmt.Sprintf("Shader.Params[%d]", n),
			fmt.Sprintf("shader.param%d = %s\n", n, paramOld[n]),
			fmt.Sprintf("shader.param%d = %s\n", n, paramNew[n]),
			func(i *FighterImage) { i.Shader.Params[n] = float64(n+1)*0.5 + 10 },
		})
	}
	return rows
}

// imageSectionText is the section text holding every key of imageKeyRows
// once, in the order of the rows.
func imageSectionText(header string) string {
	seen := map[string]bool{}
	text := "[" + header + "]\n"
	for _, row := range imageKeyRows() {
		if seen[row.old] {
			continue
		}
		seen[row.old] = true
		text += row.old
	}
	return text
}

func playerLines(n int) (x, y, facing, z string) {
	return fmt.Sprintf("p%dstartx = %d\n", n, 100+n),
		fmt.Sprintf("p%dstarty = %d\n", n, 20+n),
		fmt.Sprintf("p%dfacing = %d\n", n, 2+n),
		fmt.Sprintf("p%dstartz = %d\n", n, 40+n)
}

func playerInfoText() string {
	text := "[PlayerInfo]\npartnerspacing = 30\nleftbound = -900 ; left\nrightbound = 900\ntopbound = 5\nbotbound = 6\n"
	for n := 1; n <= 8; n++ {
		x, y, facing, z := playerLines(n)
		text += x + y + facing + z
	}
	return text
}

const fieldsFixtureTop = `; fixture: every key the model writes, odd spacing, comments
[Info]
name = "Test Stage" ; the name
displayname = Shown Name
author = Someone Else
mugenversion = 1.0 ; engine
ikemenversion = 1.0
round2def = stages/two.def
roundloop = 1
unknown = kept

[Music]
bgmusic = sound/theme.mp3 ; music
bgvolume = 100

[BGDef]
spr = stage.sff
model = stage.glb
bgclearcolor = 10, 20, 30
debugbg = 1

[Model]
offset = 1, 2, 3
scale = 1.5,1.5,1.5
environment = env.hdr
environmentintensity = 0.5

[StageInfo]
localcoord = 320, 240
zoffset = 200
zoffsetlink = 1
hires = 1
autoturn = 0
resetbg = 0 ; keep
xscale = 2
yscale = 2.5

[Constants]
Slowdown = 2 ; two

[Camera]
boundleft = -100 ; left
boundright =100
boundhigh = -50
boundlow = 10
startx = 3
starty = 4
tension=60
verticalfollow = 0.3
floortension = 7
tensionlow = 8
tensionhigh = 9
overdrawhigh = 11
overdrawlow = 12
cuthigh = 13
cutlow = 14
yscrollspeed = 1.5
lowestcap = 1
zboundtop = 15
zboundbot = 16
autozoom = 1
startzoom = 0.9
zoomanchor = bottom
zoomindelay = 20
zoominspeed = 0.5
zoomoutspeed = 0.6
boundhighzoomdelta = 0.7
verticalfollowzoomdelta = 0.1
tensionvel = 1.2
autocenter = 1
zoomout = 0.8
zoomin = 1.2
near = 0.1
far = 10000
fov = 40
yshift = 0

[Scaling]
depthtoscreen = 1
topz = 2
botz = 3
topscale = 4
botscale = 5

`

const fieldsFixtureBound = `
[Bound]
screenleft = 15
screenright = 16

; a section the model does not hold
[Unknown]
foo = bar ; zzz

`

const fieldsFixtureElements = `
[BG para]
type = parallax ; the type
id = 5
spriteno = 1, 2
layerno = 1
start = 10, 20
positionlink = 1
delta = 0.5, 0.6
tile = 1, 2
tilespacing = 3, 4
scalestart = 1.5, 1.6
scaledelta = 0.1, 0.2
xscale = 0.7, 0.8
yscalestart = 90
yscaledelta = 0.3
width = 100, 200
zoomdelta = 0.9, 0.95
velocity = 1.5, 2.5
sin.x = 10, 20, 30
sin.y = 11, 21, 31
window = 1, 2, 3, 4
maskwindow = 5, 6, 7, 8
windowdelta = 0.4, 0.5
trans = add
alpha = 100, 50
mask = 1

[BG anim]
type = anim
actionno = 9000

[BG zero]
type = normal
spriteno = 0, 0

[BG a0]
type = anim
actionno = 0

[BG sparse]
type = normal
spriteno = 1,1

[BG video]
type = video
path = a.mp4
volume = 50
scalemode = fit
scalefilter = bilinear
loop = 1

[Begin Action 9000]
0,0, 0,0, 5
1,0, 0,0, 5 ; second

[BGCtrlDef ctrls]
ctrlID = 5

[BGCtrl 1]
type = visible
time = 3
value = 0
`

func fieldsFixture() string {
	return fieldsFixtureTop + playerInfoText() + fieldsFixtureBound +
		imageSectionText("Shadow") + "\n" + imageSectionText("Reflection") + "layerno = -1\n" +
		fieldsFixtureElements
}

func row(path string, edit func(*Stage), old, new string, in ...string) fieldRow {
	r := fieldRow{path: path, edit: edit, old: old, new: new}
	if len(in) > 0 {
		r.in = in[0]
	}
	return r
}

func ptrTo[T any](v T) *T { return &v }

// stageFieldRows lists, for every field of Stage that Serialize writes, the
// edit of that field alone and the exact change it must make.
func stageFieldRows() []fieldRow {
	rows := []fieldRow{
		row("Name", func(s *Stage) { s.Name = "Other" }, "name = \"Test Stage\" ; the name\n", "name = \"Other\" ; the name\n"),
		row("Author", func(s *Stage) { s.Author = "Another" }, "author = Someone Else\n", "author = Another\n"),
		row("DisplayName", func(s *Stage) { s.DisplayName = "Other" }, "displayname = Shown Name\n", "displayname = Other\n"),
		row("MugenVersion", func(s *Stage) { s.MugenVersion = "1.1" }, "mugenversion = 1.0 ; engine\n", "mugenversion = 1.1 ; engine\n"),
		row("IkemenVersion", func(s *Stage) { s.IkemenVersion = "" }, "ikemenversion = 1.0\n", ""),
		row("BGdef.ClearColor.R", func(s *Stage) { s.BGdef.ClearColor.R = 11 }, "bgclearcolor = 10, 20, 30\n", "bgclearcolor = 11, 20, 30\n"),
		row("BGdef.ClearColor.G", func(s *Stage) { s.BGdef.ClearColor.G = 21 }, "bgclearcolor = 10, 20, 30\n", "bgclearcolor = 10, 21, 30\n"),
		row("BGdef.ClearColor.B", func(s *Stage) { s.BGdef.ClearColor = RGB{} }, "bgclearcolor = 10, 20, 30\n", ""),
		row("BGdef.DebugBG", func(s *Stage) { s.BGdef.DebugBG = false }, "debugbg = 1\n", ""),
		row("RoundDefs", func(s *Stage) { s.RoundDefs[0].File = "stages/three.def" }, "round2def = stages/two.def\n", "round2def = stages/three.def\n"),
		row("RoundLoop", func(s *Stage) { s.RoundLoop = false }, "roundloop = 1\n", ""),
		row("MusicFile", func(s *Stage) { s.MusicFile = "sound/new.mp3" }, "bgmusic = sound/theme.mp3 ; music\n", "bgmusic = sound/new.mp3 ; music\n"),
		row("BGdef.SpriteFile", func(s *Stage) { s.BGdef.SpriteFile = "other.sff" }, "spr = stage.sff\n", "spr = other.sff\n"),
		row("BGdef.ModelFile", func(s *Stage) { s.BGdef.ModelFile = "other.glb" }, "model = stage.glb\n", "model = other.glb\n"),
		row("Model.OffsetX", func(s *Stage) { s.Model.OffsetX = 9 }, "offset = 1, 2, 3\n", "offset = 9, 2, 3\n"),
		row("Model.OffsetY", func(s *Stage) { s.Model.OffsetY = 9 }, "offset = 1, 2, 3\n", "offset = 1, 9, 3\n"),
		row("Model.OffsetZ", func(s *Stage) { s.Model.OffsetZ = 9 }, "offset = 1, 2, 3\n", "offset = 1, 2, 9\n"),
		row("Model.ScaleX", func(s *Stage) { s.Model.ScaleX = 2 }, "scale = 1.5,1.5,1.5\n", "scale = 2,1.5,1.5\n"),
		row("Model.ScaleY", func(s *Stage) { s.Model.ScaleY = 2 }, "scale = 1.5,1.5,1.5\n", "scale = 1.5,2,1.5\n"),
		row("Model.ScaleZ", func(s *Stage) { s.Model.ScaleZ = 2 }, "scale = 1.5,1.5,1.5\n", "scale = 1.5,1.5,2\n"),
		row("Model.Environment", func(s *Stage) { s.Model.Environment = "sky.hdr" }, "environment = env.hdr\n", "environment = sky.hdr\n"),
		row("Model.EnvironmentIntensity", func(s *Stage) { s.Model.EnvironmentIntensity = 0.75 }, "environmentintensity = 0.5\n", "environmentintensity = 0.75\n"),
		row("BGdef.LocalCoordWidth", func(s *Stage) { s.BGdef.LocalCoordWidth = 640 }, "localcoord = 320, 240\n", "localcoord = 640, 240\n"),
		row("BGdef.LocalCoordHeight", func(s *Stage) { s.BGdef.LocalCoordHeight = 480 }, "localcoord = 320, 240\n", "localcoord = 320, 480\n"),
		row("BGdef.ZOffset", func(s *Stage) { s.BGdef.ZOffset = 210 }, "zoffset = 200\n", "zoffset = 210\n"),
		row("BGdef.ZOffsetLink", func(s *Stage) { s.BGdef.ZOffsetLink = ptrTo(2) }, "zoffsetlink = 1\n", "zoffsetlink = 2\n"),
		row("BGdef.Hires", func(s *Stage) {
			s.BGdef.Hires = false
			s.BGdef.XScaleWritten = false
			s.BGdef.YScaleWritten = false
		}, "hires = 1\n", ""),
		row("BGdef.AutoTurn", func(s *Stage) { s.BGdef.AutoTurn = nil }, "autoturn = 0\n", ""),
		row("BGdef.ResetBG", func(s *Stage) { s.BGdef.ResetBG = ptrTo(true) }, "resetbg = 0 ; keep\n", "resetbg = 1 ; keep\n"),
		row("Constants", func(s *Stage) { s.Constants["slowdown"] = 3.5 }, "Slowdown = 2 ; two\n", "Slowdown = 3.5 ; two\n"),
		row("BGdef.XScale", func(s *Stage) { s.BGdef.XScale = 3 }, "xscale = 2\n", "xscale = 3\n", "StageInfo"),
		row("BGdef.YScale", func(s *Stage) { s.BGdef.YScale = 3.5 }, "yscale = 2.5\n", "yscale = 3.5\n", "StageInfo"),
		row("BGdef.XScaleZero", func(s *Stage) {
			s.BGdef.XScaleZero = true
			s.BGdef.XScale = 0
		}, "xscale = 2\n", "xscale = 0\n", "StageInfo"),
		row("BGdef.YScaleZero", func(s *Stage) {
			s.BGdef.YScaleZero = true
			s.BGdef.YScale = 0
		}, "yscale = 2.5\n", "yscale = 0\n", "StageInfo"),
		row("BGdef.XScaleWritten", func(s *Stage) {
			s.BGdef.XScaleWritten = false
			s.BGdef.XScale = 1 // what Parse gives a stage whose xscale line is not there
		}, "xscale = 2\n", "", "StageInfo"),
		row("BGdef.YScaleWritten", func(s *Stage) {
			s.BGdef.YScaleWritten = false
			s.BGdef.YScale = 1
		}, "yscale = 2.5\n", "", "StageInfo"),
		row("CameraBounds.Left", func(s *Stage) { s.CameraBounds.Left = -110 }, "boundleft = -100 ; left\n", "boundleft = -110 ; left\n"),
		row("CameraBounds.Right", func(s *Stage) { s.CameraBounds.Right = 110 }, "boundright =100\n", "boundright =110\n"),
		row("CameraBounds.High", func(s *Stage) { s.CameraBounds.High = -60 }, "boundhigh = -50\n", "boundhigh = -60\n"),
		row("CameraBounds.Low", func(s *Stage) { s.CameraBounds.Low = 20 }, "boundlow = 10\n", "boundlow = 20\n"),
		row("BGdef.CameraStartX", func(s *Stage) { s.BGdef.CameraStartX = 5 }, "startx = 3\n", "startx = 5\n"),
		row("BGdef.CameraStartY", func(s *Stage) { s.BGdef.CameraStartY = 6 }, "starty = 4\n", "starty = 6\n"),
		row("BGdef.Tension", func(s *Stage) { s.BGdef.Tension = 61 }, "tension=60\n", "tension=61\n"),
		row("BGdef.VerticalFollow", func(s *Stage) { s.BGdef.VerticalFollow = ptrTo(0.4) }, "verticalfollow = 0.3\n", "verticalfollow = 0.4\n"),
		row("BGdef.FloorTension", func(s *Stage) { s.BGdef.FloorTension = 8 }, "floortension = 7\n", "floortension = 8\n"),
		row("BGdef.TensionLow", func(s *Stage) { s.BGdef.TensionLow = ptrTo(9) }, "tensionlow = 8\n", "tensionlow = 9\n"),
		row("BGdef.TensionHigh", func(s *Stage) { s.BGdef.TensionHigh = 10 }, "tensionhigh = 9\n", "tensionhigh = 10\n"),
		row("BGdef.OverdrawHigh", func(s *Stage) { s.BGdef.OverdrawHigh = 21 }, "overdrawhigh = 11\n", "overdrawhigh = 21\n"),
		row("BGdef.OverdrawLow", func(s *Stage) { s.BGdef.OverdrawLow = 22 }, "overdrawlow = 12\n", "overdrawlow = 22\n"),
		row("BGdef.CutHigh", func(s *Stage) { s.BGdef.CutHigh = 23 }, "cuthigh = 13\n", "cuthigh = 23\n"),
		row("BGdef.CutLow", func(s *Stage) { s.BGdef.CutLow = ptrTo(24) }, "cutlow = 14\n", "cutlow = 24\n"),
		row("BGdef.YScrollSpeed", func(s *Stage) { s.BGdef.YScrollSpeed = ptrTo(2.5) }, "yscrollspeed = 1.5\n", "yscrollspeed = 2.5\n"),
		row("BGdef.LowestCap", func(s *Stage) { s.BGdef.LowestCap = false }, "lowestcap = 1\n", ""),
		row("BGdef.ZBoundTop", func(s *Stage) { s.BGdef.ZBoundTop = 25 }, "zboundtop = 15\n", "zboundtop = 25\n"),
		row("BGdef.ZBoundBot", func(s *Stage) { s.BGdef.ZBoundBot = 26 }, "zboundbot = 16\n", "zboundbot = 26\n"),
		row("BGdef.AutoZoom", func(s *Stage) { s.BGdef.AutoZoom = false }, "autozoom = 1\n", ""),
		row("BGdef.StartZoom", func(s *Stage) { s.BGdef.StartZoom = ptrTo(0.95) }, "startzoom = 0.9\n", "startzoom = 0.95\n"),
		row("BGdef.ZoomAnchorBottom", func(s *Stage) { s.BGdef.ZoomAnchorBottom = ptrTo(false) }, "zoomanchor = bottom\n", "zoomanchor = top\n"),
		row("BGdef.ZoomInDelay", func(s *Stage) { s.BGdef.ZoomInDelay = ptrTo(21.0) }, "zoomindelay = 20\n", "zoomindelay = 21\n"),
		row("BGdef.ZoomInSpeed", func(s *Stage) { s.BGdef.ZoomInSpeed = ptrTo(0.55) }, "zoominspeed = 0.5\n", "zoominspeed = 0.55\n"),
		row("BGdef.ZoomOutSpeed", func(s *Stage) { s.BGdef.ZoomOutSpeed = ptrTo(0.65) }, "zoomoutspeed = 0.6\n", "zoomoutspeed = 0.65\n"),
		row("BGdef.BoundHighZoomDelta", func(s *Stage) { s.BGdef.BoundHighZoomDelta = ptrTo(0.75) }, "boundhighzoomdelta = 0.7\n", "boundhighzoomdelta = 0.75\n"),
		row("BGdef.VerticalFollowZoomDelta", func(s *Stage) { s.BGdef.VerticalFollowZoomDelta = 0.15 }, "verticalfollowzoomdelta = 0.1\n", "verticalfollowzoomdelta = 0.15\n"),
		row("BGdef.TensionVel", func(s *Stage) { s.BGdef.TensionVel = ptrTo(1.3) }, "tensionvel = 1.2\n", "tensionvel = 1.3\n"),
		row("BGdef.AutoCenter", func(s *Stage) { s.BGdef.AutoCenter = false }, "autocenter = 1\n", ""),
		row("BGdef.ZoomOut", func(s *Stage) { s.BGdef.ZoomOut = 0.7 }, "zoomout = 0.8\n", "zoomout = 0.7\n"),
		row("BGdef.ZoomIn", func(s *Stage) { s.BGdef.ZoomIn = 1.3 }, "zoomin = 1.2\n", "zoomin = 1.3\n"),
		row("BGdef.Near", func(s *Stage) { s.BGdef.Near = 0.2 }, "near = 0.1\n", "near = 0.2\n"),
		row("BGdef.Far", func(s *Stage) { s.BGdef.Far = 5000 }, "far = 10000\n", "far = 5000\n"),
		row("BGdef.FOV", func(s *Stage) { s.BGdef.FOV = 50 }, "fov = 40\n", "fov = 50\n"),
		row("BGdef.YShift", func(s *Stage) { s.BGdef.YShift = 0.1 }, "yshift = 0\n", "yshift = 0.1\n"),
		row("Written3D.Near", func(s *Stage) { s.Written3D.Near = false }, "near = 0.1\n", ""),
		row("Written3D.Far", func(s *Stage) { s.Written3D.Far = false }, "far = 10000\n", ""),
		row("Written3D.FOV", func(s *Stage) { s.Written3D.FOV = false }, "fov = 40\n", ""),
		row("Written3D.YShift", func(s *Stage) { s.Written3D.YShift = false }, "yshift = 0\n", ""),
		row("Scaling.DepthToScreen", func(s *Stage) { s.Scaling.DepthToScreen = 9 }, "depthtoscreen = 1\n", "depthtoscreen = 9\n"),
		row("Scaling.TopZ", func(s *Stage) { s.Scaling.TopZ = 9 }, "topz = 2\n", "topz = 9\n"),
		row("Scaling.BottomZ", func(s *Stage) { s.Scaling.BottomZ = 9 }, "botz = 3\n", "botz = 9\n"),
		row("Scaling.TopScale", func(s *Stage) { s.Scaling.TopScale = 9 }, "topscale = 4\n", "topscale = 9\n"),
		row("Scaling.BottomScale", func(s *Stage) { s.Scaling.BottomScale = 9 }, "botscale = 5\n", "botscale = 9\n"),
		row("PlayerStarts.PartnerSpacing", func(s *Stage) { s.PlayerStarts.PartnerSpacing = 31 }, "partnerspacing = 30\n", "partnerspacing = 31\n"),
		row("StageBoundaries.Left", func(s *Stage) { s.StageBoundaries.Left = -910 }, "leftbound = -900 ; left\n", "leftbound = -910 ; left\n"),
		row("StageBoundaries.Right", func(s *Stage) { s.StageBoundaries.Right = 910 }, "rightbound = 900\n", "rightbound = 910\n"),
		row("StageBoundaries.TopBound", func(s *Stage) { s.StageBoundaries.TopBound = 7 }, "topbound = 5\n", "topbound = 7\n"),
		row("StageBoundaries.BottomBound", func(s *Stage) { s.StageBoundaries.BottomBound = 8 }, "botbound = 6\n", "botbound = 8\n"),
		row("StageBoundaries.ScreenLeft", func(s *Stage) { s.StageBoundaries.ScreenLeft = ptrTo(17) }, "screenleft = 15\n", "screenleft = 17\n"),
		row("StageBoundaries.ScreenRight", func(s *Stage) { s.StageBoundaries.ScreenRight = ptrTo(18) }, "screenright = 16\n", "screenright = 18\n"),
	}
	for n := 1; n <= 8; n++ {
		n := n
		x, y, facing, z := playerLines(n)
		rows = append(rows,
			row(fmt.Sprintf("PlayerStarts.Players[%d].X", n-1), func(s *Stage) { s.PlayerStarts.Players[n-1].X = 200 + n }, x, fmt.Sprintf("p%dstartx = %d\n", n, 200+n)),
			row(fmt.Sprintf("PlayerStarts.Players[%d].Y", n-1), func(s *Stage) { s.PlayerStarts.Players[n-1].Y = 60 + n }, y, fmt.Sprintf("p%dstarty = %d\n", n, 60+n)),
			row(fmt.Sprintf("PlayerStarts.Players[%d].Facing", n-1), func(s *Stage) { s.PlayerStarts.Players[n-1].Facing = 20 + n }, facing, fmt.Sprintf("p%dfacing = %d\n", n, 20+n)),
			row(fmt.Sprintf("PlayerStartZ.P%d", n), func(s *Stage) { setPlayerStartZ(&s.PlayerStartZ, n, 80+n) }, z, fmt.Sprintf("p%dstartz = %d\n", n, 80+n)),
		)
	}
	for _, ir := range imageKeyRows() {
		ir := ir
		rows = append(rows,
			fieldRow{path: "Shadow." + ir.path, edit: func(s *Stage) { ir.edit(&s.Shadow) }, old: ir.old, new: ir.new, in: "Shadow"},
			fieldRow{path: "Reflection.FighterImage." + ir.path, edit: func(s *Stage) { ir.edit(&s.Reflection.FighterImage) }, old: ir.old, new: ir.new, in: "Reflection"},
		)
	}
	rows = append(rows, row("Reflection.LayerNo", func(s *Stage) { s.Reflection.LayerNo = 0 }, "layerno = -1\n", "", "Reflection")) // 0 is the default: no line
	return rows
}

func setPlayerStartZ(z *PlayerStartZ, n, value int) {
	fields := [8]*int{&z.P1, &z.P2, &z.P3, &z.P4, &z.P5, &z.P6, &z.P7, &z.P8}
	*fields[n-1] = value
}

// replaceIn is the fixture with the row's old text replaced by its new text, in
// row's section when it names one. It fails the test when the old text is not
// there exactly once.
func replaceIn(t *testing.T, text string, edit fieldRow) string {
	t.Helper()
	start, stop := 0, len(text)
	if edit.in != "" {
		start = strings.Index(text, "["+edit.in+"]\n")
		if start < 0 {
			t.Fatalf("test setup: no [%s] in the fixture", edit.in)
		}
		next := strings.Index(text[start+1:], "\n[")
		if next >= 0 {
			stop = start + 1 + next + 1
		}
	}
	body := text[start:stop]
	if strings.Count(body, edit.old) != 1 {
		t.Fatalf("test setup: %q is in %q %d times", edit.old, edit.in, strings.Count(body, edit.old))
	}
	return text[:start] + strings.Replace(body, edit.old, edit.new, 1) + text[stop:]
}

func TestSerializeDef_EachModelFieldEditedAlone_ChangesOnlyItsLines(t *testing.T) {
	fixture := fieldsFixture()
	for _, edit := range stageFieldRows() {
		edit := edit
		t.Run(edit.path, func(t *testing.T) {
			s := mustParseString(t, fixture)
			edit.edit(&s)
			got, err := SerializeDef([]byte(fixture), s)
			if err != nil {
				t.Fatalf("SerializeDef: %v", err)
			}
			want := replaceIn(t, fixture, edit)
			if string(got) != want {
				t.Errorf("unexpected bytes\n--- got ---\n%s\n--- want ---\n%s", got, want)
			}
		})
	}
}

// leafPaths lists the paths of the fields below t that hold one value, with
// array elements spelled out; a slice or map is one leaf.
func leafPaths(t reflect.Type, prefix string) []string {
	switch t.Kind() {
	case reflect.Struct:
		var out []string
		for i := 0; i < t.NumField(); i++ {
			name := t.Field(i).Name
			if prefix != "" {
				name = prefix + "." + name
			}
			out = append(out, leafPaths(t.Field(i).Type, name)...)
		}
		return out
	case reflect.Array:
		var out []string
		for i := 0; i < t.Len(); i++ {
			out = append(out, leafPaths(t.Elem(), fmt.Sprintf("%s[%d]", prefix, i))...)
		}
		return out
	case reflect.Ptr:
		return leafPaths(t.Elem(), prefix)
	}
	return []string{prefix}
}

// flagRows are the fields that only say whether a section is there, edited on
// fixtures where the flag alone decides.
func flagRows() []struct {
	row     fieldRow
	fixture string
	want    string
} {
	return []struct {
		row     fieldRow
		fixture string
		want    string
	}{
		{fieldRow{path: "Written3D.ModelSection", edit: func(s *Stage) { s.Written3D.ModelSection = false }},
			"[BGDef]\nmodel = m.glb\n\n[Model]\nenvironmentintensity = 0\n\n[Camera]\nboundleft = 1\n",
			"[BGDef]\nmodel = m.glb\n\n[Camera]\nboundleft = 1\n"},
		{fieldRow{path: "Written3D.ModelOffset", edit: func(s *Stage) { s.Written3D.ModelOffset = false }},
			"[BGDef]\nmodel = m.glb\n\n[Model]\noffset = 0, 0, 0\nscale = 2,2,2\n",
			"[BGDef]\nmodel = m.glb\n\n[Model]\nscale = 2,2,2\n"},
		{fieldRow{path: "Written3D.ModelScale", edit: func(s *Stage) { s.Written3D.ModelScale = false }},
			"[BGDef]\nmodel = m.glb\n\n[Model]\noffset = 1, 2, 3\nscale = 1, 1, 1\n",
			"[BGDef]\nmodel = m.glb\n\n[Model]\noffset = 1, 2, 3\n"},
	}
}

func TestSerializeDef_FlagsThatOnlyDecideWhetherALineIsThere_RemoveIt(t *testing.T) {
	for _, c := range flagRows() {
		c := c
		t.Run(c.row.path, func(t *testing.T) {
			s := mustParseString(t, c.fixture)
			c.row.edit(&s)
			got, err := SerializeDef([]byte(c.fixture), s)
			if err != nil {
				t.Fatalf("SerializeDef: %v", err)
			}
			if string(got) != c.want {
				t.Errorf("unexpected bytes\n--- got ---\n%q\n--- want ---\n%q", got, c.want)
			}
		})
	}
}

func TestSerializeDef_FieldTable_CoversEveryFieldOfStage(t *testing.T) {
	covered := map[string]bool{}
	for _, edit := range stageFieldRows() {
		covered[edit.path] = true
	}
	for _, c := range flagRows() {
		covered[c.row.path] = true
	}
	// The collections have their own tests (elements, animations, controllers);
	// ResolvedZOffset is worked out by Parse from other fields.
	elsewhere := map[string]bool{"Elements": true, "Animations": true, "BGCtrlDefs": true, "BGdef.ResolvedZOffset": true, "BGdef.RoundPos": true}
	for _, path := range leafPaths(reflect.TypeOf(Stage{}), "") {
		if !covered[path] && !elsewhere[path] {
			t.Errorf("no edit of %s in the field table", path)
		}
	}
}

// elementRow is a row of the element table: the edit of one field of
// Elements[index] of the fixture.
func elementRow(index int, path string, edit func(*BGElement), old, new, in string) fieldRow {
	return fieldRow{path: path, edit: func(s *Stage) { edit(&s.Elements[index]) }, old: old, new: new, in: in}
}

func elementFieldRows() []fieldRow {
	const para = "BG para"
	return []fieldRow{
		elementRow(0, "Name", func(e *BGElement) { e.Name = "renamed" }, "[BG para]\n", "[BG renamed]\n", ""),
		elementRow(0, "ID", func(e *BGElement) { e.ID = 6 }, "id = 5\n", "id = 6\n", para),
		elementRow(0, "Sprite.Group", func(e *BGElement) { e.Sprite.Group = 7 }, "spriteno = 1, 2\n", "spriteno = 7, 2\n", para),
		elementRow(0, "Sprite.Image", func(e *BGElement) { e.Sprite.Image = 8 }, "spriteno = 1, 2\n", "spriteno = 1, 8\n", para),
		elementRow(0, "LayerNo", func(e *BGElement) { e.LayerNo = 2 }, "layerno = 1\n", "layerno = 2\n", para),
		elementRow(0, "StartX", func(e *BGElement) { e.StartX = 11 }, "start = 10, 20\n", "start = 11, 20\n", para),
		elementRow(0, "StartY", func(e *BGElement) { e.StartY = 21 }, "start = 10, 20\n", "start = 10, 21\n", para),
		elementRow(0, "DeltaX", func(e *BGElement) { e.DeltaX = 0.75 }, "delta = 0.5, 0.6\n", "delta = 0.75, 0.6\n", para),
		elementRow(0, "DeltaY", func(e *BGElement) { e.DeltaY = 0.65 }, "delta = 0.5, 0.6\n", "delta = 0.5, 0.65\n", para),
		elementRow(0, "TileX", func(e *BGElement) { e.TileX = 3 }, "tile = 1, 2\n", "tile = 3, 2\n", para),
		elementRow(0, "TileY", func(e *BGElement) { e.TileY = 4 }, "tile = 1, 2\n", "tile = 1, 4\n", para),
		elementRow(0, "TileSpacingX", func(e *BGElement) { e.TileSpacingX = 5 }, "tilespacing = 3, 4\n", "tilespacing = 5, 4\n", para),
		elementRow(0, "TileSpacingY", func(e *BGElement) { e.TileSpacingY = 6 }, "tilespacing = 3, 4\n", "tilespacing = 3, 6\n", para),
		elementRow(0, "ScaleStartX", func(e *BGElement) { e.ScaleStartX = 1.75 }, "scalestart = 1.5, 1.6\n", "scalestart = 1.75, 1.6\n", para),
		elementRow(0, "ScaleStartY", func(e *BGElement) { e.ScaleStartY = 1.85 }, "scalestart = 1.5, 1.6\n", "scalestart = 1.5, 1.85\n", para),
		elementRow(0, "ScaleDeltaX", func(e *BGElement) { e.ScaleDeltaX = 0.15 }, "scaledelta = 0.1, 0.2\n", "scaledelta = 0.15, 0.2\n", para),
		elementRow(0, "ScaleDeltaY", func(e *BGElement) { e.ScaleDeltaY = 0.25 }, "scaledelta = 0.1, 0.2\n", "scaledelta = 0.1, 0.25\n", para),
		elementRow(0, "XScaleTop", func(e *BGElement) { e.XScaleTop = 0.75 }, "xscale = 0.7, 0.8\n", "xscale = 0.75, 0.8\n", para),
		elementRow(0, "XScaleBottom", func(e *BGElement) { e.XScaleBottom = 0.85 }, "xscale = 0.7, 0.8\n", "xscale = 0.7, 0.85\n", para),
		elementRow(0, "YScaleStart", func(e *BGElement) { e.YScaleStart = ptrTo(95.0) }, "yscalestart = 90\n", "yscalestart = 95\n", para),
		elementRow(0, "YScaleDelta", func(e *BGElement) { e.YScaleDelta = 0.35 }, "yscaledelta = 0.3\n", "yscaledelta = 0.35\n", para),
		elementRow(0, "WidthTop", func(e *BGElement) { e.WidthTop = 110 }, "width = 100, 200\n", "width = 110, 200\n", para),
		elementRow(0, "WidthBottom", func(e *BGElement) { e.WidthBottom = 210 }, "width = 100, 200\n", "width = 100, 210\n", para),
		elementRow(0, "ZoomDelta[0]", func(e *BGElement) { e.ZoomDelta[0] = 0.8 }, "zoomdelta = 0.9, 0.95\n", "zoomdelta = 0.8, 0.95\n", para),
		elementRow(0, "ZoomDelta[1]", func(e *BGElement) { e.ZoomDelta[1] = 0.85 }, "zoomdelta = 0.9, 0.95\n", "zoomdelta = 0.9, 0.85\n", para),
		elementRow(0, "VelocityX", func(e *BGElement) { e.VelocityX = 1.75 }, "velocity = 1.5, 2.5\n", "velocity = 1.75, 2.5\n", para),
		elementRow(0, "VelocityY", func(e *BGElement) { e.VelocityY = 2.75 }, "velocity = 1.5, 2.5\n", "velocity = 1.5, 2.75\n", para),
		elementRow(0, "SinX.Radius", func(e *BGElement) { e.SinX.Radius = 12 }, "sin.x = 10, 20, 30\n", "sin.x = 12, 20, 30\n", para),
		elementRow(0, "SinX.LoopTime", func(e *BGElement) { e.SinX.LoopTime = 25 }, "sin.x = 10, 20, 30\n", "sin.x = 10, 25, 30\n", para),
		elementRow(0, "SinX.Phase", func(e *BGElement) { e.SinX.Phase = 35 }, "sin.x = 10, 20, 30\n", "sin.x = 10, 20, 35\n", para),
		elementRow(0, "SinY.Radius", func(e *BGElement) { e.SinY.Radius = 13 }, "sin.y = 11, 21, 31\n", "sin.y = 13, 21, 31\n", para),
		elementRow(0, "SinY.LoopTime", func(e *BGElement) { e.SinY.LoopTime = 26 }, "sin.y = 11, 21, 31\n", "sin.y = 11, 26, 31\n", para),
		elementRow(0, "SinY.Phase", func(e *BGElement) { e.SinY.Phase = 36 }, "sin.y = 11, 21, 31\n", "sin.y = 11, 21, 36\n", para),
		elementRow(0, "Window[0]", func(e *BGElement) { e.Window[0] = 5 }, "window = 1, 2, 3, 4\n", "window = 5, 2, 3, 4\n", para),
		elementRow(0, "Window[1]", func(e *BGElement) { e.Window[1] = 6 }, "window = 1, 2, 3, 4\n", "window = 1, 6, 3, 4\n", para),
		elementRow(0, "Window[2]", func(e *BGElement) { e.Window[2] = 7 }, "window = 1, 2, 3, 4\n", "window = 1, 2, 7, 4\n", para),
		elementRow(0, "Window[3]", func(e *BGElement) { e.Window[3] = 8 }, "window = 1, 2, 3, 4\n", "window = 1, 2, 3, 8\n", para),
		elementRow(0, "PositionLink", func(e *BGElement) { e.PositionLink = false }, "positionlink = 1\n", "", para),
		elementRow(0, "MaskWindow[0]", func(e *BGElement) { e.MaskWindow[0] = 1 }, "maskwindow = 5, 6, 7, 8\n", "maskwindow = 1, 6, 7, 8\n", para),
		elementRow(0, "MaskWindow[1]", func(e *BGElement) { e.MaskWindow[1] = 1 }, "maskwindow = 5, 6, 7, 8\n", "maskwindow = 5, 1, 7, 8\n", para),
		elementRow(0, "MaskWindow[2]", func(e *BGElement) { e.MaskWindow[2] = 1 }, "maskwindow = 5, 6, 7, 8\n", "maskwindow = 5, 6, 1, 8\n", para),
		elementRow(0, "MaskWindow[3]", func(e *BGElement) { e.MaskWindow = nil }, "maskwindow = 5, 6, 7, 8\n", "", para),
		elementRow(0, "WindowDeltaX", func(e *BGElement) { e.WindowDeltaX = 0.45 }, "windowdelta = 0.4, 0.5\n", "windowdelta = 0.45, 0.5\n", para),
		elementRow(0, "WindowDeltaY", func(e *BGElement) { e.WindowDeltaY = 0.55 }, "windowdelta = 0.4, 0.5\n", "windowdelta = 0.4, 0.55\n", para),
		elementRow(0, "Trans", func(e *BGElement) { e.Trans = ptrTo("sub") }, "trans = add\n", "trans = sub\n", para),
		elementRow(0, "Alpha[0]", func(e *BGElement) { e.Alpha[0] = 110 }, "alpha = 100, 50\n", "alpha = 110, 50\n", para),
		elementRow(0, "Alpha[1]", func(e *BGElement) { e.Alpha[1] = 60 }, "alpha = 100, 50\n", "alpha = 100, 60\n", para),
		elementRow(0, "Mask", func(e *BGElement) { e.Mask = ptrTo(0) }, "mask = 1\n", "mask = 0\n", para),
		elementRow(5, "Video.Path", func(e *BGElement) { e.Video.Path = "b.webm" }, "path = a.mp4\n", "path = b.webm\n", "BG video"),
		elementRow(5, "Video.Volume", func(e *BGElement) { e.Video.Volume = ptrTo(70) }, "volume = 50\n", "volume = 70\n", "BG video"),
		elementRow(5, "Video.ScaleMode", func(e *BGElement) { e.Video.ScaleMode = ptrTo("zoomfill") }, "scalemode = fit\n", "scalemode = zoomfill\n", "BG video"),
		elementRow(5, "Video.ScaleFilter", func(e *BGElement) { e.Video.ScaleFilter = ptrTo("lanczos") }, "scalefilter = bilinear\n", "scalefilter = lanczos\n", "BG video"),
		elementRow(5, "Video.Loop", func(e *BGElement) { e.Video.Loop = ptrTo(false) }, "loop = 1\n", "loop = 0\n", "BG video"),
		elementRow(1, "ActionNumber", func(e *BGElement) { e.ActionNumber = 9001 }, "actionno = 9000\n", "actionno = 9001\n", "BG anim"),
		elementRow(2, "NoSprite", func(e *BGElement) { e.NoSprite = true }, "spriteno = 0, 0\n", "", "BG zero"),
		elementRow(3, "NoAction", func(e *BGElement) { e.NoAction = true }, "actionno = 0\n", "", "BG a0"),
		elementRow(2, "Type", func(e *BGElement) {
			e.Type = BGElementDummy
			e.NoSprite = true
			e.Sprite = SpriteRef{}
		}, "type = normal\nspriteno = 0, 0\n", "type = dummy\n", "BG zero"),
	}
}

func TestSerializeDef_EachElementFieldEditedAlone_ChangesOnlyItsLines(t *testing.T) {
	fixture := fieldsFixture()
	for _, edit := range elementFieldRows() {
		edit := edit
		t.Run(edit.path, func(t *testing.T) {
			s := mustParseString(t, fixture)
			edit.edit(&s)
			got, err := SerializeDef([]byte(fixture), s)
			if err != nil {
				t.Fatalf("SerializeDef: %v", err)
			}
			want := replaceIn(t, fixture, edit)
			if string(got) != want {
				t.Errorf("unexpected bytes\n--- got ---\n%s\n--- want ---\n%s", got, want)
			}
		})
	}
}

func TestSerializeDef_ElementTable_CoversEveryFieldOfBGElement(t *testing.T) {
	covered := map[string]bool{}
	for _, edit := range elementFieldRows() {
		covered[edit.path] = true
	}
	for _, path := range leafPaths(reflect.TypeOf(BGElement{}), "") {
		// RoundPos is worked out by Parse from the versions and keys (roundpos_test.go);
		// givenBlend is of a match (GiveBlend), and no file holds it.
		if !covered[path] && path != "RoundPos" && path != "roundPosKey" && !strings.HasPrefix(path, "givenBlend.") {
			t.Errorf("no edit of Elements[].%s in the element table", path)
		}
	}
}
