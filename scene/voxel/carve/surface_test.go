package carve

import (
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

func TestRecipeSurfacesCombineCurvedAndConvexGeometry(t *testing.T) {
	spec, err := Read([]byte(`dims: [12, 12, 12]
surface-tolerance: 0.025
palette:
  1: [120, 40, 20]
  2: [20, 140, 80]
ops:
  - fill:
      convex:
        min: [1, 1, 0]
        max: [11, 11, 8]
        planes: [[1, 0, 0.625, 11], [-1, 0, 0.625, -1], [0, 1, 0.625, 11], [0, -1, 0.625, -1]]
      paint: 1
  - fill:
      ellipsoid: {centre: [6, 6, 7], radii: [2.3, 2.3, 2.3]}
      paint: 2
  - carve:
      capsule: {from: [0, 6, 3], to: [12, 6, 3], radius: 1.15}
`))
	if err != nil {
		t.Fatal(err)
	}
	_, parts, err := spec.Surface(1, 1, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 || parts[0].Paint != 1 || parts[1].Paint != 2 {
		t.Fatalf("two paints, got %v", parts)
	}
	ray := maths.Ray{At: maths.V(-7, -3, 0), Dir: maths.XAxis}
	for _, part := range parts {
		if _, hit := part.Mesh.(shape.Hitter).Hit(ray, 0, 14); hit {
			t.Fatal("the subtractive tunnel must stay open")
		}
	}
}
