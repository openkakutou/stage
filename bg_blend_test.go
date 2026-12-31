package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// blendOf parses a one-element stage and resolves its blend with no animation
// (a static sprite), the way a viewer draws a layer without an action.
func blendOf(t *testing.T, section string) BGBlend {
	t.Helper()
	return ResolveBGBlend(firstElement(t, section), BGAnimation{}, 0)
}

func TestResolveBGBlend_LayerTransWords_GiveIkemenGOFactors(t *testing.T) {
	// stage.go:380-421 @ 54d4148a: the factors each word sets before "alpha".
	cases := []struct {
		trans    string
		mode     BGBlendMode
		src, dst int
	}{
		{"add", BGBlendAdd, 255, 255},
		{"add1", BGBlendAdd, 255, 128},
		{"addalpha", BGBlendAdd, 255, 0},
		{"sub", BGBlendSub, 255, 255},
		{"subadd", BGBlendSubAdd, 255, 255},
		{"none", BGBlendNone, 255, 0},
		{"default", BGBlendNone, 255, 0},
		{"ADD1", BGBlendAdd, 255, 128},
		{"AddAlpha", BGBlendAdd, 255, 0},
	}
	for _, c := range cases {
		got := blendOf(t, "[BG a]\ntype = normal\nspriteno = 0,0\ntrans = "+c.trans+"\n")
		if got.Mode != c.mode || got.Src != c.src || got.Dst != c.dst {
			t.Errorf("trans = %s: got %s %d,%d, want %s %d,%d", c.trans, got.Mode, got.Src, got.Dst, c.mode, c.src, c.dst)
		}
	}
}

func TestResolveBGBlend_UnknownOrAbbreviatedTrans_IsNotAnAddOrSub(t *testing.T) {
	// Ikemen GO accepts only the exact words (stage.go:423 returns an error
	// for any other); this library keeps the word and draws it opaque.
	for _, word := range []string{"a", "ad", "additive", "sub2", "s", "1"} {
		el := firstElement(t, "[BG a]\ntype = normal\nspriteno = 0,0\ntrans = "+word+"\nalpha = 10,20\n")
		if el.Trans == nil || *el.Trans != word {
			t.Errorf("trans = %q: Trans = %v, want the written word", word, el.Trans)
		}
		got := ResolveBGBlend(el, BGAnimation{}, 0)
		if got.Mode != BGBlendNone || got.Src != 255 || got.Dst != 0 {
			t.Errorf("trans = %q: got %s %d,%d, want none 255,0", word, got.Mode, got.Src, got.Dst)
		}
	}
}

func TestResolveBGBlend_Alpha_ReplacesTheDefaultsOfAddAndSub(t *testing.T) {
	// stage.go:424-433: alpha is read for add and sub (add1 and addalpha are
	// add) and each missing part keeps the trans word's default.
	cases := []struct {
		trans, alpha string
		src, dst     int
	}{
		{"add", "128,64", 128, 64},
		{"add", "128", 128, 255},
		{"add1", "128", 128, 127}, // 128 + 128 = 256 becomes 255
		{"addalpha", "128", 128, 0},
		{"addalpha", "100,50", 100, 50},
		{"sub", "100", 100, 255},
		{"add", ",70", 255, 70},
		{"add", "300,-5", 255, 0},
		{"add", "200,100", 200, 100},     // src + dst = 300: untouched
		{"addalpha", "156,100", 156, 99}, // src + dst = 256 becomes 255 (anim.go:990-993)
	}
	for _, c := range cases {
		got := blendOf(t, "[BG a]\ntype = normal\nspriteno = 0,0\ntrans = "+c.trans+"\nalpha = "+c.alpha+"\n")
		if got.Src != c.src || got.Dst != c.dst {
			t.Errorf("trans = %s, alpha = %s: got %d,%d, want %d,%d", c.trans, c.alpha, got.Src, got.Dst, c.src, c.dst)
		}
	}
}

func TestResolveBGBlend_AlphaBeforeTrans_StillAppliesToIt(t *testing.T) {
	got := blendOf(t, "[BG a]\ntype = normal\nspriteno = 0,0\nalpha = 90\ntrans = add\n")
	if got.Mode != BGBlendAdd || got.Src != 90 || got.Dst != 255 {
		t.Errorf("got %s %d,%d, want add 90,255", got.Mode, got.Src, got.Dst)
	}
}

func TestResolveBGBlend_AlphaIsIgnoredWithoutAnAddOrSubTrans(t *testing.T) {
	for _, trans := range []string{"trans = subadd\n", "trans = none\n", "trans = default\n", ""} {
		el := firstElement(t, "[BG a]\ntype = normal\nspriteno = 0,0\n"+trans+"alpha = 10,20\n")
		got := ResolveBGBlend(el, BGAnimation{}, 0)
		if trans == "trans = subadd\n" {
			if got.Mode != BGBlendSubAdd || got.Src != 255 || got.Dst != 255 {
				t.Errorf("subadd: got %s %d,%d, want subadd 255,255", got.Mode, got.Src, got.Dst)
			}
			continue
		}
		if got.Mode != BGBlendNone || got.Src != 255 || got.Dst != 0 {
			t.Errorf("%q: got %s %d,%d, want none 255,0", trans, got.Mode, got.Src, got.Dst)
		}
		if el.Alpha == nil {
			t.Errorf("%q: Alpha = nil, want the written values kept for a save", trans)
		}
	}
}

func TestParse_BlendKeysAbsent_StayNil(t *testing.T) {
	el := firstElement(t, "[BG a]\ntype = normal\nspriteno = 0,0\n")
	if el.Trans != nil || el.Alpha != nil || el.Mask != nil {
		t.Errorf("Trans, Alpha, Mask = %v, %v, %v, want all nil", el.Trans, el.Alpha, el.Mask)
	}
}

func TestParse_BlendKeysWritten_AreKeptAsWritten(t *testing.T) {
	el := firstElement(t, "[BG a]\ntype = normal\nspriteno = 0,0\ntrans = AddAlpha\nalpha = 300,-5\nmask = 1\n")
	if el.Trans == nil || *el.Trans != "AddAlpha" {
		t.Errorf("Trans = %v, want AddAlpha", el.Trans)
	}
	if el.Alpha == nil || *el.Alpha != [2]int{300, -5} {
		t.Errorf("Alpha = %v, want [300 -5], unclamped", el.Alpha)
	}
	if el.Mask == nil || *el.Mask != 1 {
		t.Errorf("Mask = %v, want 1", el.Mask)
	}
}

func TestParse_RepeatedTrans_KeepsTheFirst(t *testing.T) {
	got := blendOf(t, "[BG a]\ntype = normal\nspriteno = 0,0\ntrans = sub\ntrans = add\n")
	if got.Mode != BGBlendSub {
		t.Errorf("Mode = %s, want sub", got.Mode)
	}
}

func TestParse_BlendKeysOfAnUntypedElement_AreNotRead(t *testing.T) {
	el := firstElement(t, "[BG a]\ntrans = add\nalpha = 1,2\nmask = 1\n")
	if el.Trans != nil || el.Alpha != nil || el.Mask != nil {
		t.Errorf("an untyped element reads no key, got %v %v %v", el.Trans, el.Alpha, el.Mask)
	}
}

func TestResolveBGBlend_Mask_FollowsIkemenGO(t *testing.T) {
	// stage.go:331-338 (static sprite only), 384-408 (trans resets the mask
	// to 0 = colour 0 transparent), anim.go:346 (an action's own default).
	cases := []struct {
		name, section string
		want          bool
	}{
		{"static sprite without mask", "[BG a]\ntype = normal\nspriteno = 0,0\n", false},
		{"static sprite mask 1", "[BG a]\ntype = normal\nspriteno = 0,0\nmask = 1\n", true},
		{"static sprite mask 0", "[BG a]\ntype = normal\nspriteno = 0,0\nmask = 0\n", false},
		{"static sprite mask 0 with add", "[BG a]\ntype = normal\nspriteno = 0,0\nmask = 0\ntrans = add\n", true},
		{"static sprite with trans none", "[BG a]\ntype = normal\nspriteno = 0,0\ntrans = none\n", false},
		{"parallax sprite mask 5", "[BG a]\ntype = parallax\nspriteno = 0,0\nmask = 5\n", true},
		{"action ignores mask 0", "[BG a]\ntype = anim\nactionno = 1\nmask = 0\n", true},
		{"normal with spriteno ignores actionno", "[BG a]\ntype = normal\nspriteno = 0,0\nactionno = 1\n", false},
		{"normal with only actionno", "[BG a]\ntype = normal\nactionno = 1\n", true},
	}
	for _, c := range cases {
		if got := blendOf(t, c.section); got.Masked != c.want {
			t.Errorf("%s: Masked = %v, want %v", c.name, got.Masked, c.want)
		}
	}
}

func TestResolveBGBlend_DefaultLayer_TakesTheFramesOwnBlend(t *testing.T) {
	// anim.go:971-990: a layer left at default draws each frame as written.
	el := firstElement(t, "[BG a]\ntype = anim\nactionno = 1\n")
	anim := BGAnimation{Frames: []BGAnimFrame{
		{Sprite: SpriteRef{0, 0}, Time: 5},
		{Sprite: SpriteRef{0, 1}, Time: 5, Blend: "A"},
		{Sprite: SpriteRef{0, 2}, Time: 5, Blend: "AS64D192"},
		{Sprite: SpriteRef{0, 3}, Time: 5, Blend: "S"},
	}}
	cases := []struct {
		tick     int
		mode     BGBlendMode
		src, dst int
	}{
		{0, BGBlendNone, 255, 0},
		{5, BGBlendAdd, 255, 255},
		{10, BGBlendAdd, 64, 191},
		{15, BGBlendSub, 255, 255},
	}
	for _, c := range cases {
		got := ResolveBGBlend(el, anim, c.tick)
		if got.Mode != c.mode || got.Src != c.src || got.Dst != c.dst {
			t.Errorf("tick %d: got %s %d,%d, want %s %d,%d", c.tick, got.Mode, got.Src, got.Dst, c.mode, c.src, c.dst)
		}
	}
}

func TestResolveBGBlend_FrameBlendWords_FollowIkemenGO(t *testing.T) {
	// anim.go:127-175 @ 54d4148a, the order of the cases included.
	cases := []struct {
		blend    string
		mode     BGBlendMode
		src, dst int
	}{
		{"A", BGBlendAdd, 255, 255},
		{"a", BGBlendAdd, 255, 255},
		{"A1", BGBlendAdd, 255, 128},
		{"AS", BGBlendAdd, 0, 0},
		{"AS128", BGBlendAdd, 128, 0},
		{"AS128D40", BGBlendAdd, 128, 40},
		{"as300D400", BGBlendAdd, 255, 255},
		{"ASD40", BGBlendAdd, 0, 40},
		{"S", BGBlendSub, 255, 255},
		{"SS", BGBlendSub, 0, 255},
		{"SS100D20", BGBlendSub, 100, 20},
		{"SA", BGBlendSubAdd, 255, 255},
		{"SAS", BGBlendSubAdd, 0, 255},
		{"SAS50D60", BGBlendSubAdd, 50, 60},
		{"H A", BGBlendAdd, 255, 255}, // text before the first A or S is dropped
		{"AS156D100", BGBlendAdd, 156, 99},
		{"", BGBlendNone, 255, 0},
		{"X", BGBlendNone, 255, 0},
	}
	el := firstElement(t, "[BG a]\ntype = anim\nactionno = 1\n")
	for _, c := range cases {
		anim := BGAnimation{Frames: []BGAnimFrame{{Time: 5, Blend: c.blend}}}
		got := ResolveBGBlend(el, anim, 0)
		if got.Mode != c.mode || got.Src != c.src || got.Dst != c.dst {
			t.Errorf("frame %q: got %s %d,%d, want %s %d,%d", c.blend, got.Mode, got.Src, got.Dst, c.mode, c.src, c.dst)
		}
	}
}

func TestResolveBGBlend_LayerAddOrSub_OverridesTheFrame(t *testing.T) {
	el := firstElement(t, "[BG a]\ntype = anim\nactionno = 1\ntrans = sub\n")
	anim := BGAnimation{Frames: []BGAnimFrame{{Time: 5, Blend: "A"}}}
	got := ResolveBGBlend(el, anim, 0)
	if got.Mode != BGBlendSub || got.Src != 255 || got.Dst != 255 {
		t.Errorf("got %s %d,%d, want sub 255,255", got.Mode, got.Src, got.Dst)
	}
}

func TestResolveBGBlend_LayerNone_LetsTheFrameWin(t *testing.T) {
	// "none" reads as default (stage.go:408-414).
	el := firstElement(t, "[BG a]\ntype = anim\nactionno = 1\ntrans = none\n")
	anim := BGAnimation{Frames: []BGAnimFrame{{Time: 5, Blend: "A1"}}}
	got := ResolveBGBlend(el, anim, 0)
	if got.Mode != BGBlendAdd || got.Src != 255 || got.Dst != 128 {
		t.Errorf("got %s %d,%d, want add 255,128", got.Mode, got.Src, got.Dst)
	}
}

func TestParse_ActionFrameBlend_KeepsTheSeventhField(t *testing.T) {
	src := "[BG a]\ntype = anim\nactionno = 3\n\n[Begin Action 3]\n0,0, 0,0, 4\n0,1, 0,0, 4, , as128d64 ; faint\n1,0, 0,0, 4, H\n"
	s := mustParseString(t, src)
	frames := s.Animations[3].Frames
	if len(frames) != 3 {
		t.Fatalf("got %d frames, want 3", len(frames))
	}
	if frames[0].Blend != "" || frames[1].Blend != "as128d64" || frames[2].Blend != "" {
		t.Errorf("Blends = %q, %q, %q, want \"\", \"as128d64\", \"\"", frames[0].Blend, frames[1].Blend, frames[2].Blend)
	}
}

func TestSerialize_BlendKeys_RoundTripAndStayAbsent(t *testing.T) {
	src := "[Info]\nmugenversion = 1.1\n\n[BG a]\ntype = normal\nspriteno = 0,0\ntrans = add1\nalpha = 128,64\nmask = 1\n\n" +
		"[BG b]\ntype = normal\nspriteno = 0,1\n\n" +
		"[BG c]\ntype = anim\nactionno = 2\n\n[Begin Action 2]\n0,0, 0,0, 4, , a1\n"
	s := mustParseString(t, src)
	var buf bytes.Buffer
	if err := Serialize(&buf, s); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	again := mustParseString(t, out)
	if !equalJSON(t, s, again) {
		t.Errorf("a save does not read back the same:\n%s", out)
	}
	sections := strings.Split(out, "[BG ")
	for _, sec := range sections {
		if strings.HasPrefix(sec, "b]") && (strings.Contains(sec, "trans") || strings.Contains(sec, "alpha") || strings.Contains(sec, "mask")) {
			t.Errorf("element b wrote a blend key it did not have:\n%s", sec)
		}
	}
	if !strings.Contains(out, "trans = add1\n") || !strings.Contains(out, "alpha = 128,64\n") || !strings.Contains(out, "mask = 1\n") {
		t.Errorf("element a lost a blend key:\n%s", out)
	}
	if !strings.Contains(out, "0,0, 0,0, 4, , a1\n") {
		t.Errorf("the frame lost its blend:\n%s", out)
	}
}

func TestSerializeDef_UnmodifiedBlendedStage_IsByteExact(t *testing.T) {
	src := "[BG a]\ntype = normal\nspriteno = 0,0\nTrans = ADD\nalpha = 12\n"
	s := mustParseString(t, src)
	out, err := SerializeDef([]byte(src), s)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != src {
		t.Errorf("not byte-exact:\n%q", out)
	}
}

func equalJSON(t *testing.T, a, b Stage) bool {
	t.Helper()
	ja, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	jb, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Equal(ja, jb)
}

// A blend given in a match has its own factors for every mode, subadd too, whose "alpha" a file leaves unread.
func TestResolveBGBlend_ABlendGivenInAMatch(t *testing.T) {
	half := BGAnimation{Frames: []BGAnimFrame{{Time: -1, Blend: "A"}}}
	for _, c := range []struct {
		mode BGBlendMode
		want BGBlend
	}{
		{BGBlendSubAdd, BGBlend{BGBlendSubAdd, 128, 64, true}},
		{BGBlendNone, BGBlend{BGBlendNone, 128, 0, true}},
	} {
		el := firstElement(t, "[BG glow]\ntype = anim\nactionno = 1\ntrans = add\n")
		el.GiveBlend(c.mode, 128, 64)
		if got := ResolveBGBlend(el, half, 0); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.mode, got, c.want)
		}
	}
}
