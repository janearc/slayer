package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestWideV12BuildsIndependentBanksAndAccessories(t *testing.T) {
	spec, err := ReadVEngineDisplay("wide-v12.yaml", wideV12Raw)
	if err != nil {
		t.Fatal(err)
	}
	if got := spec.DisplacementLitres(); math.Abs(got-6.626797) > 0.00001 {
		t.Fatalf("displacement = %.9f litres", got)
	}
	row, err := VEngineDisplay(spec)
	if err != nil {
		t.Fatal(err)
	}
	forms := vEngineLayout{spec: spec, bore: .125, stroke: .045}
	one := forms.bank(-1).Orientation.Y
	other := forms.bank(1).Orientation.Y
	if math.Abs(one.Dot(other)+0.5) > 1e-12 {
		t.Fatalf("bank axes %v and %v do not open 120 degrees", one, other)
	}
	for _, detail := range Complexities() {
		made, err := MakeWithComplexity(row, Sow(5), detail)
		if err != nil {
			t.Fatal(err)
		}
		counts := map[slot]int{}
		for _, p := range made.parts {
			counts[p.of]++
			for _, f := range p.skin() {
				for _, point := range f {
					if !gadgetPointIn(point, made.Bounds()) {
						t.Fatalf("%s point %v outside %v", detail, point, made.Bounds())
					}
				}
			}
		}
		for role, want := range map[slot]int{
			engineValve: 60, enginePlug: 36, engineInjector: 12,
			engineCooler: 2, engineTurboHousing: 2, engineSupercharger: 1,
			engineGenerator: 1, engineHydraulicUnit: 1, engineOilPump: 1,
			engineOilTank: 1, engineExhaustPort: 4,
		} {
			if counts[role] != want {
				t.Errorf("%s %s: %d parts, want %d", detail, made.dressed[role].Name, counts[role], want)
			}
		}
		if _, err := made.Things(maths.Local()); err != nil {
			for i, p := range made.parts {
				isolated := good{parts: []part{p}, dressed: made.dressed}
				if _, partErr := isolated.Things(maths.Local()); partErr != nil {
					t.Errorf("part %d %s %T at %v: %v", i, made.dressed[p.of].Name, p.shape, p.space.Origin, partErr)
				}
			}
			t.Fatalf("%s could not stage: %v", detail, err)
		}
	}
}

// anti-test of TestWideV12BuildsIndependentBanksAndAccessories
func TestVEngineRejectsAsymmetricCylinderCountAndMissingTurbos(t *testing.T) {
	spec, err := ReadVEngineDisplay("wide-v12.yaml", wideV12Raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, alter := range []func(*VEngineDisplaySpec){
		func(s *VEngineDisplaySpec) { s.Cylinders = 11 },
		func(s *VEngineDisplaySpec) { s.HotVTwinTurbos = false },
		func(s *VEngineDisplaySpec) { s.BoreMM = math.NaN() },
	} {
		changed := spec
		alter(&changed)
		if _, err := VEngineDisplay(changed); err == nil {
			t.Fatalf("invalid display accepted: %+v", changed)
		}
	}
}

func TestExplodedVEngineShowsTheBoreAndFullStroke(t *testing.T) {
	spec := wideV12Spec
	spec.ExplodedCylinderBank = true
	row, err := VEngineDisplay(spec)
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(row, Sow(5), "quick")
	if err != nil {
		t.Fatal(err)
	}
	var liners int
	var crowns []float64
	for _, part := range made.parts {
		switch part.of {
		case engineBore:
			profile := part.shape.(roundProfile).points
			diameter := 2 * profile[0][0]
			if math.Abs(diameter-.125) > 1e-12 || profile[3][0] != profile[0][0] {
				t.Fatalf("open bore = %v m", diameter)
			}
			liners++
		case enginePiston:
			layout := engineLayout(spec)
			crowns = append(crowns, layout.bank(1).In(part.space.Origin).Y)
		}
	}
	if liners != 6 || len(crowns) != 6 || math.Abs(crowns[1]-crowns[0]-.045) > 1e-12 {
		t.Fatalf("open bank has %d liners and piston heights %v", liners, crowns)
	}
	if _, err := made.Things(maths.Local()); err != nil {
		t.Fatal(err)
	}
}

func TestJ58DisplayBypassesCanGrowAndRejectOverlap(t *testing.T) {
	if j58Display.Tubes.Across <= j58Read.Tubes.Across {
		t.Fatal("the catalogue retained the original thin tubes")
	}
	row, err := J58Display("j58", J58BypassSpec{DiameterM: .13, EnvelopeM: 1.58})
	if err != nil {
		t.Fatal(err)
	}
	box, err := ExtentOf(row, Sow(5))
	if err != nil || math.Abs(box.Max.Y-box.Min.Y-1.58) > j58Near {
		t.Fatalf("bounds = %v, %v", box, err)
	}
	if _, err := J58Display("j58", J58BypassSpec{DiameterM: .13, EnvelopeM: 1.448}); err == nil {
		t.Fatal("a larger tube in the old envelope was accepted")
	}
}
