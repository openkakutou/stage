package stage

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestParse_PlayerInfoStartKeys_ReadEachPlayer(t *testing.T) {
	src := "[PlayerInfo]\npartnerspacing = 30\n" +
		"p1startx = -90\np1starty = 5\np1facing = 1\np2startx = 95\np2starty = 6\np2facing = -1\n" +
		"p3startx = -150\np3starty = 7\np3facing = -1\np4startx = 150\np8startx = 400\np8facing = 1\n"
	s := mustParseString(t, src)
	p := s.PlayerStarts
	if p.PartnerSpacing != 30 {
		t.Errorf("PartnerSpacing = %d, want 30", p.PartnerSpacing)
	}
	want := map[int]PlayerStart{
		0: {X: -90, Y: 5, Facing: 1},
		1: {X: 95, Y: 6, Facing: -1},
		2: {X: -150, Y: 7, Facing: -1},
		7: {X: 400, Y: 6, Facing: 1},
	}
	for i, w := range want {
		if p.Players[i] != w {
			t.Errorf("Players[%d] = %+v, want %+v", i, p.Players[i], w)
		}
	}
	if p.Players[3].X != 150 {
		t.Errorf("Players[3].X = %d, want 150", p.Players[3].X)
	}
}

func TestParse_PlayerInfoWithoutStartKeys_AppliesIkemenDefaults(t *testing.T) {
	// stage.go:1161-1174 (p1 -70, p2 70, spacing 25) and 1351-1356 (the other
	// players follow p1 or p2 by the spacing and take its y; facing by side).
	// p1 and p2 have no facing default: it stays 0.
	p := mustParseString(t, "[PlayerInfo]\nleftbound = -1000\n").PlayerStarts
	if p.PartnerSpacing != 25 {
		t.Errorf("PartnerSpacing = %d, want 25", p.PartnerSpacing)
	}
	want := [8]PlayerStart{
		{X: -70}, {X: 70},
		{X: -95, Facing: 1}, {X: 95, Facing: -1},
		{X: -120, Facing: 1}, {X: 120, Facing: -1},
		{X: -145, Facing: 1}, {X: 145, Facing: -1},
	}
	if p.Players != want {
		t.Errorf("Players = %+v, want %+v", p.Players, want)
	}
}

func TestParse_PartnersFollowTheirLeadersWrittenValues(t *testing.T) {
	p := mustParseString(t, "[PlayerInfo]\npartnerspacing = 10\np1startx = -100\np1starty = 40\np2startx = 100\np2starty = 50\n").PlayerStarts
	if p.Players[2] != (PlayerStart{X: -110, Y: 40, Facing: 1}) || p.Players[3] != (PlayerStart{X: 110, Y: 50, Facing: -1}) {
		t.Errorf("partners = %+v / %+v, want {-110 40 1} / {110 50 -1}", p.Players[2], p.Players[3])
	}
	if p.Players[4].X != -120 || p.Players[5].X != 120 {
		t.Errorf("third partners X = %d/%d, want -120/120", p.Players[4].X, p.Players[5].X)
	}
}

func TestParse_NoPlayerInfoSection_OnlyPlayersOneAndTwoHaveDefaults(t *testing.T) {
	// The derived defaults of players 3 and up are set inside the section's
	// read (stage.go:1348-1356): without it they stay 0.
	p := mustParseString(t, "[Camera]\nboundleft = -10\n").PlayerStarts
	if p.Players[0].X != -70 || p.Players[1].X != 70 || p.PartnerSpacing != 25 {
		t.Errorf("p1/p2/spacing = %d/%d/%d, want -70/70/25", p.Players[0].X, p.Players[1].X, p.PartnerSpacing)
	}
	for i := 2; i < 8; i++ {
		if p.Players[i] != (PlayerStart{}) {
			t.Errorf("Players[%d] = %+v, want zero", i, p.Players[i])
		}
	}
}

func TestParse_DefaultStartsAreScaledByLocalcoord_WrittenOnesAreNot(t *testing.T) {
	// stage.go:1310-1319 scales the defaults of p1, p2 and partnerspacing by
	// localcoord width / 320 before the keys are read, so a written value is
	// kept as is. Written before [StageInfo] here: the order does not matter.
	src := "[PlayerInfo]\np2startx = 70\n[StageInfo]\nlocalcoord = 1280,720\n"
	p := mustParseString(t, src).PlayerStarts
	if p.Players[0].X != -280 {
		t.Errorf("Players[0].X = %d, want -280 (-70 * 4)", p.Players[0].X)
	}
	if p.Players[1].X != 70 {
		t.Errorf("Players[1].X = %d, want the written 70 unscaled", p.Players[1].X)
	}
	if p.PartnerSpacing != 100 {
		t.Errorf("PartnerSpacing = %d, want 100 (25 * 4)", p.PartnerSpacing)
	}
	if p.Players[2].X != -280-100 {
		t.Errorf("Players[2].X = %d, want -380 (p1 + spacing)", p.Players[2].X)
	}
}

func TestParse_PlayerStartKeys_ReadLikeEveryNumberAndAreCaseInsensitive(t *testing.T) {
	p := mustParseString(t, "[PlayerInfo]\nP1StartX = -12px\np1startx = -99\nP2Facing = x\n").PlayerStarts
	if p.Players[0].X != -12 || p.Players[1].Facing != 0 {
		t.Errorf("P1.X/P2.Facing = %d/%d, want -12/0", p.Players[0].X, p.Players[1].Facing)
	}
}

func TestSerialize_PlayerStarts_RoundTripAndDefaultsAreNotWritten(t *testing.T) {
	src := "[PlayerInfo]\npartnerspacing = 30\np1startx = -90\np1facing = 1\np2startx = 95\np2facing = -1\np3startx = -10\n"
	s := mustParseString(t, src)
	out := serializeToString(t, s)
	for _, want := range []string{"partnerspacing = 30\n", "p1startx = -90\n", "p1facing = 1\n", "p2startx = 95\n", "p2facing = -1\n", "p3startx = -10\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	for _, absent := range []string{"p1starty", "p4startx", "p3facing", "p5"} {
		if strings.Contains(out, absent) {
			t.Errorf("output wrote %q, a value Ikemen GO derives anyway:\n%s", absent, out)
		}
	}
	gotJSON, _ := json.Marshal(mustParseString(t, out).PlayerStarts)
	wantJSON, _ := json.Marshal(s.PlayerStarts)
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Errorf("after round trip:\n%s\nwant\n%s", gotJSON, wantJSON)
	}
}

func TestSerialize_StageWithoutPlayerKeys_WritesNoneAndKeepsTheDefaults(t *testing.T) {
	for name, src := range map[string]string{
		"player info": "[PlayerInfo]\nleftbound = -1000\n",
		"localcoord":  "[StageInfo]\nlocalcoord = 1280,720\n[PlayerInfo]\nleftbound = -1000\n",
	} {
		s := mustParseString(t, src)
		out := serializeToString(t, s)
		if strings.Contains(out, "p1start") || strings.Contains(out, "p2start") || strings.Contains(out, "facing") || strings.Contains(out, "partnerspacing") {
			t.Errorf("%s: output gained a player key:\n%s", name, out)
		}
		if got, want := mustParseString(t, out).PlayerStarts.Players[0], s.PlayerStarts.Players[0]; got != want {
			t.Errorf("%s: Players[0] after a save = %+v, want %+v", name, got, want)
		}
	}
}

func TestSerialize_PlayersThreeAndUpOfAStageWithoutPlayerInfo_AreWrittenAsZero(t *testing.T) {
	// Without the section their start is 0 and a saved [PlayerInfo] would
	// derive it, so the zero has to be written to keep it.
	s := mustParseString(t, "[Camera]\nboundleft = -10\n")
	back := mustParseString(t, serializeToString(t, s)).PlayerStarts
	if back != s.PlayerStarts {
		t.Errorf("after a save = %+v, want %+v", back, s.PlayerStarts)
	}
}

func TestSerializeDef_UneditedStageWithPlayerKeys_IsByteIdentical(t *testing.T) {
	src := []byte("[PlayerInfo]\r\n; keep\r\nP1StartX = -90\r\npartnerspacing=30\r\n")
	out, err := SerializeDef(src, mustParseBytes(t, src))
	if err != nil {
		t.Fatalf("SerializeDef: %v", err)
	}
	if !bytes.Equal(out, src) {
		t.Errorf("unedited stage changed:\n%q", out)
	}
}

func TestJSON_PlayerStarts_ShapeForWASMConsumers(t *testing.T) {
	data, _ := json.Marshal(mustParseString(t, "[PlayerInfo]\np1startx = -90\np1facing = 1\n"))
	for _, want := range []string{`"partnerSpacing":25`, `"players":[{"x":-90,"y":0,"facing":1}`} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("JSON lacks %s in %s", want, data)
		}
	}
}

func TestSerialize_StageBuiltWithoutPlayerStarts_WritesNoStartKey(t *testing.T) {
	// A stage built in code or by an editor that does not know the start
	// keys: writing zeros would start both fighters on the same spot.
	var out bytes.Buffer
	if err := Serialize(&out, Stage{BGdef: BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240}}); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"p1startx", "p2startx", "p3facing", "partnerspacing"} {
		if strings.Contains(out.String(), key) {
			t.Errorf("%s is written for a stage that gives no player starts:\n%s", key, out.String())
		}
	}
	back := mustParseString(t, out.String())
	if x1, x2 := back.PlayerStarts.Players[0].X, back.PlayerStarts.Players[1].X; x1 != -70 || x2 != 70 {
		t.Errorf("read back, players 1 and 2 start at %d and %d, want -70 and 70", x1, x2)
	}
}
