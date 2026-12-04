package vox

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Parse is a .vox file's models and palette. It refuses what is not one:
// another beginning or a version other than 150 and 200, a chunk that runs
// past the end, bytes after the main chunk, and a file of no models. Model
// by model, it refuses what parsing.take does.
func Parse(data []byte) (File, error) {
	front := len(magic) + wordBytes
	if len(data) < front || string(data[:len(magic)]) != magic {
		return File{}, errors.New("vox: not a .vox file; it does not " +
			"begin with the format's name")
	}
	version := binary.LittleEndian.Uint32(data[len(magic):])
	if version != written && version != newer {
		return File{}, fmt.Errorf("vox: version %d; this reads %d and %d",
			version, written, newer)
	}
	main, err := chunkAt(data, front)
	if err != nil {
		return File{}, err
	}
	if main.name != mainChunk {
		return File{}, fmt.Errorf("vox: the first chunk is %q, not %q",
			main.name, mainChunk)
	}
	if main.next != len(data) {
		return File{}, fmt.Errorf("vox: %d bytes after the main chunk",
			len(data)-main.next)
	}
	return children(main.children)
}

// chunk is one chunk of a file: its name, its content, its children's
// bytes, and where the next chunk beside it begins.
type chunk struct {
	name              string
	content, children []byte
	next              int
}

// chunkAt is the chunk that begins at byte at of data, refused where its
// head or what its head says it holds runs past the end.
func chunkAt(data []byte, at int) (chunk, error) {
	if len(data)-at < headBytes {
		return chunk{}, fmt.Errorf("vox: the file ends inside the head of "+
			"a chunk at byte %d", at)
	}
	name := string(data[at : at+wordBytes])
	content := int64(int32(binary.LittleEndian.Uint32(data[at+wordBytes:])))
	held := int64(int32(binary.LittleEndian.Uint32(data[at+2*wordBytes:])))
	start := int64(at + headBytes)
	if content < 0 || held < 0 || start+content+held > int64(len(data)) {
		return chunk{}, fmt.Errorf("vox: the %q chunk at byte %d runs past "+
			"the end of the file", name, at)
	}
	end := start + content
	return chunk{name: name, content: data[start:end],
		children: data[end : end+held], next: int(end + held)}, nil
}

// parsing is a file part read: what it holds so far, and the size of a
// model whose voxels are still to come.
type parsing struct {
	file    File
	pending *[3]int
}

// children is the file the main chunk's children make.
func children(data []byte) (File, error) {
	var reading parsing
	for at := 0; at < len(data); {
		each, err := chunkAt(data, at)
		if err != nil {
			return File{}, err
		}
		if err := reading.take(each); err != nil {
			return File{}, err
		}
		at = each.next
	}
	if reading.pending != nil {
		return File{}, errors.New("vox: a size chunk with no xyzi chunk " +
			"after it")
	}
	if len(reading.file.Models) == 0 {
		return File{}, errors.New("vox: the file has no models")
	}
	return reading.file, nil
}

// take reads one chunk into the file: a size, a model's voxels or the
// palette. Every other chunk, and every chunk's children, it skips.
func (reading *parsing) take(each chunk) error {
	switch each.name {
	case sizeChunk:
		return reading.size(each.content)
	case voxelsChunk:
		return reading.voxels(each.content)
	case paletteChunk:
		return reading.palette(each.content)
	}
	return nil
}

// size reads a model's size, refused where a size is already waiting for
// its voxels or a side is none or more than mostSide.
func (reading *parsing) size(content []byte) error {
	if reading.pending != nil {
		return errors.New("vox: two size chunks with no xyzi chunk " +
			"between them")
	}
	if len(content) != sizeBytes {
		return fmt.Errorf("vox: a size chunk of %d bytes, not %d",
			len(content), sizeBytes)
	}
	var size [3]int
	for axis := range size {
		side := int32(binary.LittleEndian.Uint32(content[axis*wordBytes:]))
		if side < 1 || side > mostSide {
			return fmt.Errorf("vox: a model %d cubes along an axis; a "+
				"model has from 1 to %d", side, mostSide)
		}
		size[axis] = int(side)
	}
	reading.pending = &size
	return nil
}

// voxels reads the voxels of the model whose size came before, refused
// with no size before it, with more voxels than the model has cubes, and
// for a voxel outside the model or of no paint.
func (reading *parsing) voxels(content []byte) error {
	if reading.pending == nil {
		return errors.New("vox: an xyzi chunk with no size chunk before it")
	}
	size := *reading.pending
	if len(content) < wordBytes {
		return fmt.Errorf("vox: an xyzi chunk of %d bytes has no count",
			len(content))
	}
	count := int64(binary.LittleEndian.Uint32(content))
	if cells := int64(size[0] * size[1] * size[2]); count > cells {
		return fmt.Errorf("vox: %d voxels in a model of %d cubes", count,
			cells)
	}
	if want := wordBytes + count*voxelBytes; int64(len(content)) != want {
		return fmt.Errorf("vox: an xyzi chunk of %d bytes holds %d voxels, "+
			"which take %d", len(content), count, want)
	}
	model := Model{Size: size, Voxels: make([]Voxel, 0, count)}
	for at := wordBytes; at < len(content); at += voxelBytes {
		each := Voxel{X: content[at], Y: content[at+1], Z: content[at+2],
			Paint: content[at+3]}
		if err := inside(each, size); err != nil {
			return err
		}
		model.Voxels = append(model.Voxels, each)
	}
	reading.file.Models = append(reading.file.Models, model)
	reading.pending = nil
	return nil
}

// inside refuses a voxel outside a model of size, or of no paint.
func inside(each Voxel, size [3]int) error {
	if int(each.X) >= size[0] || int(each.Y) >= size[1] ||
		int(each.Z) >= size[2] {
		return fmt.Errorf("vox: a voxel at %d, %d, %d is outside a model "+
			"of %v", each.X, each.Y, each.Z, size)
	}
	if each.Paint == 0 {
		return fmt.Errorf("vox: a voxel at %d, %d, %d wears no paint",
			each.X, each.Y, each.Z)
	}
	return nil
}

// palette reads the palette: entry i is paint i+1, and the last entry
// names no paint and is not read. A second palette is refused.
func (reading *parsing) palette(content []byte) error {
	if reading.file.Painted {
		return errors.New("vox: two palette chunks")
	}
	if len(content) != paletteBytes {
		return fmt.Errorf("vox: a palette chunk of %d bytes, not %d",
			len(content), paletteBytes)
	}
	for entry := range paints - 1 {
		copy(reading.file.Palette[entry+1][:], content[entry*entryBytes:])
	}
	reading.file.Painted = true
	return nil
}

// Encode is the file as .vox bytes, version 150: a pack chunk when there
// is more than one model, each model's size and xyzi chunks, and the
// palette when there is one, its last entry nought. It refuses what Parse
// refuses of the bytes it makes, so what it writes reads back.
func (file File) Encode() ([]byte, error) {
	var body []byte
	if len(file.Models) > 1 {
		body = appendChunk(body, packChunk, words(len(file.Models)))
	}
	for _, model := range file.Models {
		for _, side := range model.Size {
			// a side past a word's reach would be written as another
			if side < 1 || side > mostSide {
				return nil, fmt.Errorf("vox: a model %d cubes along an "+
					"axis; a model has from 1 to %d", side, mostSide)
			}
		}
		body = appendChunk(body, sizeChunk, words(model.Size[:]...))
		voxels := words(len(model.Voxels))
		for _, each := range model.Voxels {
			voxels = append(voxels, each.X, each.Y, each.Z, each.Paint)
		}
		body = appendChunk(body, voxelsChunk, voxels)
	}
	if file.Painted {
		var entries []byte
		for paint := 1; paint < paints; paint++ {
			entries = append(entries, file.Palette[paint][:]...)
		}
		entries = append(entries, make([]byte, entryBytes)...)
		body = appendChunk(body, paletteChunk, entries)
	}
	out := append([]byte(magic), words(written)...)
	out = append(out, mainChunk...)
	out = append(out, words(0, len(body))...)
	out = append(out, body...)
	if _, err := Parse(out); err != nil {
		return nil, err
	}
	return out, nil
}

// appendChunk is out with a chunk of no children after it.
func appendChunk(out []byte, name string, content []byte) []byte {
	out = append(out, name...)
	out = append(out, words(len(content), 0)...)
	return append(out, content...)
}

// words is numbers as the file's little-endian words.
func words(numbers ...int) []byte {
	var out []byte
	for _, number := range numbers {
		out = binary.LittleEndian.AppendUint32(out, uint32(int32(number)))
	}
	return out
}
