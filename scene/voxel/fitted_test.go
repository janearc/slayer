package voxel

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

func TestFittedVoxelRoundsTheSilhouetteAndShading(t *testing.T) {
	grid, err := New(maths.V(12, 12, 12), 0.02)
	if err != nil {
		t.Fatal(err)
	}
	for z := range 12 {
		for y := range 12 {
			for x := range 12 {
				if grid.centre(x, y, z).Len() < 0.105 {
					grid.Set(x, y, z, 1)
				}
			}
		}
	}
	flat, err := grid.FittedSurface(0)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := grid.FittedSurface(1)
	if err != nil {
		t.Fatal(err)
	}
	plain := flat[0].Mesh.(*shape.MeshGroup)
	mesh := wrapped[0].Mesh.(*shape.Mesh)
	if !mesh.Smooth || len(mesh.Normals) != len(mesh.Vertices) {
		t.Fatal("the fitted surface does not have smooth corner normals")
	}
	for _, x := range []float64{0.027, 0.057} {
		ray := maths.NewRay(maths.V(x, 0.031, 1), maths.V(0, 0, -1))
		before, flatHit := plain.Hit(ray, 0, 2)
		after, meshHit := mesh.Hit(ray, 0, 2)
		if !flatHit || !meshHit || math.Abs(after-before) < 1e-5 {
			t.Errorf("expected a geometric change at x=%g: flat %g, fitted %g", x, before, after)
		}
		at := ray.Point(after)
		if normal := mesh.Normal(at); normal.Dot(at.Unit()) < 0.88 {
			t.Errorf("normal %v points away from the rounded surface at %v", normal, at)
		}
	}
}

func TestFittedVoxelKeepsCavityWallsAndTheFloor(t *testing.T) {
	grid, err := New(maths.V(7, 7, 7), 0.1)
	if err != nil {
		t.Fatal(err)
	}
	for z := range 7 {
		for y := range 7 {
			for x := range 7 {
				if x < 2 || x > 4 || y < 2 || y > 4 || z < 2 || z > 4 {
					grid.Set(x, y, z, 1)
				}
			}
		}
	}
	wrapped, err := grid.FittedSurface(0.85)
	if err != nil {
		t.Fatal(err)
	}
	mesh := wrapped[0].Mesh.(*shape.Mesh)
	if difference := math.Abs(mesh.Bounds().Min.Y - grid.Bounds().Min.Y); difference > 1e-10 {
		t.Errorf("the voxel floor moved by %g", difference)
	}
	ray := maths.NewRay(maths.V(0.01, 0.02, 0), maths.XAxis)
	distance, hit := mesh.Hit(ray, 0, 1)
	if !hit || distance < 0.10 || distance > 0.20 {
		t.Fatalf("expected to hit the cavity wall, got %g (hit %v)", distance, hit)
	}
	if got := mesh.Normal(ray.Point(distance)); got.X > -0.9 {
		t.Errorf("cavity wall points %v instead of inward", got)
	}
}

func TestFittedVoxelPaintsSharePositionsAndNormals(t *testing.T) {
	grid, err := New(maths.V(6, 6, 6), 0.05)
	if err != nil {
		t.Fatal(err)
	}
	for z := range 6 {
		for y := range 6 {
			for x := range 6 {
				paint := Voxel(1)
				if x >= 3 {
					paint = 2
				}
				grid.Set(x, y, z, paint)
			}
		}
	}
	wrapped, err := grid.FittedSurface(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(wrapped) != 2 {
		t.Fatalf("got %d paint meshes, want two", len(wrapped))
	}
	first, second := wrapped[0].Mesh.(*shape.Mesh), wrapped[1].Mesh.(*shape.Mesh)
	normals := make(map[maths.Vec]maths.Vec)
	for i, point := range first.Vertices {
		normals[point] = first.Normals[i]
	}
	shared := 0
	for i, point := range second.Vertices {
		if normal, found := normals[point]; found {
			shared++
			if normal != second.Normals[i] {
				t.Errorf("the palette seam has different normals at %v", point)
			}
		}
	}
	if shared == 0 {
		t.Error("the palette meshes have no shared vertices")
	}
}
