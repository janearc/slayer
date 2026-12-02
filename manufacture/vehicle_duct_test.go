package manufacture

import (
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestVehicleProfileLoftedDuctHasOpenRims(t *testing.T) {
	loft, _, err := readVehicleDuct([][]float64{
		{0, 0, 0, .78, .60, .15, .052, -21},
		{.25, 0, 0, .78, .60, .15, .052, -21},
		{1.5, .04, .06, .70, .64, .40, .046, 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	solid, err := loft.skin(cut{}).shaded(nil)
	if err != nil {
		t.Fatal(err)
	}
	boreRay := maths.Ray{At: maths.V(0, 0, -1), Dir: maths.ZAxis}
	if _, hit := solid.Hit(boreRay, 0, 3); hit {
		t.Fatal("a ray down the duct hit a closed face")
	}
	rimRay := maths.Ray{At: maths.V(.76, 0, -1), Dir: maths.ZAxis}
	if _, hit := solid.Hit(rimRay, 0, 1.1); !hit {
		t.Fatal("the opening has no front rim")
	}
	for _, at := range []maths.Vec{maths.V(.76, 0, .08), maths.V(-.76, 0, .08)} {
		if solid.Distance(at) >= 0 {
			t.Errorf("the duct has no material at %+v", at)
		}
	}
}

func TestVehicleProfileLoftedDuctRefusesCrossingStations(t *testing.T) {
	_, _, err := readVehicleDuct([][]float64{
		{0, 0, 0, .78, .60, .15, .052, -21},
		{.20, 0, 0, .78, .60, .15, .052, 21},
	})
	if err == nil {
		t.Fatal("crossing station planes were accepted")
	}
}

func TestVehicleProfilePowerUnitCatalogueResolvesGadgets(t *testing.T) {
	for name := range vehicleRows() {
		t.Run(name, func(t *testing.T) {
			model, err := VehicleNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			units, err := VehiclePowerUnits(model)
			if err != nil || len(units) != 1 {
				t.Fatalf("%s power units %+v %v", name, units, err)
			}
			row, err := KindNamed(units[0].Kind)
			if err != nil {
				t.Fatal(err)
			}
			stock, err := Make(row, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			if parts, err := stock.Things(maths.Local()); err != nil || len(parts) < 2 {
				t.Fatalf("staged power unit has %d surfaces, error %v", len(parts), err)
			}
			inventory, err := GadgetAssemblyInventoryOf(row)
			if err != nil || inventory == nil {
				t.Fatalf("missing power-unit inventory: %+v %v", inventory, err)
			}
			switch name {
			case "x-1", "x-15", "tomahawk-display":
				if inventory.MovingParts != 0 {
					t.Fatal("the museum exhibit has moving geometry")
				}
			default:
				if inventory.MovingParts == 0 {
					t.Fatal("the power unit has no moving display parts")
				}
			}
		})
	}
}

func TestVehicleProfileIntakeMouthsClearTheFuselage(t *testing.T) {
	for _, row := range []struct {
		model, fuselage, inlet string
		bore                   maths.Vec
		wall                   maths.Vec
	}{
		{"f-14", "airframe/fuselage", "propulsion/raked-intakes", maths.V(0.96, 1.25, -2.65), maths.V(2.118, 1.4775, -3.91)},
		{"f-15", "airframe/fuselage", "propulsion/shoulder-intakes", maths.V(1.14, 1.51, -3.47), maths.V(2.15, 1.5775, -3.91)},
		{"mig-29", "airframe/fuselage", "propulsion/intake-tunnels", maths.V(.84, .85, -2.72), maths.V(1.927, 1.1475, -3.04)},
		{"mig-25", "airframe/central-shell", "propulsion/boxed-intake-and-nacelle", maths.V(1.19, 1.53, -3.85), maths.V(2.576, 1.52, -4.425)},
		{"mig-31", "airframe/central-shell", "propulsion/boxed-intake-and-nacelle", maths.V(1.19, 1.54, -4.29), maths.V(2.576, 1.52, -4.745)},
	} {
		t.Run(row.model, func(t *testing.T) {
			profile, err := vehicleRows()[row.model].(*builtinVehicle).load()
			if err != nil {
				t.Fatal(err)
			}
			for _, hand := range []float64{-1, 1} {
				bore := maths.V(hand*row.bore.X, row.bore.Y, row.bore.Z)
				wall := maths.V(hand*row.wall.X, row.wall.Y, row.wall.Z)
				if vehiclePartEnclosesPoint(t, profile, row.fuselage, bore) ||
					vehiclePartEnclosesPoint(t, profile, row.inlet, bore) {
					t.Errorf("the inner edge of the opening is obstructed at %v", bore)
				}
				if !vehiclePartEnclosesPoint(t, profile, row.inlet, wall) {
					t.Errorf("could not find the outer wall at %v", wall)
				}
			}
		})
	}
}
