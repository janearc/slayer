package carve

import (
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel/vox"
)

func TestVoxelResolutionMatchesTheAuthoredGrid(t *testing.T) {
	spec, err := Read([]byte(`
dims: [6, 5, 3]
palette: {1: [255, 10, 20], 2: [10, 90, 210]}
ops:
  - fill: {box: {min: [0, 0, 0], max: [5, 4, 3]}, paint: 1}
  - carve: {box: {min: [2, 0, 1], max: [3, 5, 3]}}
bands: [{below: 1, paint: 2}]
keep: grounded
`))
	if err != nil {
		t.Fatal(err)
	}
	fixed := spec.Carve()
	want, err := vox.ToGrid(fixed.Models[0], fixed.Palette, 0.025)
	if err != nil {
		t.Fatal(err)
	}
	got, err := spec.Sample(1, 0.025)
	if err != nil {
		t.Fatal(err)
	}
	if got.Dims() != want.Dims() || got.Size() != want.Size() || got.Palette != want.Palette {
		t.Fatal("sampling at the authored pitch changed dimensions, size or paints")
	}
	for z := range 5 {
		for y := range 3 {
			for x := range 6 {
				if got.At(x, y, z) != want.At(x, y, z) {
					t.Fatalf("sample differs from VOX at %d, %d, %d", x, y, z)
				}
			}
		}
	}
}

func TestVoxelResolutionSamplesPastTheVOXAxis(t *testing.T) {
	spec, err := Read([]byte(`
dims: [102, 2, 2]
palette: {1: [255, 0, 0]}
ops:
  - fill: {box: {min: [0, 0, 0], max: [102, 2, 2]}, paint: 1}
  - carve: {box: {min: [10, 0, 0], max: [10.3, 2, 2]}}
`))
	if err != nil {
		t.Fatal(err)
	}
	grid, err := spec.Sample(0.2, 0.005)
	if err != nil {
		t.Fatal(err)
	}
	if grid.Dims() != maths.V(510, 10, 10) || grid.At(50, 0, 0) != 0 ||
		grid.At(49, 0, 0) != 1 || grid.At(509, 0, 0) != 1 {
		t.Fatal("the fine grid lost its cell pitch, narrow cut, or far edge")
	}
	if _, err := spec.GridSize(0.0001); err == nil {
		t.Fatal("accepted an unbounded dense scratch grid")
	}
}
