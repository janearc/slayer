package voxel_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
)

// benchSide is how many voxels the benchmark grids have on a side, as many
// as a .vox model may.
const benchSide = 256

// benchRays is how many rays a benchmark goes round, so no one ray's luck
// is the number.
const benchRays = 1024

// ball is a grid benchSide voxels a side, one long, with a ball of radius
// 100 filled at its middle.
func ball(b *testing.B) *voxel.Grid {
	b.Helper()
	g := grid(benchSide, benchSide, benchSide, 1)
	const radius, middle = 100, benchSide / 2
	for z := range benchSide {
		for y := range benchSide {
			for x := range benchSide {
				dx, dy, dz := x-middle, y-middle, z-middle
				if dx*dx+dy*dy+dz*dz < radius*radius {
					g.Set(x, y, z, 1)
				}
			}
		}
	}
	return g
}

// toward is benchRays rays from a sphere of radius 300 about the grid to
// places within 50 of its middle, from a fixed seed.
func toward() []maths.Ray {
	rng := rand.New(rand.NewPCG(3, 5))
	rays := make([]maths.Ray, benchRays)
	for i := range rays {
		from := maths.V(rng.NormFloat64(), rng.NormFloat64(),
			rng.NormFloat64()).Unit().Scale(300)
		to := maths.V(rng.Float64()-0.5, rng.Float64()-0.5,
			rng.Float64()-0.5).Scale(100)
		rays[i] = maths.Ray{At: from, Dir: to.Sub(from).Unit()}
	}
	return rays
}

// A ray at a ball in a 256-cube grid walks the empty cubes to its edge.
func BenchmarkHitABallInA256Grid(b *testing.B) {
	g, rays := ball(b), toward()
	b.ResetTimer()
	for i := range b.N {
		g.Hit(rays[i%benchRays], 0, math.Inf(1))
	}
}

// A ray corner to corner through an empty 256-cube grid takes the most
// steps a ray through the grid can: one a cube, along all three axes.
func BenchmarkHitCornerToCornerOfAnEmpty256Grid(b *testing.B) {
	g := grid(benchSide, benchSide, benchSide, 1)
	r := maths.Ray{At: maths.V(-200, -199, -198),
		Dir: maths.V(1, 1, 1).Unit()}
	b.ResetTimer()
	for range b.N {
		if _, hit := g.Hit(r, 0, math.Inf(1)); hit {
			b.Fatal("an empty grid was met")
		}
	}
}
