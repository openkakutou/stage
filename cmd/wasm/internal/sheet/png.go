package sheet

import (
	"encoding/binary"
	"hash/crc32"

	"github.com/openkakutou/sff"
)

const (
	pngSignature = "\x89PNG\r\n\x1a\n"
	// storedPrefix is the length a sheet writes before a PNG.
	storedPrefix = 4
	// chunkOverhead is a chunk's length, name and checksum.
	chunkOverhead    = 12
	headerDataLength = 13
	colourIndexed    = 3
)

// expectedPNG is what the sheet says of a sprite stored as a PNG.
type expectedPNG struct {
	width, height int
	// palette takes the place of the PNG's own, which the game ignores; nil
	// for a sprite in true colour.
	palette *sff.Palette
}

// pngChunk is one chunk of a PNG file.
type pngChunk struct {
	name string
	data []byte
	// whole is the chunk as it stands in the file.
	whole []byte
}

// browserPNG makes of a sprite's stored data a PNG file any browser decodes to
// the pixels the sff library gives, or nil when it cannot tell that it would.
func browserPNG(stored []byte, want expectedPNG) []byte {
	if len(stored) < storedPrefix+len(pngSignature) {
		return nil
	}
	file := stored[storedPrefix:]
	if string(file[:len(pngSignature)]) != pngSignature {
		return nil
	}
	chunks, ok := splitChunks(file[len(pngSignature):])
	if !ok || !isExpected(chunks[0], want) {
		return nil
	}
	out := make([]byte, 0, len(file)+2*chunkOverhead+4*len(sff.Palette{}))
	out = append(out, pngSignature...)
	for _, c := range chunks {
		switch c.name {
		case "IHDR":
			out = append(out, c.whole...)
			if want.palette != nil {
				depth := c.data[8]
				out = appendPalette(out, want.palette, 1<<depth)
			}
		case "PLTE", "tRNS":
			if want.palette == nil {
				out = append(out, c.whole...)
			}
		case "IDAT", "IEND":
			out = append(out, c.whole...)
		}
	}
	return out
}

// splitChunks reads the chunks of a PNG up to its end. ok is false when it
// does not begin with a header, does not end, or a checksum is wrong: the
// library then refuses the file, where a browser may draw some of it.
func splitChunks(rest []byte) (chunks []pngChunk, ok bool) {
	for len(rest) >= chunkOverhead {
		length := int64(binary.BigEndian.Uint32(rest))
		if length > int64(len(rest)-chunkOverhead) {
			return nil, false
		}
		size := int(length) + chunkOverhead
		whole := rest[:size]
		c := pngChunk{name: string(whole[4:8]), data: whole[8 : size-4], whole: whole}
		if crc32.ChecksumIEEE(whole[4:size-4]) != binary.BigEndian.Uint32(whole[size-4:]) {
			return nil, false
		}
		if len(chunks) == 0 && (c.name != "IHDR" || len(c.data) != headerDataLength) {
			return nil, false
		}
		chunks = append(chunks, c)
		if c.name == "IEND" {
			return chunks, true
		}
		rest = rest[size:]
	}
	return nil, false
}

// isExpected reports whether the PNG's header is what the sheet says, in a
// depth a browser keeps exactly (a canvas holds 8 bits a channel) and an area
// the library decodes.
func isExpected(header pngChunk, want expectedPNG) bool {
	width := binary.BigEndian.Uint32(header.data)
	height := binary.BigEndian.Uint32(header.data[4:])
	if int64(width) != int64(want.width) || int64(height) != int64(want.height) {
		return false
	}
	const maxArea = sff.SpritePixelDimensionLimit * sff.SpritePixelDimensionLimit
	if int64(width)*int64(height) > maxArea {
		return false
	}
	if header.data[8] > 8 {
		return false
	}
	return want.palette == nil || header.data[9] == colourIndexed
}

// appendPalette writes the first colours of palette as a PNG's palette and
// transparency chunks.
func appendPalette(out []byte, palette *sff.Palette, colours int) []byte {
	rgb := make([]byte, 0, 3*len(palette))
	alpha := make([]byte, 0, len(palette))
	for _, c := range palette[:colours] {
		rgb = append(rgb, c.R, c.G, c.B)
		alpha = append(alpha, c.A)
	}
	return appendChunk(appendChunk(out, "PLTE", rgb), "tRNS", alpha)
}

func appendChunk(out []byte, name string, data []byte) []byte {
	out = binary.BigEndian.AppendUint32(out, uint32(len(data)))
	start := len(out)
	out = append(out, name...)
	out = append(out, data...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[start:]))
}
