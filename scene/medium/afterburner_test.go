package medium

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestAfterburnerCellsAndOneSidedBounds(t *testing.T) {
	plume := Afterburner{Length: 10, RadiusX: .5, RadiusZ: .27, Cells: 5, Core: true}
	peak := maths.V(0, 1, 0)
	dark := plume.Density(maths.V(0, 2, 0))
	if plume.Density(peak) <= 3*dark || plume.Density(maths.V(.07, 1, .86)) != 0 {
		t.Fatal("plume lost its cell contrast or flattened radial profile")
	}
	for _, point := range []maths.Vec{maths.V(0, -.001, 0), maths.V(0, 10, 0), maths.V(plume.Bounds().Max.X, 4, 0)} {
		if plume.Density(point) != 0 {
			t.Fatalf("nonzero density outside the plume at %v", point)
		}
	}
	later := plume.Tick(time.Second / 4)
	if later.Density(peak) == plume.Density(peak) ||
		later.(Timed).Tick(0).Density(peak) != plume.Density(peak) ||
		later.Bounds() != plume.Bounds() ||
		math.Abs(plume.Tick(time.Second).Density(peak)-plume.Density(peak)) > 1e-13 {
		t.Fatal("a plume must pulse reproducibly inside fixed bounds")
	}
}
