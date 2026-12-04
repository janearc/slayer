package voxel

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

func TestFieldSurfaceRefinesCurvesAndKeepsSharedEdges(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	const radius = 2.3
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - radius, 1 }
	coarse, err := g.FieldSurface(sphere, 0)
	if err != nil {
		t.Fatal(err)
	}
	fine, err := g.FieldSurface(sphere, 0.015)
	if err != nil {
		t.Fatal(err)
	}
	base, mesh := coarse[0].Mesh.(*shape.Mesh), fine[0].Mesh.(*shape.Mesh)
	if len(mesh.Faces) <= len(base.Faces) {
		t.Fatalf("fine mesh has %d faces (coarse %d)", len(mesh.Faces), len(base.Faces))
	}
	edges := make(map[surfaceEdge]int)
	for _, face := range mesh.Faces {
		for i, a := range face {
			edges[edgeOf(a, face[(i+1)%3])]++
		}
	}
	for edge, uses := range edges {
		if uses != 2 {
			t.Fatalf("edge %v occurs %d times", edge, uses)
		}
	}
	for _, p := range mesh.Vertices {

		if delta := math.Abs(p.Len() - radius); delta > 0.002 {
			t.Fatalf("vertex %v misses sphere by %g", p, delta)
		}
	}
}

func TestFittedSurfaceRunsCustomSmootherAndRefusesBadOutput(t *testing.T) {
	g, err := New(maths.V(4, 4, 4), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(1, 1, 1, 1)
	calls := 0
	identity, err := g.FittedSurfaceWith(0.4, func(vertex SmoothingVertex) maths.Vec {
		calls++
		return vertex.Point
	})
	if err != nil || calls == 0 {
		t.Fatalf("custom smoothing calls %d, error %v", calls, err)
	}
	shift := maths.V(0.25, 0, 0)
	moved, err := g.FittedSurfaceWith(0.4, func(vertex SmoothingVertex) maths.Vec {
		return vertex.Point.Add(shift)
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := moved[0].Mesh.Bounds().Min, identity[0].Mesh.Bounds().Min.Add(shift); !got.Near(want, 1e-12) {
		t.Fatalf("custom smoother moved bounds to %v, want %v", got, want)
	}
	_, err = g.FittedSurfaceWith(0.4, func(vertex SmoothingVertex) maths.Vec {
		return maths.V(math.NaN(), 0, 0)
	})
	if err == nil {
		t.Fatal("a nonfinite position should be refused")
	}
}

func TestFieldSurfaceCutsBothPaintsAtTheSameBoundary(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	const boundary = 0.17
	parts, err := g.FieldSurface(func(p maths.Vec) (float64, Voxel) {
		if p.X < boundary {
			return p.Len() - 2.3, 1
		}
		return p.Len() - 2.3, 2
	}, 0.015)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 {
		t.Fatalf("got %d paints, want two", len(parts))
	}
	seam := make(map[maths.Vec]int)
	for _, part := range parts {
		for _, p := range part.Mesh.(*shape.Mesh).Vertices {
			if part.Paint == 1 && p.X > boundary+0.0003 || part.Paint == 2 && p.X < boundary-0.0003 {
				t.Fatalf("paint %d crosses the seam at %v", part.Paint, p)
			}
			if math.Abs(p.X-boundary) <= 0.0003 {
				seam[p]++
			}
		}
	}
	matched := 0
	for _, paints := range seam {
		if paints == 2 {
			matched++
		}
	}
	if matched < 3 {
		t.Fatalf("only %d shared seam vertices", matched)
	}
}
