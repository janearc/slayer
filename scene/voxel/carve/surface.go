package carve

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
	"github.com/janearc/slayer/scene/voxel/vox"
)

type surfaceOp struct {
	solid solid
	noise *Noise
	paint voxel.Voxel
}

// Surface samples a checked recipe directly as a signed field. Pitch is
// in recipe units and size is the cell width in world units.
func (spec Spec) Surface(pitch, size, smoothing float64) (*voxel.Grid, []voxel.PaintedSurface, error) {
	if err := spec.check(); err != nil {
		return nil, nil, err
	}
	dims, err := spec.GridSize(pitch)
	if err != nil {
		return nil, nil, err
	}
	// The grid supplies the sampling lattice and the paint palette.
	grid, err := vox.ToGrid(vox.Model{Size: dims}, spec.palette(), size)
	if err != nil {
		return nil, nil, err
	}
	var tolerance float64
	if spec.SurfaceTolerance != nil {
		tolerance = (*spec.SurfaceTolerance / pitch) * size
	}
	parts, err := grid.FieldSurfaceWith(spec.field(pitch, size, dims), voxel.FieldFinish{
		Tolerance: tolerance, Smoothing: smoothing,
	})
	return grid, parts, err
}

// field builds a continuous surface field from the ordered carve operations.
func (spec Spec) field(pitch, size float64, dims [3]int) voxel.SurfaceField {
	ops := make([]surfaceOp, 0, len(spec.Ops))
	for _, each := range spec.Ops {
		if each.Fill != nil {
			ops = append(ops, surfaceOp{each.Fill.shape(), each.Fill.Noise, voxel.Voxel(*each.Fill.Paint)})
		} else {
			ops = append(ops, surfaceOp{each.Carve.shape(), each.Carve.Noise, voxel.Empty})
		}
	}
	extent := []float64{float64(spec.Dims[0]), float64(spec.Dims[1]), float64(spec.Dims[2])}
	box := Box{Min: []float64{0, 0, 0}, Max: extent}
	bands := append([]Band(nil), spec.Bands...)
	return func(point maths.Vec) (float64, voxel.Voxel) {
		p := maths.V(point.X*pitch/size+extent[0]/2,
			-point.Z*pitch/size+extent[1]/2, point.Y*pitch/size+float64(dims[2])*pitch/2)
		distance, paint := math.Inf(1), voxel.Empty
		for _, op := range ops {
			d := op.solid.distance(p)
			if op.noise != nil {
				d -= product(op.noise.Amount, op.noise.at(p))
			}
			if op.paint == voxel.Empty {
				distance = math.Max(distance, -d)
			} else {
				distance = math.Min(distance, d)
			}
			if d <= 0 {
				paint = op.paint
			}
		}
		for _, band := range bands {
			if p.Z < band.Below && paint != voxel.Empty {
				paint = voxel.Voxel(band.Paint)
				break
			}
		}
		return math.Max(distance, box.distance(p)) * size / pitch, paint
	}
}

// LevelSet returns the recipe's continuous field and authored bounds in
// part-local metres at the stated cell size.
func (spec Spec) LevelSet(size float64) (voxel.SurfaceField, maths.Box, error) {
	if spec.Keep != "" || !(size > 0) || math.IsInf(size, 0) {
		return nil, maths.Box{}, fmt.Errorf("carve: level-set export needs a positive finite size and a recipe without keep")
	}

	if err := spec.check(); err != nil {
		return nil, maths.Box{}, err
	}
	dims, err := spec.GridSize(1)
	if err != nil {
		return nil, maths.Box{}, err
	}
	radius := maths.V(float64(dims[0]), float64(dims[2]), float64(dims[1])).Scale(size / 2)
	return spec.field(1, size, dims), maths.NewBox(radius.Neg(), radius), nil
}
