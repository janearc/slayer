package manufacture

import (
	"testing"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

func TestGadgetEnginesBuildTheirDistinctiveComponents(t *testing.T) {
	for _, specimen := range []struct {
		kind, component string
		count           int
	}{
		{"merlin-v12", "gadget exhaust", 24},
		{"shvetsov-ash-73tk", "gadget cooling fins", 18},
		{"desmosedici-stradale", "gadget exhaust", 4},
		{"detroit-diesel-8v-71", "gadget exhaust", 12},
		{"kuznetsov-nk-12", "gadget rotor blade", 8},
	} {
		t.Run(specimen.kind, func(t *testing.T) {
			row, err := KindNamed(specimen.kind)
			if err != nil {
				t.Fatal(err)
			}
			from := Sow(5)
			bounds, err := ExtentOf(row, from)
			if err != nil {
				t.Fatal(err)
			}
			for _, detail := range Complexities() {
				made, err := MakeWithComplexity(row, from, detail)
				if err != nil {
					t.Fatal(err)
				}
				if got := made.Bounds(); got != bounds || got.Min.Y != 0 {
					t.Fatalf("%s bounds = %v, want grounded %v", detail, got, bounds)
				}
				count := 0
				for _, part := range made.parts {
					if made.dressed[part.of].Name == specimen.component {
						count++
					}
					skin := part.skin()
					if len(skin) == 0 || geometry.Volume(skin) <= 0 {
						t.Fatalf("%s %s has no outward volume", detail, made.dressed[part.of].Name)
					}
					for _, face := range skin {
						for _, point := range face {
							if !gadgetPointIn(point, bounds) {
								t.Fatalf("%s point %v outside %v", detail, point, bounds)
							}
						}
					}
				}
				if count != specimen.count {
					t.Fatalf("%s has %d %s parts, want %d", detail, count, specimen.component, specimen.count)
				}
				if _, err := made.Things(maths.Local()); err != nil {
					t.Fatalf("%s cannot stage: %v", detail, err)
				}
			}
		})
	}
}

// anti-test of TestGadgetEnginesBuildTheirDistinctiveComponents
func TestGadgetBoundsCheckRejectsAPointBeyondTheFloor(t *testing.T) {
	bounds := maths.Box{Min: maths.V(-1, 0, -1), Max: maths.V(1, 2, 1)}
	if gadgetPointIn(maths.V(0, -0.01, 0), bounds) {
		t.Fatal("the bounds check accepted geometry below the floor")
	}
}

func gadgetPointIn(p maths.Vec, box maths.Box) bool {
	const roundoff = 1e-9
	return p.X >= box.Min.X-roundoff && p.X <= box.Max.X+roundoff &&
		p.Y >= box.Min.Y-roundoff && p.Y <= box.Max.Y+roundoff &&
		p.Z >= box.Min.Z-roundoff && p.Z <= box.Max.Z+roundoff
}
