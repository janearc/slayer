package manufacture

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestFullWideV12FitsAcrossTheCycle(t *testing.T) {
	for _, view := range []string{rotatingAssembly, shortBlock, longBlock, assembledEngine, engineCutaway} {
		t.Run(view, func(t *testing.T) {
			row, err := NewVEngineAssembly(wideV12Spec, view)
			if err != nil {
				t.Fatal(err)
			}
			bounds, err := row.MountsAndBounds(-time.Second, time.Second)
			if err != nil || !bounds.BoundKnown {
				t.Fatalf("swept bound: %+v, %v", bounds, err)
			}
			made, err := row.madeAt(Sow(5), "demo")
			if err != nil {
				t.Fatal(err)
			}
			meshes, err := made.Things(maths.Local())
			if err != nil {
				t.Fatal(err)
			}
			for k := range 25 {
				at := time.Duration(k) * time.Second / 24
				entry, err := row.PoseAt(at)
				if err != nil {
					t.Fatal(err)
				}
				if len(entry.Parts) != 25+len(row.stationary())+len(row.rotors()) || entry.Parts[0].MeshID != "crankshaft" {
					t.Fatalf("missing rotating parts: %+v", entry.Parts)
				}
				for i := range 6 {
					for bank, side := range []float64{-1, 1} {
						pos := 1 + i*4 + bank*2
						rod, piston := entry.Parts[pos].Pose, entry.Parts[pos+1].Pose
						big := row.pinFrames(i)[bank].Within(entry.Parts[0].Pose).Out(maths.V(0, row.throw.radius, side*row.throw.pitchHalf))
						axis := row.layout.bank(side)
						wrist := axis.In(piston.Origin)
						if rod.Origin.Sub(big).Len() > 1e-10 || rod.Out(maths.V(0, row.throw.length, 0)).Sub(piston.Origin).Len() > 1e-10 ||
							math.Abs(wrist.X) > 1e-10 || math.Abs(wrist.Z-row.layout.station(i)) > 1e-10 {
							t.Fatalf("closure at %v on throw %d, side %g", at, i, side)
						}
					}
				}
				for _, mesh := range meshes {
					box := transformed(mesh.Shape.Bounds(), mesh.At(at))
					covered := enclosing(bounds.Bounds, box)
					if covered != bounds.Bounds {
						t.Fatalf("%s left its swept bound at %v: %v", mesh.Material.Name, at, box)
					}
				}
			}
			a, err := row.PoseAt(time.Second / 4)
			if err != nil {
				t.Fatal(err)
			}
			b, err := row.PoseAt(-3 * time.Second / 4)
			baseParts := len(a.Parts) - len(row.rotors())
			if err != nil || !reflect.DeepEqual(a.Parts[:baseParts], b.Parts[:baseParts]) {
				t.Fatalf("repeated phase differed after backwards sample: %v", err)
			}
			replay, err := row.PoseAt(time.Second / 4)
			if err != nil || !reflect.DeepEqual(a.Parts, replay.Parts) {
				t.Fatalf("replaying the scene time differed after sampling backwards: %v", err)
			}
			start, err := row.PoseAt(0)
			if err != nil {
				t.Fatal(err)
			}
			for i, rotor := range row.rotors() {
				first, second := start.Parts[baseParts+i].Pose, a.Parts[baseParts+i].Pose
				if first.Origin != second.Origin || first.Orientation == second.Orientation {
					t.Fatalf("%s did not rotate around its installed axis", rotor.name)
				}
			}
		})
	}
}

func TestFullWideV12NeedsAllCrankPhases(t *testing.T) {
	spec := wideV12Spec
	layout := *spec.RotatingThrow
	layout.CrankPhasesDeg = layout.CrankPhasesDeg[:5]
	spec.RotatingThrow = &layout
	if _, err := NewVEngineAssembly(spec, assembledEngine); err == nil {
		t.Fatal("six-throw engine accepted five crank phases")
	}
}
