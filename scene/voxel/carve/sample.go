package carve

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
	"github.com/janearc/slayer/scene/voxel/vox"
)

// mostSampleCells bounds the dense scratch volume of a sampled recipe.
const mostSampleCells = 32 << 20

// GridSize validates a sampling pitch in authoring units and reports the
// resulting dimensions in the recipe's own east, north, up axes.
func (spec Spec) GridSize(pitch float64) ([3]int, error) {
	var dims [3]int
	if len(spec.Dims) != axes {
		return dims, fmt.Errorf("carve: sample needs three dimensions")
	}
	if !(pitch > 0) || math.IsInf(pitch, 0) {
		return dims, fmt.Errorf("carve: sample pitch must be positive and finite")
	}
	count := 1
	for axis, extent := range spec.Dims {
		size := float64(extent) / pitch
		if whole := math.Round(size); whole >= 1 && math.Abs(whole-size) < 1e-9 {
			size = whole
		}
		cells := math.Ceil(size)
		if cells > float64(mostSampleCells/count) || cells < 1 {
			return dims, fmt.Errorf("carve: sample exceeds %d cells", mostSampleCells)
		}
		dims[axis] = int(cells)
		count *= dims[axis]
	}
	return dims, nil
}

// Sample evaluates the original shapes, noise and paints at a new pitch.
// pitch is the sample width in authoring units and size is its width in
// world units. The grid is centred horizontally and starts at the original
// floor. Its vertical centre can move by half a cell due to padding.
func (spec Spec) Sample(pitch, size float64) (*voxel.Grid, error) {
	dims, err := spec.GridSize(pitch)
	if err != nil {
		return nil, err
	}
	made := block{dims: dims, pitch: pitch,
		start: maths.V((float64(spec.Dims[0])-float64(dims[0])*pitch)/2,
			(float64(spec.Dims[1])-float64(dims[1])*pitch)/2, 0)}
	spec.apply(&made)
	grid, err := vox.ToGrid(vox.Model{Size: dims}, spec.palette(), size)
	if err != nil {
		return nil, err
	}
	for z := range dims[2] {
		for y := range dims[1] {
			for x := range dims[0] {
				if paint := made.cubes[made.index(x, y, z)]; paint != 0 {
					grid.Set(x, z, dims[1]-1-y, voxel.Voxel(paint))
				}
			}
		}
	}
	return grid, nil
}
