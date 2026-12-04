package vox_test

import (
	"math"
	"slices"
	"testing"

	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
	"github.com/janearc/slayer/scene/voxel/vox"
	"pgregory.net/rapid"
)

// handWritten is a .vox file of version 200 written out byte by byte: one
// model two cubes a side holding three voxels, a note chunk this package
// does not know, and a palette whose first entry is red and second green.
func handWritten() []byte {
	file := []byte{
		'V', 'O', 'X', ' ', 200, 0, 0, 0,
		// the main chunk: no content, 1104 bytes of children
		'M', 'A', 'I', 'N', 0, 0, 0, 0, 0x50, 0x04, 0, 0,
		// a model 2 along x, 2 along y and 2 up
		'S', 'I', 'Z', 'E', 12, 0, 0, 0, 0, 0, 0, 0,
		2, 0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0,
		// three voxels: x, y, z and paint
		'X', 'Y', 'Z', 'I', 16, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0,
		0, 0, 0, 1,
		1, 0, 1, 2,
		0, 1, 0, 2,
		// a chunk of the newer version's, skipped
		'N', 'O', 'T', 'E', 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		// the palette: 1024 bytes, paint 1 red and paint 2 green
		'R', 'G', 'B', 'A', 0, 4, 0, 0, 0, 0, 0, 0,
		255, 0, 0, 255,
		0, 255, 0, 255,
	}
	return append(file, make([]byte, 1016)...)
}

// A file written by hand reads as the grid it describes: the file's z is
// the grid's up, its north the grid's minus z, and its paints linear
// light. The note chunk it does not know is passed over.
func TestReadAFileWrittenByHand(t *testing.T) {
	g, err := vox.Read(handWritten(), 0, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if g.Dims() != maths.V(2, 2, 2) || g.Size() != 0.5 {
		t.Fatalf("dims %v, size %v", g.Dims(), g.Size())
	}
	want := map[[3]int]voxel.Voxel{
		// file 0, 0, 0 is the south-west corner on the ground
		{0, 0, 1}: 1,
		// file 1, 0, 1 is a cube up, so the grid's y is one
		{1, 1, 1}: 2,
		// file 0, 1, 0 is a cube north, so the grid's z is less
		{0, 0, 0}: 2,
	}
	for z := range 2 {
		for y := range 2 {
			for x := range 2 {
				if got := g.At(x, y, z); got != want[[3]int{x, y, z}] {
					t.Errorf("at %d, %d, %d: %d, wanted %d", x, y, z, got,
						want[[3]int{x, y, z}])
				}
			}
		}
	}
	if g.Palette[1] != maths.RGB(1, 0, 0) ||
		g.Palette[2] != maths.RGB(0, 1, 0) ||
		g.Palette[3] != (maths.Light{}) || g.Palette[0] != (maths.Light{}) {
		t.Errorf("palette %v", g.Palette[:4])
	}
}

// chunkOf is a chunk of no children, for the tests that build files.
func chunkOf(name string, content ...byte) []byte {
	out := append([]byte(name), word(len(content))...)
	out = append(out, word(0)...)
	return append(out, content...)
}

// word is a number as a file's little-endian word.
func word(number int) []byte {
	n := uint32(int32(number))
	return []byte{byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)}
}

// fileOf is a version 150 file whose main chunk holds the chunks given.
func fileOf(chunks ...[]byte) []byte {
	body := slices.Concat(chunks...)
	out := append([]byte("VOX "), word(150)...)
	out = append(out, "MAIN"...)
	out = append(out, word(0)...)
	out = append(out, word(len(body))...)
	return append(out, body...)
}

// sizeOf is a size chunk of x, y and z.
func sizeOf(x, y, z int) []byte {
	return chunkOf("SIZE", slices.Concat(word(x), word(y), word(z))...)
}

// voxelsOf is an xyzi chunk of the voxels given, four bytes each.
func voxelsOf(voxels ...[4]byte) []byte {
	content := word(len(voxels))
	for _, each := range voxels {
		content = append(content, each[:]...)
	}
	return chunkOf("XYZI", content...)
}

// paletteOf is a palette chunk of all zeros.
func paletteOf() []byte { return chunkOf("RGBA", make([]byte, 1024)...) }

// Every way of not being a .vox file this package reads is refused, and
// each refusal says so; so is every file cut short of its end.
// anti-test of TestReadAFileWrittenByHand
func TestParseRefusesWhatIsNotAFile(t *testing.T) {
	one := [4]byte{0, 0, 0, 1}
	good := fileOf(sizeOf(1, 1, 1), voxelsOf(one), paletteOf())
	if _, err := vox.Parse(good); err != nil {
		t.Fatalf("the good file: %v", err)
	}
	versioned := slices.Clone(good)
	versioned[4] = 151
	unit, colours := sizeOf(1, 1, 1), paletteOf()
	cases := map[string][]byte{
		"empty":             nil,
		"another beginning": append([]byte("VOX!"), good[4:]...),
		"another version":   versioned,
		"bytes after main":  append(slices.Clone(good), 0),
		"no main chunk": append(append([]byte("VOX "), word(150)...),
			chunkOf("SIZE")...),
		"a side of none":     fileOf(sizeOf(0, 1, 1), voxelsOf(), colours),
		"a side past 256":    fileOf(sizeOf(257, 1, 1), voxelsOf(), colours),
		"a short size":       fileOf(chunkOf("SIZE", word(1)...), colours),
		"two sizes":          fileOf(unit, unit, voxelsOf(one)),
		"voxels and no size": fileOf(voxelsOf(one), colours),
		"a size and no voxels": fileOf(unit, voxelsOf(one), unit,
			colours),
		"a voxel outside": fileOf(unit,
			voxelsOf([4]byte{1, 0, 0, 1}), colours),
		"a voxel up outside": fileOf(sizeOf(2, 2, 1),
			voxelsOf([4]byte{0, 0, 1, 1}), colours),
		"a voxel of no paint": fileOf(unit,
			voxelsOf([4]byte{0, 0, 0, 0}), colours),
		"more voxels than cubes": fileOf(unit, voxelsOf(one, one),
			colours),
		"a count that lies": fileOf(sizeOf(2, 1, 1),
			chunkOf("XYZI", slices.Concat(word(2), one[:])...)),
		"no count": fileOf(unit, chunkOf("XYZI")),
		"a short palette": fileOf(unit, voxelsOf(one),
			chunkOf("RGBA", 1, 2, 3, 4)),
		"two palettes": fileOf(unit, voxelsOf(one), colours, colours),
		"no models":    fileOf(colours),
		"a negative length": fileOf(slices.Concat([]byte("NOTE"),
			word(-1), word(0))),
	}
	for name, data := range cases {
		if _, err := vox.Parse(data); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
	for cut := range len(good) {
		if _, err := vox.Parse(good[:cut]); err == nil {
			t.Errorf("the file cut to %d bytes parsed", cut)
		}
	}
}

// Read refuses a model the file does not have, and a file with no
// palette, whose colours it cannot know.
// anti-test of TestReadAFileWrittenByHand
func TestReadRefusesAMissingModelOrPalette(t *testing.T) {
	for _, model := range []int{-1, 1} {
		if _, err := vox.Read(handWritten(), model, 1); err == nil {
			t.Errorf("model %d of a file of one was read", model)
		}
	}
	bare := fileOf(sizeOf(1, 1, 1), voxelsOf([4]byte{0, 0, 0, 1}))
	if _, err := vox.Read(bare, 0, 1); err == nil {
		t.Error("a file with no palette was read")
	}
	if _, err := vox.Read(handWritten(), 0, 0); err == nil {
		t.Error("a grid of cubes no size was read")
	}
}

// A grid more than 256 cubes along any axis has no file, nor does a model
// whose side is none or past 256.
// anti-test of TestReadWriteIsTheGrid
func TestWriteRefusesWhatAFileCannotHold(t *testing.T) {
	g, err := voxel.New(maths.V(1, 257, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vox.Write(g); err == nil {
		t.Error("a grid 257 tall was written")
	}
	for _, size := range [][3]int{{0, 1, 1}, {1, 300, 1}, {1, 1, 1 << 33}} {
		file := vox.File{Models: []vox.Model{{Size: size}}}
		if _, err := file.Encode(); err == nil {
			t.Errorf("a model of %v was encoded", size)
		}
	}
	if _, err := (vox.File{}).Encode(); err == nil {
		t.Error("a file of no models was encoded")
	}
}

// A paint's colour is written as its nearest srgb bytes, light past one
// held at one and light below nought, or no number, at nought.
func TestPaintsAreWrittenAsTheirNearestBytes(t *testing.T) {
	g, err := voxel.New(maths.V(1, 1, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Palette[1] = maths.RGB(2, -1, math.NaN())
	g.Palette[2] = maths.RGB(srgb.ToLinear(128.0/255), 0, 1)
	file, err := vox.FromGrid(g)
	if err != nil {
		t.Fatal(err)
	}
	if file.Palette[1] != [4]uint8{255, 0, 0, 255} ||
		file.Palette[2] != [4]uint8{128, 0, 255, 255} {
		t.Errorf("palette %v", file.Palette[:3])
	}
}

// drawnBytes is a palette entry's byte, drawn.
func drawnBytes(draw *rapid.T, name string) [4]uint8 {
	var entry [4]uint8
	for channel := range entry {
		entry[channel] = rapid.Uint8().Draw(draw, name)
	}
	return entry
}

// A grid whose paints are srgb bytes, written and read back, is the same
// grid: its dims, its size, every voxel and every paint, to the bit.
func TestReadWriteIsTheGrid(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		dims := [3]int{rapid.IntRange(1, 6).Draw(draw, "across"),
			rapid.IntRange(1, 6).Draw(draw, "up"),
			rapid.IntRange(1, 6).Draw(draw, "deep")}
		size := rapid.Float64Range(1e-3, 1e3).Draw(draw, "size")
		g, err := voxel.New(maths.V(float64(dims[0]), float64(dims[1]),
			float64(dims[2])), size)
		if err != nil {
			draw.Fatal(err)
		}
		for z := range dims[2] {
			for y := range dims[1] {
				for x := range dims[0] {
					paint := rapid.Uint8().Draw(draw, "paint")
					g.Set(x, y, z, voxel.Voxel(paint))
				}
			}
		}
		for paint := 1; paint < 256; paint++ {
			entry := drawnBytes(draw, "colour")
			g.Palette[paint] = maths.RGB(srgb.ToLinear(float64(entry[0])/255),
				srgb.ToLinear(float64(entry[1])/255),
				srgb.ToLinear(float64(entry[2])/255))
		}
		data, err := vox.Write(g)
		if err != nil {
			draw.Fatal(err)
		}
		back, err := vox.Read(data, 0, size)
		if err != nil {
			draw.Fatal(err)
		}
		if back.Dims() != g.Dims() || back.Size() != g.Size() ||
			back.Palette != g.Palette {
			draw.Fatalf("dims %v and %v, size %v and %v, or a paint differs",
				back.Dims(), g.Dims(), back.Size(), g.Size())
		}
		for z := range dims[2] {
			for y := range dims[1] {
				for x := range dims[0] {
					if back.At(x, y, z) != g.At(x, y, z) {
						draw.Fatalf("at %d, %d, %d: %d, wrote %d", x, y, z,
							back.At(x, y, z), g.At(x, y, z))
					}
				}
			}
		}
	})
}

// drawnModel is a model of a drawn size and some voxels inside it.
func drawnModel(draw *rapid.T) vox.Model {
	size := [3]int{rapid.IntRange(1, 8).Draw(draw, "x"),
		rapid.IntRange(1, 8).Draw(draw, "y"),
		rapid.IntRange(1, 8).Draw(draw, "z")}
	count := rapid.IntRange(0, size[0]*size[1]*size[2]).Draw(draw, "count")
	model := vox.Model{Size: size}
	for range count {
		model.Voxels = append(model.Voxels, vox.Voxel{
			X:     uint8(rapid.IntRange(0, size[0]-1).Draw(draw, "at x")),
			Y:     uint8(rapid.IntRange(0, size[1]-1).Draw(draw, "at y")),
			Z:     uint8(rapid.IntRange(0, size[2]-1).Draw(draw, "at z")),
			Paint: uint8(rapid.IntRange(1, 255).Draw(draw, "paint"))})
	}
	return model
}

// A file of models and a palette, encoded and parsed, is the same file:
// every model in its order, every voxel in its order, every byte of the
// palette, alpha too.
func TestParseEncodeIsTheFile(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		file := vox.File{Painted: rapid.Bool().Draw(draw, "painted")}
		for range rapid.IntRange(1, 3).Draw(draw, "models") {
			file.Models = append(file.Models, drawnModel(draw))
		}
		if file.Painted {
			for paint := 1; paint < 256; paint++ {
				file.Palette[paint] = drawnBytes(draw, "entry")
			}
		}
		data, err := file.Encode()
		if err != nil {
			draw.Fatal(err)
		}
		back, err := vox.Parse(data)
		if err != nil {
			draw.Fatal(err)
		}
		if back.Painted != file.Painted || back.Palette != file.Palette ||
			!slices.EqualFunc(back.Models, file.Models, sameModel) {
			draw.Fatalf("parsed %+v, encoded %+v", back, file)
		}
	})
}

// sameModel is whether two models are one size and hold the same voxels
// in the same order.
func sameModel(one, other vox.Model) bool {
	return one.Size == other.Size && slices.Equal(one.Voxels, other.Voxels)
}
