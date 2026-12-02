package manufacture

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestVehicleProfileStockStagesWithinBounds(t *testing.T) {
	for name := range vehicleRows() {
		t.Run(name, func(t *testing.T) {
			row, err := KindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			extent, err := ExtentOf(row, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			made, err := Make(row, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			parts, err := made.Things(maths.Local())
			if err != nil || len(parts) == 0 {
				t.Fatalf("native parts: %d, error: %v", len(parts), err)
			}
			for _, at := range []time.Duration{0, 173 * time.Millisecond, -337 * time.Millisecond} {
				for i, part := range parts {
					bounds := transformed(part.Shape.Bounds(), part.At(at))
					if !containsVehicleBounds(extent, bounds) {
						t.Errorf("part %d at %v: bounds %+v leave %+v", i, at, bounds, extent)
					}
				}
			}
		})
	}
}

func containsVehicleBounds(outer, inner maths.Box) bool {
	const padding = 1e-7
	return inner.Min.X >= outer.Min.X-padding && inner.Min.Y >= outer.Min.Y-padding && inner.Min.Z >= outer.Min.Z-padding &&
		inner.Max.X <= outer.Max.X+padding && inner.Max.Y <= outer.Max.Y+padding && inner.Max.Z <= outer.Max.Z+padding
}

func TestVehicleProfileMountsAndCounterRotation(t *testing.T) {
	row, err := KindNamed("ka-50")
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	host := maths.NewSubspace(maths.V(6, 2, 4), maths.Rotation(maths.YAxis, math.Pi/7), 1)
	parts, err := made.Things(host)
	if err != nil {
		t.Fatal(err)
	}
	for mount, expected := range map[string]float64{"rotors/lower": .43, "rotors/upper": -.43} {
		frame, err := VehicleMount(row, mount)
		if err != nil {
			t.Fatal(err)
		}
		wantOrigin := host.Out(frame.Origin)
		matches := 0
		const timeStep = 180 * time.Millisecond
		for _, part := range parts {
			start := part.At(0)
			if !start.Origin.Near(wantOrigin, 1e-8) {
				continue
			}
			matches++
			for _, at := range []time.Duration{timeStep, -timeStep, timeStep} {
				pose := part.At(at)
				want := maths.Rotation(maths.YAxis, fullTurn*expected*at.Seconds()).Out(start.Orientation.Out(maths.XAxis))
				if !pose.Origin.Near(wantOrigin, 1e-8) || !pose.Orientation.Out(maths.XAxis).Near(want, 1e-8) {
					t.Errorf("%s does not sample expected rotation at %v", mount, at)
				}
			}
		}
		if matches == 0 {
			t.Errorf("%s has no staged geometry", mount)
		}
	}
}

func TestVehicleProfileMountsStockGadget(t *testing.T) {
	raw := []byte(`version: 1
name: installation-fixture
mounts:
  engine: {at: [0.5, 1.8, 0], turn-deg: [0, 90, 0]}
parts:
  - {name: power, shape: stock, stock: wide-v12-assembled-engine, mount: engine}
`)
	row, err := ReadVehicleProfile("fixture.yaml", raw)
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	parts, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range parts {
		if !part.At(0).Orientation.Out(maths.XAxis).Near(part.At(225*time.Millisecond).Orientation.Out(maths.XAxis), 1e-8) {
			return
		}
	}
	t.Fatal("installed gadget lost its timed motion")
}

func TestVehicleProfileDisplayJoins(t *testing.T) {
	type joinWitness struct {
		parts [2]string
		point maths.Vec
	}
	for _, model := range []struct {
		name  string
		joins []joinWitness
	}{
		{"caspian-sea-monster", []joinWitness{
			{[2]string{"surfaces/high-tailplane", "surfaces/fin"}, maths.V(0.12, 19.65, 36)},
			{[2]string{"surfaces/ground-effect-plane", "hull/wingtip-floats"}, maths.V(17.94, 3.7, 9.7)},
		}},
		{"dallara-f312-chassis", []joinWitness{
			{[2]string{"chassis/front-wing", "chassis/front-wing-stays"}, maths.V(0.066, 0.183, -1.984)},
			{[2]string{"body/raised-nose", "chassis/front-wing-stays"}, maths.V(0.066, 0.275, -1.984)},
		}},
		{"ariel-atom-4-chassis", []joinWitness{
			{[2]string{"chassis/roll-hoop", "chassis/roll-hoop-stays"}, maths.V(0.285, 0.647, 0.4)},
			{[2]string{"chassis/upper-perimeter", "chassis/roll-hoop-stays"}, maths.V(0.56, 0.709, 0.4)},
		}},
	} {
		t.Run(model.name, func(t *testing.T) {
			profile, err := vehicleRows()[model.name].(*builtinVehicle).load()
			if err != nil {
				t.Fatal(err)
			}
			for _, join := range model.joins {
				for _, hand := range []float64{-1, 1} {
					at := maths.V(hand*join.point.X, join.point.Y, join.point.Z)
					for _, name := range join.parts {
						if !vehiclePartEnclosesPoint(t, profile, name, at) {
							t.Errorf("%s does not contain the join witness at %v", name, at)
						}
					}
				}
			}
		})
	}
}

func vehiclePartEnclosesPoint(t *testing.T, profile vehicleProfile, name string, at maths.Vec) bool {
	t.Helper()
	for _, item := range profile.parts {
		if item.spec.Name != name {
			continue
		}
		build := &showcaseBuild{gadgetAssembly{instrumentAssembly{fine: cut{around: 24}}}}
		item.draw(build)
		if build.trouble != nil {
			t.Fatal(build.trouble)
		}
		for _, piece := range build.object.parts {
			mesh, err := piece.skin().shaded(nil)
			if err != nil {
				t.Fatal(err)
			}
			if mesh.Distance(item.frame.In(at)) < 0 {
				return true
			}
		}
	}
	return false
}
