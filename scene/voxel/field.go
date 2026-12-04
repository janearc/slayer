package voxel

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// SurfaceField gives a signed distance-like value and a nonzero paint
// inside the surface. Positions and distances use grid-local world units.
// Return the same finite result whenever asked about a point. The sampler
// asks one lattice step beyond the grid, where the field should be outside.
type SurfaceField func(maths.Vec) (distance float64, paint Voxel)

// FieldSurface contours a procedural field at the grid's pitch. A positive
// tolerance adds shared edge splits where the edge's midpoint deviates
// from the surface by more than tolerance. Zero uses the base mesh.
func (g *Grid) FieldSurface(field SurfaceField, tolerance float64) ([]PaintedSurface, error) {
	return g.FieldSurfaceWith(field, FieldFinish{Tolerance: tolerance})
}

// FieldFinish sets surface refinement and optional shading or position
// smoothing. Tolerance is expressed in the same local units as the field.
type FieldFinish struct {
	Tolerance, Smoothing float64
	Smooth               func(SmoothingVertex) maths.Vec
}

// FieldSurfaceWith contours a field with optional smoothing. Smoothing
// blends shading normals. Smooth, if supplied, also repositions vertices.
func (g *Grid) FieldSurfaceWith(field SurfaceField, finish FieldFinish) ([]PaintedSurface, error) {
	tolerance := finish.Tolerance
	if field == nil || !(tolerance >= 0) || math.IsInf(tolerance, 0) ||
		!(finish.Smoothing >= 0 && finish.Smoothing <= 1) {
		return nil, fmt.Errorf("voxel field needs a sampler, finite nonnegative tolerance and smoothing from zero to one")
	}
	skin := fittedSurface{grid: g, field: field, amount: finish.Smoothing, edges: make(map[latticeEdge]int)}
	for z := -1; z < g.nz; z++ {
		for y := -1; y < g.ny; y++ {
			for x := -1; x < g.nx; x++ {
				if err := skin.cube(x, y, z); err != nil {
					return nil, err
				}
			}
		}
	}
	if len(skin.faces) == 0 {
		return nil, fmt.Errorf("voxel field has no sampled crossing")
	}
	if tolerance > 0 {
		if err := skin.refine(tolerance / g.size); err != nil {
			return nil, err
		}
	}
	if err := skin.paintFieldFaces(); err != nil {
		return nil, err
	}
	if err := skin.dividePaint(); err != nil {
		return nil, err
	}
	count := skin.valence()
	if finish.Smooth != nil {
		if err := skin.customSmooth(count, finish.Smooth); err != nil {
			return nil, err
		}
	}
	return skin.painted(count)
}

// customSmooth asks the caller to move generated surface points using their neighbourhood.
func (skin *fittedSurface) customSmooth(count []int, smooth func(SmoothingVertex) maths.Vec) error {
	sums := make([]maths.Vec, len(skin.points))
	skin.neighbours(sums, skin.points)
	origin, size := skin.grid.centre(0, 0, 0), skin.grid.size
	for i, point := range skin.points {
		proposed := smooth(SmoothingVertex{
			Point:         origin.Add(point.Scale(size)),
			NeighbourMean: origin.Add(sums[i].Scale(size / float64(count[i]))),
			Amount:        skin.amount,
		})
		local := proposed.Sub(origin).Scale(1 / size)
		if math.IsNaN(local.Len()) || math.IsInf(local.Len(), 0) {
			return fmt.Errorf("voxel smoother returned an invalid position at vertex %d", i)
		}
		if skin.floor[i] {
			local.Y = point.Y
		}
		skin.points[i] = local
	}
	return nil
}

// sample reads an occupied cell or samples the continuous field at the lattice point.
func (skin *fittedSurface) sample(point latticePoint) Voxel {
	if skin.field == nil {
		return skin.grid.At(point[0], point[1], point[2])
	}
	distance, paint := skin.fieldAt(point.vec())
	if distance >= 0 {
		return Empty
	}
	if paint == Empty {
		skin.failure = fmt.Errorf("voxel field returned empty paint inside at %v", point)
	}
	return paint
}

// Inset the isosurface by a fraction of the pitch so lattice vertices
// exactly on the surface do not collapse several distinct crossings.
const fieldInset = 1e-4

// fieldAt samples the authored field at the world position of a lattice coordinate.
func (skin *fittedSurface) fieldAt(p maths.Vec) (float64, Voxel) {
	size := skin.grid.size
	world := skin.grid.centre(0, 0, 0).Add(p.Scale(size))
	distance, paint := skin.field(world)
	distance = distance/size + fieldInset
	if math.IsNaN(distance) || math.IsInf(distance, 0) {
		skin.failure = fmt.Errorf("voxel field returned a nonfinite distance at %v", world)
		return 0, Empty
	}
	return distance, paint
}

// crossing finds where an edge passes from an occupied sample to an empty one.
func (skin *fittedSurface) crossing(in, out latticePoint) float64 {
	if skin.field == nil {
		a, b := skin.value(in), skin.value(out)
		return (a - 0.5) / (a - b)
	}
	start, delta := in.vec(), out.vec().Sub(in.vec())
	lo, hi := 0.0, 1.0
	// Sixteen bisections resolve a crossing within a small fraction of a cell.
	for range 16 {
		middle := (lo + hi) / 2
		if distance, _ := skin.fieldAt(start.Add(delta.Scale(middle))); distance < 0 {
			lo = middle
		} else {
			hi = middle
		}
	}
	return (lo + hi) / 2
}

// Sample the visible paint after refinement. A coarse crossing can use
// interior samples far to either side of a material junction.
func (skin *fittedSurface) paintFieldFaces() error {
	for i, face := range skin.faces {
		a, b, c := skin.points[face.corners[0]], skin.points[face.corners[1]], skin.points[face.corners[2]]
		middle := a.Add(b).Add(c).Scale(1.0 / 3)
		normal := triangleNormal(skin.points, face.corners).Unit()
		offset := max(a.Sub(b).Len(), b.Sub(c).Len(), c.Sub(a).Len())
		for _, fraction := range [...]float64{fieldInset, 0.01, 0.04, 0.16} {
			distance, paint := skin.fieldAt(middle.Sub(normal.Scale(offset * fraction)))
			if distance <= 0 && paint != Empty {
				skin.faces[i].paint = paint
				break
			}
		}
	}
	return skin.failure
}
