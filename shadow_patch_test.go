package stage

import (
	"strings"
	"testing"
)

func mustParseDocumentString(t *testing.T, src string) *Document {
	t.Helper()
	doc, err := ParseDocument(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

const shadowOriginal = "[Info]\nname = \"X\" ; keep\n[Shadow]\n; shadow comment\nintensity = 100 ; dark\ncolor = 0,0,0\n\n[BGDef]\nspr = a.sff\n"

func TestSerializeDef_ShadowEdit_PatchesTheOriginalInPlace(t *testing.T) {
	doc := mustParseDocumentString(t, shadowOriginal)
	edited := doc.Stage
	edited.Shadow.Intensity = 50
	edited.Shadow.YScale = 0.5
	edited.Reflection.Intensity = 80
	edited.Reflection.Shader.Name = "wave"

	got, err := SerializeDef([]byte(shadowOriginal), edited)
	if err != nil {
		t.Fatal(err)
	}
	want := "[Info]\nname = \"X\" ; keep\n[Shadow]\n; shadow comment\nintensity = 50 ; dark\ncolor = 0,0,0\nyscale = 0.5\n\n" +
		"[Reflection]\nintensity = 80\nshader.name = \"wave\"\n\n[BGDef]\nspr = a.sff\n"
	if string(got) != want {
		t.Errorf("patched text:\n%s\nwant:\n%s", got, want)
	}
}

func TestSerializeDef_ShadowKeyBackToItsDefault_RemovesItsLine(t *testing.T) {
	doc := mustParseDocumentString(t, shadowOriginal)
	edited := doc.Stage
	edited.Shadow.Intensity = 128

	got, err := SerializeDef([]byte(shadowOriginal), edited)
	if err != nil {
		t.Fatal(err)
	}
	want := "[Info]\nname = \"X\" ; keep\n[Shadow]\n; shadow comment\ncolor = 0,0,0\n\n[BGDef]\nspr = a.sff\n"
	if string(got) != want {
		t.Errorf("patched text:\n%s\nwant:\n%s", got, want)
	}
}

func TestSerializeDef_ShaderNameEdit_KeepsTheQuotes(t *testing.T) {
	original := "[Reflection]\nshader.name = \"old\" ; fx\nintensity = 5\n"
	doc := mustParseDocumentString(t, original)
	edited := doc.Stage
	edited.Reflection.Shader.Name = "new"

	got, err := SerializeDef([]byte(original), edited)
	if err != nil {
		t.Fatal(err)
	}
	want := "[Reflection]\nshader.name = \"new\" ; fx\nintensity = 5\n"
	if string(got) != want {
		t.Errorf("patched text:\n%s\nwant:\n%s", got, want)
	}
}

func TestSerializeDef_ShadowEditInCRLFFileWithoutFinalNewline_KeepsTheLineEnds(t *testing.T) {
	original := "[Shadow]\r\nintensity = 100\r\n[BGDef]\r\nspr = a.sff"
	doc := mustParseDocumentString(t, original)
	edited := doc.Stage
	edited.Reflection.Intensity = 9

	got, err := SerializeDef([]byte(original), edited)
	if err != nil {
		t.Fatal(err)
	}
	want := "[Shadow]\r\nintensity = 100\r\n\r\n[Reflection]\r\nintensity = 9\r\n\r\n[BGDef]\r\nspr = a.sff"
	if string(got) != want {
		t.Errorf("patched text %q, want %q", got, want)
	}
}

func TestSerializeDef_ShadowEditTogetherWithAnotherEdit_PatchesBothInPlace(t *testing.T) {
	doc := mustParseDocumentString(t, shadowOriginal)
	edited := doc.Stage
	edited.Shadow.Intensity = 50
	edited.Name = "Y"

	got, err := SerializeDef([]byte(shadowOriginal), edited)
	if err != nil {
		t.Fatal(err)
	}
	want := "[Info]\nname = \"Y\" ; keep\n[Shadow]\n; shadow comment\nintensity = 50 ; dark\ncolor = 0,0,0\n\n[BGDef]\nspr = a.sff\n"
	if string(got) != want {
		t.Errorf("patched text:\n%s\nwant:\n%s", got, want)
	}
}

func TestSerializeDef_UnmodifiedShadowStage_IsByteExact(t *testing.T) {
	original := shadowOriginal + "\n[Reflection]\nintensity=70 ;x\n"
	doc := mustParseDocumentString(t, original)
	got, err := SerializeDef([]byte(original), doc.Stage)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Errorf("unmodified save changed the text:\n%s", got)
	}
}
