package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestVehicleTruckCrankAndWristSeatsStayMated(t *testing.T) {
	for kind, cylinders := range map[string]int{"hemtt": 6, "kamaz": 8, "unimog": 4, "tatra": 8, "scania-r": 6, "daf-xf": 6} {
		t.Run(kind, func(t *testing.T) {
			model, err := VehicleNamed(kind)
			if err != nil {
				t.Fatal(err)
			}
			profile, err := vehicleProfileOf(model)
			if err != nil || len(profile.bays) != 1 {
				t.Fatalf("expected one truck bay, got %d, error %v", len(profile.bays), err)
			}
			parts := make(map[string]mechanismPart)
			for _, part := range profile.bays[0].model.parts {
				parts[part.path] = part
			}
			throws := cylinders
			if cylinders == 8 {
				throws = 4
			}
			const tolerance = 2e-6
			for index := range cylinders {
				root := fmt.Sprintf("cranktrain/cylinder-%d", index+1)
				big := parts[root+"/connecting-rod/big-end"]
				little := parts[root+"/connecting-rod/small-end"]
				wrist := parts[root+"/piston/wrist-pin"]
				pin := parts[fmt.Sprintf("cranktrain/shaft/crank-pin-%d", index%throws+1)]
				if big.motion == nil || little.motion == nil || wrist.motion == nil || pin.motion == nil {
					t.Fatal("missing display linkage at", root)
				}
				for _, at := range []time.Duration{-337 * time.Millisecond, 0, 173 * time.Millisecond} {
					a, b := pin.motion.At(at), big.motion.At(at)
					offset := b.Origin.Sub(a.Origin)
					axial := offset.Dot(a.Orientation.Z)
					axis := math.Abs(a.Orientation.Z.Dot(b.Orientation.Z))
					if math.Abs(1-axis) > tolerance || offset.Sub(a.Orientation.Z.Scale(axial)).Len() > tolerance ||
						math.Abs(axial)+big.solid.Length/2 > pin.solid.Length/2 || big.solid.Bore <= pin.solid.Radius {
						t.Fatalf("%s crankpin disengaged at %v", root, at)
					}
					c, d := little.motion.At(at), wrist.motion.At(at)
					if !c.Origin.Near(d.Origin, tolerance) || math.Abs(1-math.Abs(c.Orientation.Z.Dot(d.Orientation.Z))) > tolerance ||
						little.solid.Bore <= wrist.solid.Radius {
						t.Fatalf("%s wrist pin disengaged at %v", root, at)
					}
				}
			}
			if cylinders == 8 {
				for station := 1; station <= throws; station++ {
					left := parts[fmt.Sprintf("cranktrain/cylinder-%d/connecting-rod/big-end", station)]
					right := parts[fmt.Sprintf("cranktrain/cylinder-%d/connecting-rod/big-end", station+throws)]
					space := math.Abs(left.motion.At(0).Origin.Z - right.motion.At(0).Origin.Z)
					if space <= (left.solid.Length+right.solid.Length)/2 {
						t.Fatalf("both rods claim the same seat at throw %d", station)
					}
				}
			}
		})
	}
}

func TestVehicleInstalledProfilesStageCheckedGuests(t *testing.T) {
	for name := range vehicleRows() {
		t.Run(name, func(t *testing.T) {
			vehicle, err := VehicleNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			fits, err := VehicleInstallations(vehicle)
			if err != nil {
				t.Fatal(err)
			}
			if name == "tomahawk-display" {
				if len(fits) != 0 {
					t.Fatal("exterior display unexpectedly has an installation")
				}
				return
			}
			units, _ := VehiclePowerUnits(vehicle)
			if len(units) != 1 || len(fits) != units[0].Count {
				t.Fatalf("installations %+v for power units %+v", fits, units)
			}
			for _, fit := range fits {
				if fit.Guest != units[0].Kind || fit.Fit.HasViolation() || !containsVehicleBounds(fit.Cavity, fit.Swept) {
					t.Fatalf("invalid installation %+v", fit)
				}
			}
			exterior, err := Make(vehicle, Sow(1))
			if err != nil || exterior.PartCount() < 200 {
				t.Fatalf("exterior has %d parts, error %v", exterior.PartCount(), err)
			}
			installed, err := VehicleAssembly(vehicle)
			if err != nil {
				t.Fatal(err)
			}
			made, err := Make(installed, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			parts, err := made.Things(maths.Local())
			if err != nil {
				t.Fatal(err)
			}
			for _, piece := range parts {
				for _, at := range []time.Duration{-317 * time.Millisecond, 0, 177 * time.Millisecond} {
					if !containsVehicleBounds(made.Bounds(), transformed(piece.Shape.Bounds(), piece.At(at))) {
						t.Fatalf("installed geometry leaves declared extent at %v", at)
					}
				}
			}
		})
	}
}

func TestVehicleInstalledBayRejectsInvalidFit(t *testing.T) {
	const raw = `version: 1
name: mount-control
mounts:
  bench: {at: [0.5,0.7,0.1], turn-deg: [0,30,0]}
power-units:
  - {kind: mercedes-om934-display, count: 2}
bays:
  - {name: engine, host-mount: bench, guest: mercedes-om934-display, guest-mount: case-datum, min: [-0.8,-0.5,-0.7], max: [0.8,0.8,0.7], wall: 0.04, clearance: 0.04}
parts:
  - {name: plinth, shape: box, size: [0.3,0.1,0.3]}
`
	good, err := ReadVehicleProfile("bench", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	row, _ := vehicleProfileOf(good)
	bay := row.bays[0]
	mate, _ := VehicleMount(good, "bench")
	if !bay.guest.Origin.Near(mate.Origin, 1e-12) || !bay.guest.Orientation.Z.Near(mate.Orientation.Z, 1e-12) {
		t.Fatal("installed guest lost the rotated host datum")
	}
	for _, bad := range []struct{ from, to, problem string }{
		{"min: [-0.8,-0.5,-0.7]", "min: [-0.1,-0.5,-0.7]", "swept clearance"},
		{"guest-mount: case-datum", "guest-mount: crank-output", "moves or is not rigid"},
		{"guest-mount: case-datum", "guest-mount: absent", "does not export mount"},
		{"clearance: 0.04}", "clearance: 0.04, omit: [missing]}", "omitted guest components"},
	} {
		_, err := ReadVehicleProfile("bench", []byte(strings.Replace(raw, bad.from, bad.to, 1)))
		if err == nil || !strings.Contains(err.Error(), bad.problem) {
			t.Fatalf("expected %q, got %v", bad.problem, err)
		}
	}
	_, entries, _ := strings.Cut(raw, "\nbays:\n")
	first, _, _ := strings.Cut(entries, "\n")
	duplicate := strings.Replace(raw, "\nparts:", "\n"+first+"\nparts:", 1)
	_, err = ReadVehicleProfile("bench", []byte(duplicate))
	if err == nil || !strings.Contains(err.Error(), "duplicate bay or claimed seat") {
		t.Fatalf("duplicate seat: %v", err)
	}
	nearby := strings.Replace(raw, "\npower-units:", "\n  neighbour: {at: [0.51,0.7,0.1]}\npower-units:", 1)
	second := strings.NewReplacer("name: engine", "name: second", "host-mount: bench", "host-mount: neighbour").Replace(first)
	overlap := strings.Replace(nearby, "\nparts:", "\n"+second+"\nparts:", 1)
	_, err = ReadVehicleProfile("bench", []byte(overlap))
	if err == nil || !strings.Contains(err.Error(), "swept volume overlaps") {
		t.Fatalf("overlapping guests: %v", err)
	}
}
