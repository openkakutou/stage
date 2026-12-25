// Package sheet keeps the sprite sheets a web page has opened, so that a page
// takes a sheet's sprites one at a time without sending the file again, and
// hands over the sprites the sheet stores as PNG as PNG files, which a browser
// decodes far faster than this module does. It lives outside the js-tagged
// glue so that `go test` can exercise it.
package sheet

import (
	"bytes"
	"fmt"
	"image/color"

	"github.com/openkakutou/sff"
)

// FormatPCX is the Format of a sprite of a version 1 sheet; the formats of a
// version 2 sheet are sff.V2Format*.
const FormatPCX = 1

// Sprite is one sprite of a sheet: its metadata and how its pixels are stored.
type Sprite struct {
	sff.Sprite
	// Format is the storage of the pixels the sprite draws, its own or those
	// of the sprite it links to: FormatPCX or a sff.V2Format* constant.
	Format int `json:"format"`
}

// Registry keeps opened sheets by handle. A JS page is single-threaded, so it
// is not safe for concurrent use.
type Registry struct {
	next   int
	opened map[int]*openedSheet
}

type openedSheet struct {
	file    *bytes.Reader
	sprites []Sprite
	// table is nil for a version 1 sheet.
	table *sff.V2SpriteTable
}

// New returns a registry with no sheet open.
func New() *Registry {
	return &Registry{next: 1, opened: map[int]*openedSheet{}}
}

// Open keeps the sheet read from file, which must not change after, and
// returns its handle, a positive number never given twice by this registry.
// The sheet stays held until Close.
func (r *Registry) Open(file []byte) (int, error) {
	reader := bytes.NewReader(file)
	groups, err := sff.Load(reader)
	if err != nil {
		return 0, err
	}
	table, err := sff.ParseV2(reader)
	if err != nil {
		table = nil // a version 1 sheet: Load has read it
	}
	handle := r.next
	r.next++
	r.opened[handle] = &openedSheet{file: reader, table: table, sprites: listSprites(groups, table)}
	return handle, nil
}

// listSprites lists each (group, image) once: of two sprites of one number,
// Ikemen GO keeps the first (src/image.go:2070, commit 54d4148a).
func listSprites(groups []sff.SpriteGroup, table *sff.V2SpriteTable) []Sprite {
	formats := v2Formats(table)
	seen := map[[2]int]bool{}
	list := []Sprite{}
	for _, group := range groups {
		for _, sprite := range group.Sprites {
			key := [2]int{sprite.Group, sprite.Image}
			if seen[key] {
				continue
			}
			seen[key] = true
			format, ok := formats[key]
			if !ok {
				format = FormatPCX
			}
			list = append(list, Sprite{Sprite: sprite, Format: format})
		}
	}
	return list
}

// v2Formats gives the format of the pixels each sprite of table draws, by
// (group, image), the first of two sprites of one number.
func v2Formats(table *sff.V2SpriteTable) map[[2]int]int {
	formats := map[[2]int]int{}
	if table == nil {
		return formats
	}
	for i, entry := range table.Sprites {
		key := [2]int{entry.Group, entry.Image}
		if _, ok := formats[key]; ok {
			continue
		}
		formats[key] = entry.Format
		if owner, ok := pixelOwner(table, i); ok {
			formats[key] = owner.Format
		}
	}
	return formats
}

// pixelOwner is the entry holding the pixel data sprite i draws: itself, or
// the end of its links to earlier sprites, as the sff library follows them. ok
// is false when they lead nowhere.
func pixelOwner(table *sff.V2SpriteTable, i int) (sff.V2SpriteEntry, bool) {
	for table.Sprites[i].Length == 0 {
		link := table.Sprites[i].LinkedIndex
		if link < 0 || link >= i {
			return sff.V2SpriteEntry{}, false
		}
		i = link
	}
	return table.Sprites[i], true
}

// Sprites lists the sheet opened as handle, by group, each number once. The
// caller must not change the list.
func (r *Registry) Sprites(handle int) ([]Sprite, error) {
	sheet, ok := r.opened[handle]
	if !ok {
		return nil, unknownHandle(handle)
	}
	return sheet.sprites, nil
}

// PNG gives a sprite as a PNG file that decodes to the pixels Pixels gives,
// when the sheet stores it as a PNG: the stored file, less the chunks that
// would change its colours, with the sheet's palette in the place of its own
// when it is indexed. It gives nil and no error for a sprite stored otherwise,
// and for a PNG a browser might not decode as the library does (a wrong
// checksum, 16 bits a channel, a size that is not the sheet's): take Pixels.
func (r *Registry) PNG(handle, group, image int) ([]byte, error) {
	sheet, ok := r.opened[handle]
	if !ok {
		return nil, unknownHandle(handle)
	}
	if sheet.table == nil {
		return nil, nil
	}
	i, ok := sheet.table.Index(group, image)
	if !ok {
		return nil, fmt.Errorf("no sprite at group %d, image %d", group, image)
	}
	owner, ok := pixelOwner(sheet.table, i)
	if !ok || owner.Format < sff.V2FormatPNG8 || owner.Length < 0 {
		return nil, nil
	}
	if int64(owner.Length) > sheet.file.Size()-owner.Offset {
		return nil, nil
	}
	data := make([]byte, owner.Length)
	if _, err := sheet.file.ReadAt(data, owner.Offset); err != nil {
		return nil, nil // Pixels says what is wrong with it
	}
	want := expectedPNG{width: owner.Width, height: owner.Height}
	if owner.Format == sff.V2FormatPNG8 {
		palette, err := sheet.palette(sheet.table.Sprites[i].PaletteIndex)
		if err != nil {
			return nil, nil
		}
		want.palette = &palette
	}
	return browserPNG(data, want), nil
}

// palette is the colours of a bank of a version 2 sheet: a bank the sheet
// lacks is its first one, as in the sff library.
func (s *openedSheet) palette(bank int) (sff.Palette, error) {
	if bank < 0 || bank >= len(s.table.Palettes) {
		bank = 0
	}
	return sff.ResolveV2Palette(s.table, s.file, bank, nil)
}

// Pixels decodes a sprite of the sheet opened as handle: its pixels (straight
// alpha), its width and its height.
func (r *Registry) Pixels(handle, group, image int) ([]color.RGBA, int, int, error) {
	sheet, ok := r.opened[handle]
	if !ok {
		return nil, 0, 0, unknownHandle(handle)
	}
	return sff.ResolveSpritePixels(sheet.file, group, image, nil)
}

// Close frees the sheet opened as handle. Its handle is not given again.
func (r *Registry) Close(handle int) error {
	if _, ok := r.opened[handle]; !ok {
		return unknownHandle(handle)
	}
	delete(r.opened, handle)
	return nil
}

func unknownHandle(handle int) error {
	return fmt.Errorf("unknown handle %d (never opened, or already closed)", handle)
}
