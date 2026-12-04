package vox

import (
	"fmt"
	"math"

	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
)

// The one place the two sets of axes meet. A .vox model stands z up, x
// east and y north, as a set file's places do; slayer's grid stands y up,
// and north is its minus z. So a file's x is the grid's x, its z the
// grid's y, and its y counted back from the far side is the grid's z.

// toGrid is where file voxel x, y, z sits in a grid of a model sized size.
func toGrid(size [3]int, x, y, z int) (int, int, int) {
	return x, z, size[1] - 1 - y
}

// gridDims is how many cubes a grid of a model sized size has across, up
// and deep.
func gridDims(size [3]int) maths.Vec {
	return maths.V(float64(size[0]), float64(size[2]), float64(size[1]))
}

// modelSize is the size of a model of a grid with dims across, up and
// deep: gridDims undone.
func modelSize(dims [3]int) [3]int {
	return [3]int{dims[0], dims[2], dims[1]}
}

// ToGrid is a model as a grid of cubes each size on a side, its paints
// the palette's colours as linear light. Alpha is not read: a grid's
// paints are opaque.
func ToGrid(model Model, palette [paints][entryBytes]uint8,
	size float64) (*voxel.Grid, error) {
	g, err := voxel.New(gridDims(model.Size), size)
	if err != nil {
		return nil, fmt.Errorf("vox: %w", err)
	}
	for _, each := range model.Voxels {
		x, y, z := toGrid(model.Size, int(each.X), int(each.Y), int(each.Z))
		g.Set(x, y, z, voxel.Voxel(each.Paint))
	}
	for paint := 1; paint < paints; paint++ {
		entry := palette[paint]
		g.Palette[paint] = maths.RGB(linear(entry[0]), linear(entry[1]),
			linear(entry[2]))
	}
	return g, nil
}

// FromGrid is a file of one model, the grid, every paint opaque and its
// colour the nearest srgb bytes. A grid's zeroth paint and its smooth
// paints have no place in the file and are left out.
func FromGrid(g *voxel.Grid) (File, error) {
	dims, err := sides(g.Dims())
	if err != nil {
		return File{}, err
	}
	size := modelSize(dims)
	model := Model{Size: size}
	for z := range size[2] {
		for y := range size[1] {
			for x := range size[0] {
				gx, gy, gz := toGrid(size, x, y, z)
				if paint := g.At(gx, gy, gz); paint != voxel.Empty {
					model.Voxels = append(model.Voxels, Voxel{X: uint8(x),
						Y: uint8(y), Z: uint8(z), Paint: uint8(paint)})
				}
			}
		}
	}
	file := File{Models: []Model{model}, Painted: true}
	for paint := 1; paint < paints; paint++ {
		colour := g.Palette[paint]
		file.Palette[paint] = [entryBytes]uint8{level(colour.R),
			level(colour.G), level(colour.B), opaque}
	}
	return file, nil
}

// sides is a grid's dims as whole numbers, refused where any is more than
// a model may have.
func sides(dims maths.Vec) ([3]int, error) {
	whole := [3]int{int(dims.X), int(dims.Y), int(dims.Z)}
	for _, side := range whole {
		if side > mostSide {
			return whole, fmt.Errorf("vox: a grid of %v cubes is more "+
				"than %d along an axis, which a file cannot place",
				dims, mostSide)
		}
	}
	return whole, nil
}

// linear is a palette byte as linear light.
func linear(level uint8) float64 {
	return srgb.ToLinear(float64(level) / byteTop)
}

// level is linear light as the nearest palette byte, light outside nought
// to one held at its end.
func level(light float64) uint8 {
	held := math.Min(math.Max(srgb.FromLinear(light), 0), 1)
	if math.IsNaN(held) {
		return 0
	}
	return uint8(math.Round(held * byteTop))
}
