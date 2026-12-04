// Package vox reads and writes MagicaVoxel's .vox file, the format voxel
// editors trade models in, as its author publishes it in the
// ephtracy/voxel-model repository: MagicaVoxel-file-format-vox.txt, and
// MagicaVoxel-file-format-vox-extension.txt for version 200's chunks.
//
// A file is a header, the word vox and a space and a version, 150 or 200,
// then one main chunk whose children are the models, each a size chunk and
// then an xyzi chunk of its voxels, and a palette chunk of 256 colours.
// Every other chunk, the scene graph and materials of version 200 among
// them, is skipped: slayer places a model itself, from its set.
package vox

import (
	"fmt"

	"github.com/janearc/slayer/scene/voxel"
)

// Voxel is one filled cube of a model, where the file puts it: x and y
// across the ground, z up, and the paint it wears, from one to 255.
type Voxel struct {
	X, Y, Z, Paint uint8
}

// Model is one model of a file: how many cubes it has along x, y and z, z
// up, and its filled voxels in the order the file gives them.
type Model struct {
	Size   [3]int
	Voxels []Voxel
}

// File is what a .vox file holds that slayer reads: its models in the
// order written, a model's place in that order being its number, and its
// palette, the red, green, blue and alpha bytes of each paint in srgb.
//
// Palette[0] is no paint, as voxel.Empty is none; a file has no place for
// it. Painted is whether the file has a palette at all.
type File struct {
	Models  []Model
	Palette [paints][entryBytes]uint8
	Painted bool
}

const (
	// magic is the four bytes a .vox file begins with.
	magic = "VOX "
	// written is the version this package writes, the format's first.
	written = 150
	// newer is the version the scene graph came with, which is read too.
	newer = 200
	// headBytes is a chunk's head: its name, its content's length and
	// its children's length, four bytes each.
	headBytes = 12
	// wordBytes is one of the file's numbers, a little-endian int32.
	wordBytes = 4
	// sizeBytes is a size chunk's content: three words.
	sizeBytes = 3 * wordBytes
	// voxelBytes is one voxel of an xyzi chunk: x, y, z and paint.
	voxelBytes = 4
	// paints is how many entries a palette has, the empty one among them.
	paints = 256
	// entryBytes is one palette entry: red, green, blue and alpha.
	entryBytes = 4
	// paletteBytes is a palette chunk's content.
	paletteBytes = paints * entryBytes
	// mostSide is the most cubes a model may have along any axis: a
	// voxel's place is one byte.
	mostSide = 256
	// opaque is the alpha this package writes for every paint.
	opaque = 255
	// byteTop is the largest a colour byte is, the whole of a channel.
	byteTop = 255
)

// The chunk names this package reads; it skips every other.
const (
	mainChunk    = "MAIN"
	sizeChunk    = "SIZE"
	voxelsChunk  = "XYZI"
	paletteChunk = "RGBA"
	packChunk    = "PACK"
)

// Read is model number model of a .vox file as a grid of cubes each size
// on a side. It refuses a file Parse refuses, a model the file does not
// have, and a file with no palette: MagicaVoxel's default palette is not
// carried here.
func Read(data []byte, model int, size float64) (*voxel.Grid, error) {
	file, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if model < 0 || model >= len(file.Models) {
		return nil, fmt.Errorf("vox: the file has %d models, and no "+
			"number %d", len(file.Models), model)
	}
	if !file.Painted {
		return nil, fmt.Errorf("vox: the file has no palette, and " +
			"MagicaVoxel's default one is not carried here")
	}
	return ToGrid(file.Models[model], file.Palette, size)
}

// Write is a grid as a .vox file of one model, version 150, every paint
// opaque. It refuses a grid more than 256 cubes along any axis.
func Write(g *voxel.Grid) ([]byte, error) {
	file, err := FromGrid(g)
	if err != nil {
		return nil, err
	}
	return file.Encode()
}
