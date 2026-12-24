package stage

import (
	"bytes"
	"strings"
	"testing"
)

const videoStage = "[BGdef]\nspr = a.sff\n\n[BG intro] ; the movie\ntype = video\nlayerno = 0\nstart = 0,0\npath = intro.mp4\nvolume = 40\nscalemode = Fit\nscalefilter = Lanczos\nloop = 1\n"

func TestParse_VideoElement_KeepsItsKeysAsWritten(t *testing.T) {
	s := mustParseString(t, videoStage)

	v := s.Elements[0].Video
	if v == nil {
		t.Fatal("no video keys read")
	}
	if v.Path != "intro.mp4" || v.Volume == nil || *v.Volume != 40 {
		t.Errorf("path, volume = %q, %v", v.Path, v.Volume)
	}
	if v.ScaleMode == nil || *v.ScaleMode != "Fit" || v.ScaleFilter == nil || *v.ScaleFilter != "Lanczos" {
		t.Errorf("scalemode, scalefilter = %v, %v", v.ScaleMode, v.ScaleFilter)
	}
	if v.Loop == nil || !*v.Loop {
		t.Errorf("loop = %v, want true", v.Loop)
	}
}

func TestParse_VideoElement_AbsentKeysStayAbsent(t *testing.T) {
	s := mustParseString(t, "[BG v]\ntype = video\npath = a.webm\n")

	v := s.Elements[0].Video
	if v == nil || v.Path != "a.webm" {
		t.Fatalf("video = %+v", v)
	}
	if v.Volume != nil || v.ScaleMode != nil || v.ScaleFilter != nil || v.Loop != nil {
		t.Errorf("a key that was not written is set: %+v", v)
	}
}

func TestParse_VideoKeysOfAnotherType_AreNotRead(t *testing.T) {
	// Ikemen GO reads them for a video element only.
	s := mustParseString(t, "[BG n]\ntype = normal\nspriteno = 0,0\npath = a.mp4\nvolume = 5\nloop = 1\n")

	if s.Elements[0].Video != nil {
		t.Errorf("a normal element has video keys: %+v", s.Elements[0].Video)
	}
}

func TestSerialize_VideoElement_WritesItsKeysAndReadsThemBack(t *testing.T) {
	s := mustParseString(t, videoStage)
	var out bytes.Buffer
	if err := Serialize(&out, s); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"path = intro.mp4\n", "volume = 40\n", "scalemode = Fit\n", "scalefilter = Lanczos\n", "loop = 1\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in\n%s", want, out.String())
		}
	}
	again := mustParseString(t, out.String())
	if *again.Elements[0].Video.Volume != 40 || again.Elements[0].Video.Path != "intro.mp4" {
		t.Errorf("not read back: %+v", again.Elements[0].Video)
	}
}

func TestSerializeDef_VideoElementUnedited_IsTheOriginalByteForByte(t *testing.T) {
	doc, err := ParseDocument(strings.NewReader(videoStage))
	if err != nil {
		t.Fatal(err)
	}
	got, err := SerializeDef([]byte(videoStage), doc.Stage)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != videoStage {
		t.Errorf("not the original:\n%s", got)
	}
}

func TestSerializeDef_VideoVolumeEdited_ChangesItsOwnLineOnly(t *testing.T) {
	got := saveEdit(t, videoStage, func(s *Stage) {
		volume := 75
		s.Elements[0].Video.Volume = &volume
	})

	wantText(t, got, strings.Replace(videoStage, "volume = 40", "volume = 75", 1))
}

func TestSerializeDef_VideoKeyAdded_GoesAfterTheLastKeyLine(t *testing.T) {
	original := "[BG v]\ntype = video\npath = a.webm\n\n[BG w]\ntype = dummy\n"
	got := saveEdit(t, original, func(s *Stage) {
		loop := true
		s.Elements[0].Video.Loop = &loop
	})

	wantText(t, got, "[BG v]\ntype = video\npath = a.webm\nloop = 1\n\n[BG w]\ntype = dummy\n")
}
