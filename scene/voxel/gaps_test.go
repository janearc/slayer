package voxel_test

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
)

// marchHit is the slow way to find a ray's first filled voxel: step along
// it in small steps and ask Distance whether it is on or in a voxel. It
// checks the fast Hit against something that does not walk cells.
func marchHit(g *voxel.Grid, r maths.Ray, near, far float64) (float64, bool) {
	const step = 0.0005
	for t := near; t <= far; t += step {
		if g.Distance(r.At.Add(r.Dir.Scale(t))) <= 0 {
			return t, true
		}
	}
	return 0, false
}

// sameVec is whether a and b agree in every component to within eps.
func sameVec(a, b maths.Vec, eps float64) bool {
	return math.Abs(a.X-b.X) <= eps && math.Abs(a.Y-b.Y) <= eps &&
		math.Abs(a.Z-b.Z) <= eps
}

// A ray along an axis whose other two components are inside the box meets
// the voxel in its slab; the same ray moved outside the box on the axis it
// does not travel along misses, as the march agrees.
func TestHitAlongAnAxisWithAZeroComponentInsideTheBox(t *testing.T) {
	// x axis: the voxel centred on (0, 1, 0) in a 3-cube, y from 0.5 to 1.5
	gx := grid(3, 3, 3, 1)
	gx.Set(1, 2, 1, 1)
	rx := maths.Ray{At: maths.V(-5, 1.0, 0), Dir: maths.V(1, 0, 0)}
	if d, ok := gx.Hit(rx, 0, math.Inf(1)); !ok || math.Abs(d-4.5) > 1e-9 {
		t.Errorf("x axis: hit at %v, %v; wanted 4.5", d, ok)
	}
	// y axis: the voxel centred on (1, 0, 0), x from 0.5 to 1.5
	gy := grid(3, 3, 3, 1)
	gy.Set(2, 1, 1, 1)
	ry := maths.Ray{At: maths.V(1.0, -5, 0), Dir: maths.V(0, 1, 0)}
	if d, ok := gy.Hit(ry, 0, math.Inf(1)); !ok || math.Abs(d-4.5) > 1e-9 {
		t.Errorf("y axis: hit at %v, %v; wanted 4.5", d, ok)
	}
	// z axis: the same voxel, z from -0.5 to 0.5, the ray along z at x 1
	rz := maths.Ray{At: maths.V(1.0, 0, -5), Dir: maths.V(0, 0, 1)}
	if d, ok := gy.Hit(rz, 0, math.Inf(1)); !ok || math.Abs(d-4.5) > 1e-9 {
		t.Errorf("z axis: hit at %v, %v; wanted 4.5", d, ok)
	}
}

// anti-test of TestHitAlongAnAxisWithAZeroComponentInsideTheBox
func TestHitAlongAnAxisOutsideTheBoxMisses(t *testing.T) {
	// the voxels as in the positive test, the rays just outside the box
	// (which ends at 1.5) on the axis they do not travel along; the cell
	// clamp would find the edge voxel if the slab check were missing
	gx := grid(3, 3, 3, 1)
	gx.Set(1, 2, 1, 1)
	gy := grid(3, 3, 3, 1)
	gy.Set(2, 1, 1, 1)
	for _, c := range []struct {
		name string
		g    *voxel.Grid
		r    maths.Ray
	}{
		{"x axis at y 1.6", gx, maths.Ray{At: maths.V(-5, 1.6, 0), Dir: maths.V(1, 0, 0)}},
		{"x axis at y 2.0", gx, maths.Ray{At: maths.V(-5, 2.0, 0), Dir: maths.V(1, 0, 0)}},
		{"y axis at x 1.6", gy, maths.Ray{At: maths.V(1.6, -5, 0), Dir: maths.V(0, 1, 0)}},
		{"y axis at x 2.0", gy, maths.Ray{At: maths.V(2.0, -5, 0), Dir: maths.V(0, 1, 0)}},
		{"z axis at x 1.6", gy, maths.Ray{At: maths.V(1.6, 0, -5), Dir: maths.V(0, 0, 1)}},
		{"z axis at x 2.0", gy, maths.Ray{At: maths.V(2.0, 0, -5), Dir: maths.V(0, 0, 1)}},
	} {
		if d, ok := c.g.Hit(c.r, 0, math.Inf(1)); ok {
			t.Errorf("%s hit at %v", c.name, d)
		}
		if d, ok := marchHit(c.g, c.r, 0, 30); ok {
			t.Errorf("%s: the march finds a voxel at %v", c.name, d)
		}
	}
}

// A ray going the other way, backwards along any axis, meets the face
// nearest its start; and a direction of length two or a half gives the
// distance in lengths of that direction, so t times dir lands on the face.
func TestHitBackAlongAnAxisWithAnyLengthOfDir(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1) // a cube spanning minus half to half on each axis
	for _, c := range []struct {
		name     string
		at, dir  maths.Vec
		wantT    float64
		onFace   maths.Vec // the point t times dir gets to
		wantFace float64   // the coordinate of that point on its axis
		axis     int
	}{
		// from x 5 towards minus x; the face is at x 0.5
		{"minus x, unit", maths.V(5, 0.1, 0.2), maths.V(-1, 0, 0), 4.5, maths.V(0.5, 0.1, 0.2), 0.5, 0},
		{"minus x, length 2", maths.V(5, 0.1, 0.2), maths.V(-2, 0, 0), 2.25, maths.V(0.5, 0.1, 0.2), 0.5, 0},
		{"minus x, length 0.5", maths.V(5, 0.1, 0.2), maths.V(-0.5, 0, 0), 9, maths.V(0.5, 0.1, 0.2), 0.5, 0},
		// from y 5 towards minus y; the face is at y 0.5
		{"minus y, unit", maths.V(0.1, 5, 0.2), maths.V(0, -1, 0), 4.5, maths.V(0.1, 0.5, 0.2), 0.5, 1},
		{"minus y, length 2", maths.V(0.1, 5, 0.2), maths.V(0, -2, 0), 2.25, maths.V(0.1, 0.5, 0.2), 0.5, 1},
		// from z 5 towards minus z; the face is at z 0.5
		{"minus z, unit", maths.V(0.1, 0.2, 5), maths.V(0, 0, -1), 4.5, maths.V(0.1, 0.2, 0.5), 0.5, 2},
		{"minus z, length 0.5", maths.V(0.1, 0.2, 5), maths.V(0, 0, -0.5), 9, maths.V(0.1, 0.2, 0.5), 0.5, 2},
		// forwards along x, from minus 5; the face is at x minus 0.5
		{"plus x, length 2", maths.V(-5, 0.1, 0.2), maths.V(2, 0, 0), 2.25, maths.V(-0.5, 0.1, 0.2), -0.5, 0},
	} {
		d, ok := g.Hit(maths.Ray{At: c.at, Dir: c.dir}, 0, math.Inf(1))
		if !ok {
			t.Errorf("%s: missed", c.name)
			continue
		}
		if math.Abs(d-c.wantT) > 1e-9 {
			t.Errorf("%s: hit at t %v, wanted %v", c.name, d, c.wantT)
		}
		p := c.at.Add(c.dir.Scale(d))
		if math.Abs(coord(p, c.axis)-c.wantFace) > 1e-9 {
			t.Errorf("%s: t times dir lands at %v, wanted the face at %v on axis %d",
				c.name, p, c.wantFace, c.axis)
		}
		if !sameVec(p, c.onFace, 1e-9) {
			t.Errorf("%s: t times dir lands at %v, wanted %v", c.name, p, c.onFace)
		}
	}
}

// coord is the component of v on axis 0, 1 or 2 for x, y or z.
func coord(v maths.Vec, axis int) float64 {
	return [3]float64{v.X, v.Y, v.Z}[axis]
}

// A ray at forty-five degrees with a direction of length two crosses the
// walk's cell edges one way then the other, and meets the one filled cube
// on its minus x face at the time its own path says.
func TestHitDiagonalWithLongDir(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	// y is minus 2.8 plus 2t and x is minus 3 plus 2t, so the ray reaches
	// x minus 0.5 at t 1.25 with y at minus 0.3, inside the cube's face
	r := maths.Ray{At: maths.V(-3, -2.8, 0.1), Dir: maths.V(2, 2, 0)}
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-1.25) > 1e-9 {
		t.Fatalf("hit at %v, %v; wanted 1.25", d, ok)
	}
	if p := r.At.Add(r.Dir.Scale(d)); !sameVec(p, maths.V(-0.5, -0.3, 0.1), 1e-9) {
		t.Errorf("t times dir lands at %v, wanted the face at (-0.5, -0.3, 0.1)", p)
	}
}

// A ray that comes in through the far face of the box, the face at plus x
// when it travels back towards minus x, meets the filled cube in the last
// column straight away.
func TestHitEntersThroughTheFarFace(t *testing.T) {
	g := grid(3, 1, 1, 1)
	g.Set(2, 0, 0, 1) // spans x 0.5 to 1.5
	r := maths.Ray{At: maths.V(5, 0, 0), Dir: maths.V(-1, 0, 0)}
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-3.5) > 1e-9 {
		t.Errorf("hit at %v, %v; wanted 3.5", d, ok)
	}
}

// A ray that runs the full length of a grid through empty cells, and hits
// a filled cell only in the last one, is met there: the stepping loop has
// to go all the way along and find it before the bounds check ends it.
func TestHitRunsTheFullLengthToTheLastCell(t *testing.T) {
	g := grid(10, 2, 1, 1) // x from minus 5 to 5, y from minus 1 to 1
	g.Set(9, 1, 0, 1)      // spans x 4 to 5, y 0 to 1
	r := maths.Ray{At: maths.V(-10, 0.5, 0), Dir: maths.V(1, 0, 0)}
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-14) > 1e-9 {
		t.Errorf("hit at %v, %v; wanted 14", d, ok)
	}
	if d, ok := marchHit(g, r, 0, 30); !ok || math.Abs(d-14) > 1e-2 {
		t.Errorf("the march finds %v, %v", d, ok)
	}
}

// anti-test of TestHitRunsTheFullLengthToTheLastCell
func TestHitMissesThroughASideWithNoVoxel(t *testing.T) {
	// a ray that clears the one cube on its left, and leaves the box
	// through its plus y side with nothing filled on the way
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	r := maths.Ray{At: maths.V(-1.2, -5, 0), Dir: maths.V(0.1, 1, 0)}
	if d, ok := g.Hit(r, 0, math.Inf(1)); ok {
		t.Errorf("hit at %v through an empty side", d)
	}
	if d, ok := marchHit(g, r, 0, 30); ok {
		t.Errorf("the march finds a voxel at %v", d)
	}
	// and the full-length run of cells with no voxel in its row exits the
	// far side of the grid
	g2 := grid(10, 2, 1, 1)
	g2.Set(9, 1, 0, 1)
	low := maths.Ray{At: maths.V(-10, -0.5, 0), Dir: maths.V(1, 0, 0)}
	if d, ok := g2.Hit(low, 0, math.Inf(1)); ok {
		t.Errorf("hit at %v in the empty row", d)
	}
}

// Only the voxels after near are reported: from x minus 2 a ray meets the
// first voxel at 0.5 and the second at 2.5, and with near at 2 it is the
// second that counts.
func TestHitFindsTheVoxelAfterNear(t *testing.T) {
	g := grid(5, 1, 1, 1)
	g.Set(1, 0, 0, 1) // spans x minus 1.5 to minus 0.5
	g.Set(3, 0, 0, 1) // spans x 0.5 to 1.5
	r := maths.Ray{At: maths.V(-2, 0, 0), Dir: maths.V(1, 0, 0)}
	if d, ok := g.Hit(r, 0, math.Inf(1)); !ok || math.Abs(d-0.5) > 1e-9 {
		t.Errorf("from near 0: hit at %v, %v; wanted 0.5", d, ok)
	}
	if d, ok := g.Hit(r, 2, math.Inf(1)); !ok || math.Abs(d-2.5) > 1e-9 {
		t.Errorf("from near 2: hit at %v, %v; wanted 2.5", d, ok)
	}
}

// anti-test of TestHitFindsTheVoxelAfterNear
func TestHitIgnoresAVoxelBeforeNear(t *testing.T) {
	// only the first voxel, at 0.5 to 1.5 along the ray, is filled; with
	// near at 2 the ray has passed it, and nothing else is there
	g := grid(5, 1, 1, 1)
	g.Set(1, 0, 0, 1)
	r := maths.Ray{At: maths.V(-2, 0, 0), Dir: maths.V(1, 0, 0)}
	if d, ok := g.Hit(r, 2, math.Inf(1)); ok {
		t.Errorf("reported a voxel behind near at %v", d)
	}
	if d, ok := marchHit(g, r, 2, 30); ok {
		t.Errorf("the march finds a voxel at %v after near", d)
	}
}

// A ray that starts in a filled voxel reports a hit at near, since it is
// already in the thing; the voxel's far face is not what it meets.
func TestHitFromInsideAVoxelReportsNear(t *testing.T) {
	g := grid(5, 1, 1, 1)
	g.Set(2, 0, 0, 1) // spans x minus 0.5 to 0.5
	r := maths.Ray{At: maths.V(0, 0, 0), Dir: maths.V(1, 0, 0)}
	for _, near := range []float64{0, 0.3} {
		d, ok := g.Hit(r, near, math.Inf(1))
		if !ok || math.Abs(d-near) > 1e-9 {
			t.Errorf("from near %v: hit at %v, %v; wanted %v", near, d, ok, near)
		}
	}
}

// Normals on a lone voxel in the corner of a larger grid: each of its six
// faces, including the faces that open onto nothing at the grid's edge.
func TestNormalsOnEveryFaceOfACornerVoxel(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(0, 0, 0, 1) // centre minus 1 on each axis, spans minus 1.5 to minus 0.5
	c := maths.V(-1, -1, -1)
	for _, k := range []struct {
		offset maths.Vec
		want   maths.Vec
	}{
		{maths.V(0.5, 0.2, -0.1), maths.V(1, 0, 0)},
		{maths.V(-0.5, 0.1, 0.2), maths.V(-1, 0, 0)},
		{maths.V(0.1, 0.5, -0.2), maths.V(0, 1, 0)},
		{maths.V(-0.2, -0.5, 0.1), maths.V(0, -1, 0)},
		{maths.V(0.2, -0.1, 0.5), maths.V(0, 0, 1)},
		{maths.V(0.1, 0.2, -0.5), maths.V(0, 0, -1)},
	} {
		p := c.Add(k.offset)
		if n := g.Normal(p); n != k.want {
			t.Errorf("at %v the normal is %v, wanted %v", p, n, k.want)
		}
	}
}

// Normals on the outer faces of a 2 by 2 by 2 block of touching voxels: a
// block in the middle of a grid, and one in its corner, so the scan of the
// neighbours runs out at the grid's edge on one side.
func TestNormalsOnTheOuterFacesOfABlock(t *testing.T) {
	middle := grid(4, 4, 4, 1)
	corner := grid(4, 4, 4, 1)
	for x := 1; x <= 2; x++ {
		for y := 1; y <= 2; y++ {
			for z := 1; z <= 2; z++ {
				middle.Set(x, y, z, 1)
			}
		}
	}
	for x := 0; x <= 1; x++ {
		for y := 0; y <= 1; y++ {
			for z := 0; z <= 1; z++ {
				corner.Set(x, y, z, 1)
			}
		}
	}
	for _, k := range []struct {
		name string
		g    *voxel.Grid
		p    maths.Vec
		want maths.Vec
	}{
		{"middle, plus x", middle, maths.V(1, 0.3, -0.4), maths.V(1, 0, 0)},
		{"middle, minus x", middle, maths.V(-1, 0.3, -0.4), maths.V(-1, 0, 0)},
		{"middle, plus y", middle, maths.V(0.3, 1, -0.4), maths.V(0, 1, 0)},
		{"middle, minus y", middle, maths.V(0.3, -1, -0.4), maths.V(0, -1, 0)},
		{"middle, plus z", middle, maths.V(0.3, -0.4, 1), maths.V(0, 0, 1)},
		{"middle, minus z", middle, maths.V(0.3, -0.4, -1), maths.V(0, 0, -1)},
		{"corner, minus x at the grid edge", corner, maths.V(-2, -1.3, -0.4), maths.V(-1, 0, 0)},
		{"corner, plus x", corner, maths.V(0, -1.3, -0.4), maths.V(1, 0, 0)},
		{"corner, plus z", corner, maths.V(-1.3, -0.4, 0), maths.V(0, 0, 1)},
	} {
		if n := k.g.Normal(k.p); n != k.want {
			t.Errorf("%s at %v: normal %v, wanted %v", k.name, k.p, n, k.want)
		}
	}
}

// The faces on plus z and minus y of a lone voxel in the middle of a grid,
// the two faces TestNormalsAreFaces does not reach.
func TestNormalsOnTheOtherFacesOfACentreVoxel(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1) // spans minus 0.5 to 0.5 on each axis
	for _, k := range []struct {
		p, want maths.Vec
	}{
		{maths.V(0.2, -0.1, 0.5), maths.V(0, 0, 1)},
		{maths.V(-0.2, -0.5, 0.1), maths.V(0, -1, 0)},
	} {
		if n := g.Normal(k.p); n != k.want {
			t.Errorf("at %v the normal is %v, wanted %v", k.p, n, k.want)
		}
	}
}

// A smooth flat wall faces straight out of the wall, on the face of the
// wall nearest the point, as the sharp cube would.
func TestSmoothWallFacesOutOfTheWall(t *testing.T) {
	g := grid(5, 5, 5, 1)
	g.Smooth[1] = true
	g.Palette[1] = maths.RGB(0.5, 0.5, 0.5)
	for x := 0; x <= 1; x++ { // a wall two thick, from minus 2.5 to minus 0.5
		for y := range 5 {
			for z := range 5 {
				g.Set(x, y, z, 1)
			}
		}
	}
	p := maths.V(-0.5, 0.3, -0.2)
	if n := g.Normal(p); !sameVec(n, maths.V(1, 0, 0), 1e-9) {
		t.Errorf("smooth wall faces %v at %v, wanted plus x", n, p)
	}
}

// A smooth stair at forty-five degrees in x and y, where the existing
// stair is in y and z, faces along its slope: halfway between plus x and
// plus y. A sharp paint on the same stair faces its cube.
func TestSmoothStairInXFacesItsSlope(t *testing.T) {
	// a grid of 9 cubes a side, with the cube at index i centred on i minus
	// 4; filled where the centres' x plus y is below nought, the solid under
	// the line
	stair := func(smooth bool) *voxel.Grid {
		g := grid(9, 9, 9, 1)
		g.Smooth[1] = smooth
		for z := range 9 {
			for y := range 9 {
				for x := range 9 {
					if x+y < 8 {
						g.Set(x, y, z, 1)
					}
				}
			}
		}
		return g
	}
	// the cube centred on minus 1, 0, 0 is the surface cube; this point is
	// in the air just past its plus x face, and nearest to it
	p := maths.V(-0.4, 0.4, 0)
	s := 1 / math.Sqrt2
	if n := stair(true).Normal(p); !sameVec(n, maths.V(s, s, 0), 1e-9) {
		t.Errorf("smooth stair faces %v, wanted %v", n, maths.V(s, s, 0))
	}
	if n := stair(false).Normal(p); n != maths.V(1, 0, 0) {
		t.Errorf("sharp stair faces %v, wanted its cube's plus x", n)
	}
}

// A smooth voxel buried on every side has no slope of its own; its normal
// falls back to the cube face the point is furthest towards, and it is
// never zero.
func TestSmoothBuriedVoxelFallsBackToTheFace(t *testing.T) {
	g := grid(7, 7, 7, 1)
	g.Smooth[1] = true
	for x := range 7 {
		for y := range 7 {
			for z := range 7 {
				g.Set(x, y, z, 1)
			}
		}
	}
	// the centre cube, with its six neighbours and everything round it
	// filled; a point a little to plus x is nearest to it
	if n := g.Normal(maths.V(0.1, 0, 0)); n != maths.V(1, 0, 0) {
		t.Errorf("buried voxel faces %v, wanted plus x", n)
	}
	// a point further towards minus y is nearest to the same cube, and its
	// furthest face is minus y
	if n := g.Normal(maths.V(0.1, -0.3, 0.2)); n != maths.V(0, -1, 0) {
		t.Errorf("buried voxel faces %v, wanted minus y", n)
	}
}
