package voxel

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// Hit is where a ray first meets a filled voxel between near and far,
// exactly, counted in lengths of r.Dir: the ray walks the grid one cube at
// a time, so a grid of a hundred thousand voxels costs a ray a few hundred
// steps and not a hundred thousand distances. A ray that starts inside a
// filled voxel meets it at near, and one with no direction meets nothing.
func (g *Grid) Hit(r maths.Ray, near, far float64) (float64, bool) {
	if r.Dir.Dot(r.Dir) == 0 {
		return 0, false // a ray that goes nowhere meets nothing
	}
	enter, leave, ok := g.slab(r, near, far)
	if !ok {
		return 0, false
	}
	// start just inside the box, in grid units from its corner
	t := enter
	p := r.At.Add(r.Dir.Scale(t)).Sub(g.corner()).Scale(1 / g.size)
	cell := [3]int{clamp(int(math.Floor(p.X)), g.nx),
		clamp(int(math.Floor(p.Y)), g.ny),
		clamp(int(math.Floor(p.Z)), g.nz)}
	dir := [3]float64{r.Dir.X, r.Dir.Y, r.Dir.Z}
	pos := [3]float64{p.X, p.Y, p.Z}
	var step [3]int
	var tMax, tDelta [3]float64
	for i := range 3 {
		switch {
		case dir[i] > 0:
			step[i] = 1
			tDelta[i] = g.size / dir[i]
			tMax[i] = t + (float64(cell[i]+1)-pos[i])*g.size/dir[i]
		case dir[i] < 0:
			step[i] = -1
			tDelta[i] = -g.size / dir[i]
			tMax[i] = t + (pos[i]-float64(cell[i]))*g.size/-dir[i]
		default:
			tMax[i] = math.Inf(1)
			tDelta[i] = math.Inf(1)
		}
	}
	for t <= leave {
		// t is never before near: the walk starts where the slab enters,
		// which is near or later, and only a step out of the grid goes back
		if g.At(cell[0], cell[1], cell[2]) != Empty {
			return t, true
		}
		// step along whichever axis the ray crosses next
		a := 0
		if tMax[1] < tMax[a] {
			a = 1
		}
		if tMax[2] < tMax[a] {
			a = 2
		}
		t = tMax[a]
		tMax[a] += tDelta[a]
		cell[a] += step[a]
		if cell[a] < 0 || cell[a] >= [3]int{g.nx, g.ny, g.nz}[a] {
			return 0, false
		}
	}
	return 0, false
}

// slab is where the ray enters and leaves the grid's box between near and
// far, if it crosses it at all.
func (g *Grid) slab(r maths.Ray, near, far float64) (float64, float64, bool) {
	b := g.Bounds()
	lo, hi := near, far
	for _, a := range [3][3]float64{
		{r.At.X, r.Dir.X, b.Max.X}, {r.At.Y, r.Dir.Y, b.Max.Y},
		{r.At.Z, r.Dir.Z, b.Max.Z}} {
		at, d, max := a[0], a[1], a[2]
		if d == 0 {
			if at < -max || at > max {
				return 0, 0, false
			}
			continue
		}
		t0, t1 := (-max-at)/d, (max-at)/d
		if t0 > t1 {
			t0, t1 = t1, t0
		}
		lo, hi = math.Max(lo, t0), math.Min(hi, t1)
		if lo > hi {
			return 0, 0, false
		}
	}
	return lo, hi, true
}

// clamp keeps a cell index inside a side of n, for a point on the box's
// far face that floor puts one past the end.
func clamp(i, n int) int {
	return min(max(i, 0), n-1)
}

// Normal is which way the surface faces at p, which is on a filled voxel:
// the face of that voxel p is nearest, so every face is flat and every
// edge is sharp, as a cube's are; unless the voxel's paint is smooth,
// when it is the slope of the filled voxels round it. A point with no
// filled voxel beside it is on no surface, and has no normal: the zero
// vector, as the marched normal gives when it cannot tell.
func (g *Grid) Normal(p maths.Vec) maths.Vec {
	c := p.Sub(g.corner()).Scale(1 / g.size)
	x, y, z := int(math.Floor(c.X)), int(math.Floor(c.Y)),
		int(math.Floor(c.Z))
	var centre maths.Vec
	var cell [3]int
	found := false
	near := math.Inf(1)
	for dz := -1; dz <= 1; dz++ {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if g.At(x+dx, y+dy, z+dz) == Empty {
					continue
				}
				m := g.centre(x+dx, y+dy, z+dz)
				if d := cube(p.Sub(m), g.size/2); d < near {
					centre, near, found = m, d, true
					cell = [3]int{x + dx, y + dy, z + dz}
				}
			}
		}
	}
	if !found {
		return maths.Vec{}
	}
	if g.Smooth[g.At(cell[0], cell[1], cell[2])] {
		if n, ok := g.slope(cell); ok {
			return n
		}
	}
	return g.face(p.Sub(centre), cell)
}

// face is the cube face d, from the middle of cell, is on: the one it is
// furthest toward, among those with nothing filled beyond them. A point on
// the seam between two flat voxels is as far toward the seam as toward the
// face, and only the face is a surface. A cube buried on every side has no
// such face, and gets the furthest one.
func (g *Grid) face(d maths.Vec, cell [3]int) maths.Vec {
	ds := [3]float64{d.X, d.Y, d.Z}
	best, found := 0, false
	for a := range 3 {
		beyond := cell
		beyond[a] += int(math.Copysign(1, ds[a]))
		open := g.At(beyond[0], beyond[1], beyond[2]) == Empty
		furthest := math.Abs(ds[a]) > math.Abs(ds[best])
		if (open && !found) || (open == found && furthest) {
			best, found = a, found || open
		}
	}
	var n [3]float64
	n[best] = math.Copysign(1, ds[best])
	return maths.V(n[0], n[1], n[2])
}

// slope is which way the filled voxels within two of cell lean away
// from: the sum of the steps to every empty voxel within two, the world
// outside the grid counting as empty, so a flat face gives its face and a
// stair gives its slope. A voxel buried on every side has no slope.
func (g *Grid) slope(cell [3]int) (maths.Vec, bool) {
	var n maths.Vec
	for dz := -2; dz <= 2; dz++ {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				x, y, z := cell[0]+dx, cell[1]+dy, cell[2]+dz
				if g.At(x, y, z) != Empty {
					continue
				}
				n = n.Add(maths.V(float64(dx), float64(dy),
					float64(dz)))
			}
		}
	}
	if n.Dot(n) == 0 {
		return n, false
	}
	return n.Unit(), true
}
