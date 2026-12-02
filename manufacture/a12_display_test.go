package manufacture

import (
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestA12DisplaySharesJ58OutletFrames(t *testing.T) {
	makeStudy := func(view string, lit bool) good {
		t.Helper()
		row, err := JetDisplayEffect(A12DisplayKind, view, lit)
		if err != nil {
			t.Fatal(err)
		}
		made, err := MakeWithComplexity(row, Sow(5), "quick")
		if err != nil {
			t.Fatal(err)
		}
		return made
	}
	cold, burning, exposed := makeStudy("", false), makeStudy("", true), makeStudy("cutaway", false)
	if cold.Bounds() != burning.Bounds() || cold.PartCount() != burning.PartCount() ||
		len(cold.LocalVolumes()) != 0 || exposed.PartCount() <= cold.PartCount() {
		t.Fatal("the optic effect changed the airframe or the cutaway lost the engine")
	}
	volumes := burning.LocalVolumes()
	if len(volumes) != 4 {
		t.Fatalf("two outlets should each carry core and halo, got %d fields", len(volumes))
	}
	for i, side := range []float64{-1, 1} {
		outlet := a12Outlet(side, j58Display)
		if outlet.Orientation.Y.Dot(maths.ZAxis) < .999 {
			t.Fatal("outlet does not point aft")
		}
		for _, volume := range volumes[2*i : 2*i+2] {
			if volume.Motion.At(0) != outlet {
				t.Fatalf("plume moved from the J58 outlet %v", outlet.Origin)
			}
		}
	}
}
