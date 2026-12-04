package typography

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"unicode/utf8"

	"golang.org/x/image/font/sfnt"
)

// SystemEmojiFace is the scene font name for one color emoji voxel stamp.
const SystemEmojiFace = "system-emoji"

// SystemEmojiFont is the default installed font for the system emoji face.
const SystemEmojiFont = "/System/Library/Fonts/Apple Color Emoji.ttc"

// Emoji loads a single color glyph from an sbix font, using Miami's bitmap
// approach. The caller supplies the installed font, and the largest PNG
// strike for the glyph is decoded in memory.
func Emoji(path string, r rune) (image.Image, error) {
	if !utf8.ValidRune(r) {
		return nil, fmt.Errorf("invalid emoji code point %U", r)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := emojiGlyph(file, r)
	if err != nil {
		return nil, fmt.Errorf("emoji %U: %w", r, err)
	}
	size, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if size.Width > 1024 || size.Height > 1024 {
		return nil, fmt.Errorf("emoji strike exceeds 1024 pixels on a side")
	}
	return png.Decode(bytes.NewReader(data))
}

// emojiGlyph looks for a bitmap glyph for r across the faces in the font.
func emojiGlyph(file io.ReaderAt, r rune) ([]byte, error) {
	var header [12]byte
	if _, err := file.ReadAt(header[:], 0); err != nil {
		return nil, err
	}
	book, err := sfnt.ParseCollectionReaderAt(file)
	if err != nil {
		return nil, err
	}
	for i := 0; i < book.NumFonts(); i++ {
		face, err := book.Font(i)
		if err != nil {
			return nil, err
		}
		glyph, err := face.GlyphIndex(nil, r)
		if err != nil || glyph == 0 {
			continue
		}
		dir := uint32(0)
		if string(header[:4]) == "ttcf" {
			dir, err = emojiUint32(file, 12+4*int64(i))
			if err != nil {
				return nil, err
			}
		}
		table, err := emojiTable(file, int64(dir))
		if err != nil {
			return nil, err
		}
		if table != nil {
			data, err := emojiStrike(table, int(glyph), face.NumGlyphs())
			if err != nil || data != nil {
				return data, err
			}
		}
	}
	return nil, fmt.Errorf("no PNG strike in the font")
}

// emojiUint32 reads a big-endian word at the given byte offset.
func emojiUint32(file io.ReaderAt, offset int64) (uint32, error) {
	var raw [4]byte
	_, err := file.ReadAt(raw[:], offset)
	return binary.BigEndian.Uint32(raw[:]), err
}

// emojiTable locates and bounds the bitmap table for one font face.
func emojiTable(file io.ReaderAt, dir int64) (*io.SectionReader, error) {
	var header [12]byte
	if _, err := file.ReadAt(header[:], dir); err != nil {
		return nil, err
	}
	count := int64(binary.BigEndian.Uint16(header[4:]))
	for i := range count {
		var row [16]byte
		if _, err := file.ReadAt(row[:], dir+12+16*i); err != nil {
			return nil, err
		}
		if string(row[:4]) == "sbix" {
			start, size := binary.BigEndian.Uint32(row[8:]), binary.BigEndian.Uint32(row[12:])
			return io.NewSectionReader(file, int64(start), int64(size)), nil
		}
	}
	return nil, nil
}

// emojiStrike chooses the largest strike containing a PNG for the glyph.
func emojiStrike(table *io.SectionReader, glyph, glyphs int) ([]byte, error) {
	count, err := emojiUint32(table, 4)
	if err != nil || count > 256 {
		return nil, fmt.Errorf("invalid sbix strike directory")
	}
	bestSize := uint16(0)
	var best []byte
	for i := range count {
		offset, err := emojiUint32(table, 8+4*int64(i))
		if err != nil || int64(offset) >= table.Size() {
			return nil, fmt.Errorf("invalid sbix strike offset")
		}
		var size [2]byte
		if _, err := table.ReadAt(size[:], int64(offset)); err != nil {
			return nil, err
		}
		ppem := binary.BigEndian.Uint16(size[:])
		if ppem > bestSize {
			strike := io.NewSectionReader(table, int64(offset), table.Size()-int64(offset))
			data, err := emojiPNG(strike, glyph, glyphs)
			if err != nil {
				return nil, err
			}
			if data != nil {
				bestSize, best = ppem, data
			}
		}
	}
	return best, nil
}

// emojiPNG reads a glyph's PNG payload and follows duplicate glyph records.
func emojiPNG(strike *io.SectionReader, glyph, glyphs int) ([]byte, error) {
	// A dupe record points to another glyph in the same strike.
	for redirects := 0; redirects <= glyphs; redirects++ {
		if glyph < 0 || glyph >= glyphs {
			break
		}
		offset := 4 + 4*int64(glyph)
		start, first := emojiUint32(strike, offset)
		end, last := emojiUint32(strike, offset+4)
		if first != nil || last != nil || end < start || int64(end) > strike.Size() {
			return nil, fmt.Errorf("invalid sbix glyph offsets")
		}
		if end == start {
			return nil, nil
		}
		if end-start < 8 || end-start > 4<<20 {
			return nil, fmt.Errorf("invalid sbix glyph size")
		}
		var header [8]byte
		if _, err := strike.ReadAt(header[:], int64(start)); err != nil {
			return nil, err
		}
		switch string(header[4:]) {
		case "png ":
			data := make([]byte, end-start-8)
			_, err := strike.ReadAt(data, int64(start)+8)
			return data, err
		case "dupe":
			var target [2]byte
			if end-start != 10 {
				return nil, fmt.Errorf("invalid sbix glyph redirect")
			}
			if _, err := strike.ReadAt(target[:], int64(start)+8); err != nil {
				return nil, err
			}
			glyph = int(binary.BigEndian.Uint16(target[:]))
		default:
			return nil, nil
		}
	}
	return nil, fmt.Errorf("invalid sbix glyph redirect")
}
