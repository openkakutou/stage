package sheet

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openkakutou/sff"
)

// pngOf encodes img as a PNG file.
func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// stored is the PNG as a sheet stores it: behind a 4-byte length.
func stored(file []byte) []byte {
	return append([]byte{0, 0, 0, 0}, file...)
}

// chunk is one PNG chunk, its checksum right.
func chunk(name string, data []byte) []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	out = append(out, name...)
	out = append(out, data...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[4:]))
}

// withChunk puts a chunk right after the PNG's header chunk.
func withChunk(file []byte, name string, data []byte) []byte {
	const afterHeader = 8 + 25
	out := append([]byte{}, file[:afterHeader]...)
	out = append(out, chunk(name, data)...)
	return append(out, file[afterHeader:]...)
}

// indexedPNG is a w by h PNG of the indexes 0, 1, 2... of a palette of
// colours entries that are not the sheet's.
func indexedPNG(t *testing.T, w, h, colours int) []byte {
	t.Helper()
	palette := make(color.Palette, colours)
	for i := range palette {
		palette[i] = color.RGBA{R: 1, G: 2, B: uint8(i), A: 255}
	}
	img := image.NewPaletted(image.Rect(0, 0, w, h), palette)
	for i := range img.Pix {
		img.Pix[i] = uint8(i % colours)
	}
	return pngOf(t, img)
}

// translucentImage goes through every alpha, with colours that are not grey.
func translucentImage() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 8))
	for i := 0; i < 64*8; i++ {
		img.SetNRGBA(i%64, i/64, color.NRGBA{R: uint8(i * 7), G: uint8(255 - i), B: uint8(i * 3), A: uint8(i / 2)})
	}
	return img
}

func opaqueImage() *image.NRGBA {
	img := translucentImage()
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	return img
}

// bank is a palette bank whose colours depend on seed, half of them
// translucent.
func bank(number int, seed uint8) sff.V2WritePalette {
	data := make([]byte, 256*4)
	for i := 0; i < 256; i++ {
		alpha := uint8(255)
		if i%2 == 0 {
			alpha = uint8(i)
		}
		copy(data[i*4:], []byte{uint8(i) + seed, uint8(i) * seed, seed, alpha})
	}
	return sff.V2WritePalette{Group: 1, Number: number, ColorCount: 256, ColorData: data}
}

func sheetFile(t *testing.T, sprites []sff.V2WriteSprite) []byte {
	t.Helper()
	var out bytes.Buffer
	version := [4]byte{0, 1, 0, 2}
	if err := sff.SerializeV2(&out, version, sprites, []sff.V2WritePalette{bank(1, 10), bank(2, 90)}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func sprite(image, format, w, h int, data []byte) sff.V2WriteSprite {
	return sff.V2WriteSprite{Group: 5, Image: image, Width: w, Height: h, AxisX: 3, AxisY: -4, Format: format, ColorDepth: 8, PixelData: data}
}

// checkSamePixels decodes file and compares it with what the sff library
// gives for the sprite, pixel for pixel, straight alpha.
func checkSamePixels(t *testing.T, sheet []byte, group, image int, file []byte) {
	t.Helper()
	want, w, h, err := sff.ResolveSpritePixels(bytes.NewReader(sheet), group, image, nil)
	if err != nil {
		t.Fatalf("(%d,%d): the library cannot decode it: %v", group, image, err)
	}
	img, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		t.Fatalf("(%d,%d): the file given is not a readable PNG: %v", group, image, err)
	}
	if img.Bounds().Dx() != w || img.Bounds().Dy() != h {
		t.Fatalf("(%d,%d): size %v, want %dx%d", group, image, img.Bounds(), w, h)
	}
	for i, c := range want {
		got := color.NRGBAModel.Convert(img.At(i%w, i/w)).(color.NRGBA)
		if got != (color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}) {
			t.Fatalf("(%d,%d) pixel %d: %v, want %v", group, image, i, got, c)
		}
	}
}

func TestPNG_ASpriteStoredAsPNG_DecodesToTheLibrarysPixels(t *testing.T) {
	own := sprite(1, sff.V2FormatPNG8, 16, 16, stored(indexedPNG(t, 16, 16, 256)))
	otherPalette := own
	otherPalette.Image = 2
	otherPalette.PaletteIndex = 1
	link := sff.V2WriteSprite{Group: 5, Image: 3, Width: 16, Height: 16, PaletteIndex: 1, LinkedIndex: 0}
	noSuchPalette := own
	noSuchPalette.Image = 9
	noSuchPalette.PaletteIndex = 77
	file := sheetFile(t, []sff.V2WriteSprite{
		own, otherPalette, link,
		sprite(4, sff.V2FormatPNG32, 64, 8, stored(pngOf(t, translucentImage()))),
		sprite(5, sff.V2FormatPNG24, 64, 8, stored(pngOf(t, opaqueImage()))),
		sprite(6, sff.V2FormatPNG24, 64, 8, stored(pngOf(t, translucentImage()))),
		sprite(7, sff.V2FormatPNG8, 16, 16, stored(indexedPNG(t, 16, 16, 16))),
		sprite(8, sff.V2FormatPNG8, 7, 3, stored(indexedPNG(t, 7, 3, 2))),
		noSuchPalette,
	})
	sheets := New()
	handle, err := sheets.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	for image := 1; image <= 9; image++ {
		got, err := sheets.PNG(handle, 5, image)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil {
			t.Errorf("sprite %d is stored as a PNG and none was given", image)
			continue
		}
		checkSamePixels(t, file, 5, image, got)
	}
}

// A browser applies what these chunks say to the colours; the game does not.
func TestPNG_TheChunksThatChangeTheColours_AreLeftOut(t *testing.T) {
	plain := pngOf(t, translucentImage())
	tagged := withChunk(plain, "gAMA", []byte{0, 0, 0x10, 0})
	tagged = withChunk(tagged, "sRGB", []byte{0})
	file := sheetFile(t, []sff.V2WriteSprite{sprite(1, sff.V2FormatPNG32, 64, 8, stored(tagged))})
	sheets := New()
	handle, _ := sheets.Open(file)
	got, err := sheets.PNG(handle, 5, 1)
	if err != nil || !bytes.Equal(got, plain) {
		t.Errorf("got %d bytes, %v; want the %d bytes of the PNG without them", len(got), err, len(plain))
	}
}

func TestPNG_WhatABrowserWouldNotDecodeAlike_GivesNone(t *testing.T) {
	good := pngOf(t, translucentImage())
	wrongSum := append([]byte{}, good...)
	wrongSum[len(wrongSum)-20] ^= 0xff
	deep := image.NewNRGBA64(image.Rect(0, 0, 4, 4))
	deep.SetNRGBA64(1, 1, color.NRGBA64{R: 0x1234, G: 0x5678, B: 0x9abc, A: 0x8000})
	cases := map[string]sff.V2WriteSprite{
		"raw indexes":            sprite(1, sff.V2FormatRaw, 2, 2, []byte{0, 1, 2, 3}),
		"16 bits a channel":      sprite(1, sff.V2FormatPNG32, 4, 4, stored(pngOf(t, deep))),
		"a wrong checksum":       sprite(1, sff.V2FormatPNG32, 64, 8, stored(wrongSum)),
		"cut short":              sprite(1, sff.V2FormatPNG32, 64, 8, stored(good[:len(good)/2])),
		"no end":                 sprite(1, sff.V2FormatPNG32, 64, 8, stored(good[:len(good)-12])),
		"another size":           sprite(1, sff.V2FormatPNG32, 63, 8, stored(good)),
		"not a PNG":              sprite(1, sff.V2FormatPNG32, 64, 8, stored([]byte("GIF89a.................................."))),
		"shorter than a prefix":  sprite(1, sff.V2FormatPNG32, 64, 8, []byte{1, 2}),
		"format 10, not indexed": sprite(1, sff.V2FormatPNG8, 64, 8, stored(good)),
	}
	for name, s := range cases {
		sheets := New()
		handle, err := sheets.Open(sheetFile(t, []sff.V2WriteSprite{s}))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got, err := sheets.PNG(handle, 5, 1)
		if err != nil || got != nil {
			t.Errorf("%s: got %d bytes, %v; want none and no error", name, len(got), err)
		}
	}
}

func TestPNG_AVersion1Sheet_GivesNone(t *testing.T) {
	file, err := os.ReadFile("../../testdata/v1-basic.sff")
	if err != nil {
		t.Fatal(err)
	}
	sheets := New()
	handle, err := sheets.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sheets.PNG(handle, 0, 0)
	if err != nil || got != nil {
		t.Errorf("got %d bytes, %v; want none and no error", len(got), err)
	}
	pixels, w, h, err := sheets.Pixels(handle, 0, 0)
	if err != nil || len(pixels) != w*h || w == 0 {
		t.Errorf("Pixels: %d pixels of %dx%d, %v", len(pixels), w, h, err)
	}
	if list, _ := sheets.Sprites(handle); len(list) != 1 || list[0].Format != FormatPCX {
		t.Errorf("Sprites: %+v; want one sprite of format %d", list, FormatPCX)
	}
}

// Ikemen GO keeps the first of two sprites of one number (image.go:2070).
func TestSprites_ListsEachNumberOnceWithTheFormatOfItsPixels(t *testing.T) {
	first := sprite(1, sff.V2FormatPNG8, 16, 16, stored(indexedPNG(t, 16, 16, 256)))
	again := sprite(1, sff.V2FormatRaw, 1, 1, []byte{7})
	link := sff.V2WriteSprite{Group: 6, Image: 0, Width: 9, Height: 9, AxisX: 1, AxisY: 2, PaletteIndex: 1, LinkedIndex: 0}
	sheets := New()
	handle, err := sheets.Open(sheetFile(t, []sff.V2WriteSprite{first, again, link}))
	if err != nil {
		t.Fatal(err)
	}
	got, err := sheets.Sprites(handle)
	want := []Sprite{
		{Sprite: sff.Sprite{Group: 5, Image: 1, Width: 16, Height: 16, AxisX: 3, AxisY: -4}, Format: sff.V2FormatPNG8},
		{Sprite: sff.Sprite{Group: 6, Image: 0, Width: 9, Height: 9, AxisX: 1, AxisY: 2, Palette: 1}, Format: sff.V2FormatPNG8},
	}
	if err != nil || len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestSheets_WhatIsNotThere_IsAnError(t *testing.T) {
	sheets := New()
	if _, err := sheets.Open([]byte("garbage")); err == nil {
		t.Error("garbage was opened")
	}
	handle, err := sheets.Open(sheetFile(t, []sff.V2WriteSprite{sprite(1, sff.V2FormatRaw, 1, 1, []byte{7})}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sheets.PNG(handle, 5, 2); err == nil {
		t.Error("PNG of a sprite that is not in the sheet: no error")
	}
	if _, _, _, err := sheets.Pixels(handle, 5, 2); err == nil {
		t.Error("Pixels of a sprite that is not in the sheet: no error")
	}
	if err := sheets.Close(handle); err != nil {
		t.Errorf("Close: %v", err)
	}
	if err := sheets.Close(handle); err == nil {
		t.Error("a second Close: no error")
	}
	if _, err := sheets.Sprites(handle); err == nil {
		t.Error("Sprites of a closed sheet: no error")
	}
	if _, err := sheets.PNG(handle, 5, 1); err == nil {
		t.Error("PNG of a closed sheet: no error")
	}
	if _, _, _, err := sheets.Pixels(handle, 5, 1); err == nil {
		t.Error("Pixels of a closed sheet: no error")
	}
}

// Every sprite of the real sheets: the PNG handed over decodes to the
// library's pixels. Skipped without STAGE_CORPUS_DIR (see
// .vibe/fixture-sources.md).
func TestPNG_RealSheets_DecodeToTheLibrarysPixels(t *testing.T) {
	dir := os.Getenv("STAGE_CORPUS_DIR")
	if dir == "" {
		t.Skip("STAGE_CORPUS_DIR not set")
	}
	files, given, decoded := 0, 0, 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".sff") {
			return nil
		}
		file, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sheets := New()
		handle, err := sheets.Open(file)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return nil
		}
		files++
		sprites, _ := sheets.Sprites(handle)
		for _, s := range sprites {
			got, err := sheets.PNG(handle, s.Group, s.Image)
			if err != nil {
				t.Errorf("%s: %v", path, err)
				continue
			}
			if got == nil {
				decoded++
				if s.Format >= sff.V2FormatPNG8 {
					t.Errorf("%s (%d,%d): stored as a PNG and none was given", path, s.Group, s.Image)
				}
				continue
			}
			given++
			checkSamePixels(t, file, s.Group, s.Image, got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d sheets: %d sprites given as PNG, %d left to the module", files, given, decoded)
}
