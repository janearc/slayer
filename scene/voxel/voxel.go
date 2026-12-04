// Package voxel is shapes made of cubes: a grid of them in a box, each one
// empty or filled with a paint from the grid's own palette.
//
// A grid is a shape like any other, so slayer can draw one by marching its
// Distance, which is correct and slow on purpose; Hit steps a ray from cube
// to cube instead, and is the fast way.
package voxel

import (
	"fmt"
	"math"
	"slices"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/texture"
)

// Voxel is one cube of a grid. Empty is nothing there; 1 to 255 name a
// paint in the grid's palette.
type Voxel uint8

// Empty is a cube with nothing in it.
const Empty Voxel = 0

// Grid is voxels in a box, across, up and deep, each one size on a side,
// centred on the grid's own zero as every shape is. How many voxels it has
// is fixed when it is made.
type Grid struct {
	nx, ny, nz int
	size       float64
	// Palette is each paint's colour, how much of each colour of light it
	// gives back. Zero is empty, so no voxel has the zeroth; it is what the
	// paint is where there is no filled voxel to take one from.
	Palette [256]maths.Light
	// Smooth is which paints are shaded as the surface they stand in
	// for and not as cubes: a slanted pane carved in voxels is a stair,
	// and a smooth paint's normal is the stair's slope, not its steps.
	Smooth [256]bool
	cells  []Voxel
}

// mostVoxels is the most a grid may hold, so that asking for one cannot
// take the machine's memory.
const mostVoxels = 1 << 28

// New is an empty grid of dims.X by dims.Y by dims.Z voxels, each size on a
// side. It refuses dimensions that are not whole numbers of at least one,
// a size that is not above zero and finite, and a grid of more than
// mostVoxels voxels.
func New(dims maths.Vec, size float64) (*Grid, error) {
	if !(size > 0) || math.IsInf(size, 0) {
		return nil, fmt.Errorf("voxel: size %v is not above zero and finite", size)
	}
	side := [3]float64{dims.X, dims.Y, dims.Z}
	total := 1.0
	for _, n := range side {
		if !(n >= 1) || n != math.Floor(n) || n > mostVoxels {
			return nil, fmt.Errorf("voxel: dimensions %v are not whole numbers of at least one", dims)
		}
		total *= n
	}
	if total > mostVoxels {
		return nil, fmt.Errorf("voxel: %v voxels is more than %d", total, mostVoxels)
	}
	g := &Grid{nx: int(dims.X), ny: int(dims.Y), nz: int(dims.Z), size: size}
	g.cells = make([]Voxel, int(total))
	return g, nil
}

// Dims is how many voxels the grid has across, up and deep.
func (g *Grid) Dims() maths.Vec {
	return maths.V(float64(g.nx), float64(g.ny), float64(g.nz))
}

// Size is how long a voxel is on a side.
func (g *Grid) Size() float64 { return g.size }

// At is the voxel at x, y, z, counted from the grid's corner nearest minus
// infinity; outside the grid it is empty.
func (g *Grid) At(x, y, z int) Voxel {
	if i, ok := g.index(x, y, z); ok {
		return g.cells[i]
	}
	return Empty
}

// Set fills the voxel at x, y, z, or empties it. Outside the grid it does
// nothing.
func (g *Grid) Set(x, y, z int, v Voxel) {
	if i, ok := g.index(x, y, z); ok {
		g.cells[i] = v
	}
}

// Uses is whether any voxel of the grid wears paint v. Nothing wears the
// empty paint, so it is never used.
func (g *Grid) Uses(v Voxel) bool {
	return v != Empty && slices.Contains(g.cells, v)
}

// index is where voxel x, y, z is in cells, and whether it is in the
// grid at all.
func (g *Grid) index(x, y, z int) (int, bool) {
	if x < 0 || y < 0 || z < 0 || x >= g.nx || y >= g.ny || z >= g.nz {
		return 0, false
	}
	return x + g.nx*(y+g.ny*z), true
}

// corner is where the grid's first voxel starts, in its own space.
func (g *Grid) corner() maths.Vec {
	return maths.V(float64(g.nx), float64(g.ny), float64(g.nz)).
		Scale(-g.size / 2)
}

// centre is the middle of voxel x, y, z in the grid's own space.
func (g *Grid) centre(x, y, z int) maths.Vec {
	return g.corner().Add(maths.V(float64(x)+0.5, float64(y)+0.5,
		float64(z)+0.5).Scale(g.size))
}

// Bounds is the box the grid fills, whatever is in it.
func (g *Grid) Bounds() maths.Box {
	c := g.corner()
	return maths.Box{Min: c, Max: c.Neg()}
}

// Distance is how far p is from the nearest filled voxel, and negative
// inside one. It looks at every voxel, which is right and slow; Hit is the
// fast way. Inside, it is the depth in the nearest cube, not in the whole
// mass, so it reads nought at a face between two filled voxels. With
// nothing filled, nothing is anywhere near.
func (g *Grid) Distance(p maths.Vec) float64 {
	best := math.Inf(1)
	half := g.size / 2
	for z := 0; z < g.nz; z++ {
		for y := 0; y < g.ny; y++ {
			for x := 0; x < g.nx; x++ {
				if g.At(x, y, z) == Empty {
					continue
				}
				d := cube(p.Sub(g.centre(x, y, z)), half)
				best = math.Min(best, d)
			}
		}
	}
	return best
}

// cube is how far p is from a cube of half-side h centred on zero, and
// negative inside it.
func cube(p maths.Vec, h float64) float64 {
	q := maths.V(math.Abs(p.X)-h, math.Abs(p.Y)-h, math.Abs(p.Z)-h)
	out := maths.V(math.Max(q.X, 0), math.Max(q.Y, 0), math.Max(q.Z, 0))
	in := math.Min(math.Max(q.X, math.Max(q.Y, q.Z)), 0)
	return out.Len() + in
}

// Paint is the grid's colours as a texture, for a thing whose shape is
// the grid: at any point on it, the paint of the filled voxel it is on.
func (g *Grid) Paint() texture.Texture { return paint{g} }

type paint struct{ g *Grid }

// At is the paint of the filled voxel nearest p, looking only at the cube
// p is in and the ones touching it; with none filled there, it is the
// zeroth paint. A point on a face is on the line between a filled voxel and
// an empty one, and arithmetic noise decides which side it lands; the
// filled one is the answer.
func (pt paint) At(p maths.Vec) maths.Light {
	g := pt.g
	c := p.Sub(g.corner()).Scale(1 / g.size)
	x, y, z := int(math.Floor(c.X)), int(math.Floor(c.Y)),
		int(math.Floor(c.Z))
	best, near := Empty, math.Inf(1)
	for dz := -1; dz <= 1; dz++ {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				v := g.At(x+dx, y+dy, z+dz)
				if v == Empty {
					continue
				}
				d := cube(p.Sub(g.centre(x+dx, y+dy, z+dz)),
					g.size/2)
				if d < near {
					best, near = v, d
				}
			}
		}
	}
	return g.Palette[best]
}
