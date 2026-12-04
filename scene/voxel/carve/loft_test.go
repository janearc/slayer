package carve

import (
	"math"
	"strings"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestLoftKeepsStationsAndContinuousTangent(t *testing.T) {
	loft := Loft{Axis: "y", Sections: [][]float64{
		{0, 0, 0, 2, 2, 1, 1},
		{2, 0, 0, 3, 3, 1, 1},
		{7, 0, 0, 5, 5, 2, 1},
	}}
	if err := loft.check(); err != nil {
		t.Fatal(err)
	}
	solid := loft.solid()
	point := maths.V(3, 2, 0)
	if got := solid.distance(point); got != 0 {
		t.Fatalf("the intended station boundary is %g from the surface", got)
	}
	const step = 1e-4
	left := -solid.distance(point.Add(maths.V(0, -step, 0))) / step
	right := solid.distance(point.Add(maths.V(0, step, 0))) / step
	if math.Abs(left-right) > 0.001 || math.Abs(left) < 0.1 {
		t.Fatalf("one-sided tangents: %g and %g", left, right)
	}
	if got := solid.distance(maths.V(8, -0.1, 0)); got < 1 {
		t.Fatalf("the radial field still applies beyond the cap, got %g", got)
	}
	if got := solid.distance(maths.V(0, -0.1, 0)); got <= 0 {
		t.Fatalf("the axis cap must bound the loft, got %g", got)
	}
}

func TestLoftRefusesRepeatedStation(t *testing.T) {
	loft := Loft{Axis: "z", Sections: [][]float64{
		{2, 0, 0, 2, 2, 1, 0.4},
		{2, 0, 0, 3, 3, 1, 0.4},
	}}
	if err := loft.check(); err == nil || !strings.Contains(err.Error(), "increasing") {
		t.Fatalf("repeated station: %v", err)
	}
}

func TestLoftRecipeMakesAMeshWithASculptedShoulder(t *testing.T) {
	spec, err := Read([]byte(`dims: [10, 12, 10]
surface-tolerance: 0.03
palette: {1: [90, 90, 100]}
ops:
  - fill:
      loft:
        axis: y
        sections:
          - [1.3, 5, 5, 1.2, 1.1, 0.8, 1.0]
          - [5.4, 5, 5, 3.1, 2.1, 1.8, 0.35]
          - [10.7, 5, 5, 1.4, 1.3, 0.9, 1.0]
      paint: 1
`))
	if err != nil {
		t.Fatal(err)
	}
	_, parts, err := spec.Surface(0.65, 0.65, 0.15)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 1 || parts[0].Paint != 1 {
		t.Fatalf("expected one painted mesh, got %v", parts)
	}
}
