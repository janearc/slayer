package voxel_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/voxel"
)

// A grid answers a ray exactly and knows its normals. Slayer's shape
// package keeps the normal interface to itself, so it is named here.
var (
	_ shape.Hitter = (*voxel.Grid)(nil)
	_ interface {
		Normal(point maths.Vec) maths.Vec
	} = (*voxel.Grid)(nil)
)

// A ray straight at a tower meets its front face where the slow march
// says, and a ray past it misses.
func TestHitMeetsTheFaceTheMarchDoes(t *testing.T) {
	g := grid(1, 3, 1, 1)
	for y := range 3 {
		g.Set(0, y, 0, 1)
	}
	r := maths.Ray{At: maths.V(0, 0.2, 5), Dir: maths.V(0, 0, -1)}
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-4.5) > 1e-9 {
		t.Errorf("hit at %v, %v; wanted 4.5", d, ok)
	}
	if _, ok := g.Hit(maths.Ray{At: maths.V(2, 0.2, 5),
		Dir: maths.V(0, 0, -1)}, 0, math.Inf(1)); ok {
		t.Error("a ray past the tower hit it")
	}
	if _, ok := g.Hit(r, 0, 4); ok {
		t.Error("a ray too short to reach the tower hit it")
	}
}

// Across a random grid, from random places in random directions, the
// exact hit lands where the distance is nought and nothing filled is met
// before it: what the march would find, found by stepping.
func TestHitAgreesWithTheDistance(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 11))
	g := grid(6, 5, 4, 0.5)
	for i := 0; i < 40; i++ {
		g.Set(rng.IntN(6), rng.IntN(5), rng.IntN(4), 1)
	}
	for i := 0; i < 400; i++ {
		at := maths.V(rng.Float64()*12-6, rng.Float64()*10-5,
			rng.Float64()*8-4)
		dir := maths.V(rng.Float64()-0.5, rng.Float64()-0.5,
			rng.Float64()-0.5).Unit()
		if g.Distance(at) < 0 {
			continue // inside a voxel; a march would not start here
		}
		r := maths.Ray{At: at, Dir: dir}
		d, ok := g.Hit(r, 0, math.Inf(1))
		if !ok {
			// nothing along the ray should be inside
			for s := 0.0; s < 20; s += 0.01 {
				if g.Distance(r.At.Add(r.Dir.Scale(s))) < -1e-9 {
					t.Fatalf("missed: %v is inside at %v", r, s)
				}
			}
			continue
		}
		p := r.At.Add(r.Dir.Scale(d))
		if dist := g.Distance(p); math.Abs(dist) > 1e-6 {
			t.Fatalf("%v hit at %v, %v from a surface", r, d, dist)
		}
		for s := 0.0; s < d-1e-6; s += 0.01 {
			if g.Distance(r.At.Add(r.Dir.Scale(s))) < -1e-9 {
				t.Fatalf("%v hit at %v but was inside at %v", r, d, s)
			}
		}
	}
}

// A ray starting inside the box of an empty grid misses, and one starting
// inside the box of a filled grid finds the cube ahead.
func TestHitFromInsideTheBox(t *testing.T) {
	g := grid(4, 4, 4, 1)
	r := maths.Ray{At: maths.V(0, 0, 0), Dir: maths.V(1, 0, 0)}
	if _, ok := g.Hit(r, 0, math.Inf(1)); ok {
		t.Error("an empty grid was hit")
	}
	g.Set(3, 2, 2, 1)
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-1) > 1e-9 {
		t.Errorf("hit at %v, %v; wanted 1", d, ok)
	}
}

// Normals are the cube's faces: on each face of a lone voxel, that face.
func TestNormalsAreFaces(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	for _, c := range []struct{ p, want maths.Vec }{
		{maths.V(0.5, 0.1, -0.2), maths.V(1, 0, 0)},
		{maths.V(-0.5, 0.1, 0.2), maths.V(-1, 0, 0)},
		{maths.V(0.1, 0.5, 0.3), maths.V(0, 1, 0)},
		{maths.V(0.2, -0.3, -0.5), maths.V(0, 0, -1)},
	} {
		if n := g.Normal(c.p); n != c.want {
			t.Errorf("at %v the normal is %v, wanted %v", c.p, n, c.want)
		}
	}
}

// A smooth paint on a stair of voxels faces along the stair's slope,
// and on a flat top it still faces straight up; a sharp paint on the
// same stair faces its cube.
func TestSmoothPaintFacesTheSlope(t *testing.T) {
	stair := func(smooth bool) *voxel.Grid {
		g := grid(9, 9, 9, 1)
		g.Smooth[1] = smooth
		for z := range 9 {
			for y := range 9 {
				for x := range 9 {
					// a wedge: filled where y is under z, a stair at
					// forty-five degrees facing up and toward minus z
					if y < z {
						g.Set(x, y, z, 1)
					}
				}
			}
		}
		return g
	}
	// a point on the top face of the step at y 3, z 4, mid grid
	p := maths.V(0, -0.5+0.001, 0)
	want := maths.V(0, 1, -1).Unit()
	n := stair(true).Normal(p)
	if !n.Near(want, 0.15) {
		t.Errorf("smooth stair faces %v, wanted about %v", n, want)
	}
	if n := stair(false).Normal(p); n != maths.V(0, 1, 0) {
		t.Errorf("sharp stair faces %v, wanted straight up", n)
	}
	flat := grid(9, 9, 9, 1)
	flat.Smooth[1] = true
	for z := range 9 {
		for x := range 9 {
			for y := range 4 {
				flat.Set(x, y, z, 1)
			}
		}
	}
	if n := flat.Normal(maths.V(0, -0.5+0.001, 0)); !n.Near(
		maths.V(0, 1, 0), 1e-9) {
		t.Errorf("smooth flat top faces %v, wanted straight up", n)
	}
}

// A ray that goes nowhere meets nothing, and returns.
func TestHitWithNoDirection(t *testing.T) {
	g := grid(2, 2, 2, 1)
	g.Set(1, 1, 1, 1)
	if _, ok := g.Hit(maths.Ray{At: maths.V(0, 0, 0)}, 0, math.Inf(1)); ok {
		t.Error("a ray with no direction hit something")
	}
}

// On a flat wall of two voxels the seam between them is not a surface: a
// point on the seam faces out of the wall, as the points either side do.
// anti-test of TestNormalsAreFaces
func TestNormalOnASeamFacesOutOfTheWall(t *testing.T) {
	g := grid(2, 1, 1, 1)
	g.Set(0, 0, 0, 1)
	g.Set(1, 0, 0, 1)
	for _, x := range []float64{-0.3, -1e-13, 0, 1e-13, 0.3} {
		if n := g.Normal(maths.V(x, 0.1, 0.5)); n != maths.V(0, 0, 1) {
			t.Errorf("at x %v the normal is %v, wanted out of the wall", x, n)
		}
	}
}
