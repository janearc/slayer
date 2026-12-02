package manufacture

import (
	"os"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture/geometry"
)

func TestSanOnofreReactorInventory(t *testing.T) {
	raw, err := os.ReadFile(movedSet(t, "san-onofre/reactor.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := readMechanism(raw)
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, "assembled")
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	paths := map[string]bool{}
	assemblies := 0
	for _, part := range view.parts {
		if paths[part.path] {
			t.Fatalf("duplicate part identity %q", part.path)
		}
		paths[part.path] = true
		if strings.HasSuffix(part.path, "/bottom-nozzle") {
			assemblies++
		}
		for _, group := range []string{"core/", "vessel/", "steam-generator-", "coolant-pump-"} {
			if strings.HasPrefix(part.path, group) {
				counts[group]++
			}
		}
	}
	if assemblies != 217 {
		t.Fatalf("reactor has %d fuel assemblies, want 217", assemblies)
	}
	for _, pump := range []string{"left", "left-rear", "right", "right-rear"} {
		if !paths["coolant-pump-"+pump+"/casing"] {
			t.Errorf("missing coolant pump %s", pump)
		}
	}
	if len(view.parts) < 2000 || counts["core/"] < 2000 {
		t.Fatalf("reactor has %d parts, core has %d", len(view.parts), counts["core/"])
	}
	for _, group := range []string{"vessel/", "steam-generator-", "coolant-pump-"} {
		if counts[group] == 0 {
			t.Errorf("missing component %s", group)
		}
	}
	t.Logf("reactor has %d distinct solid instances; groups: %v", len(view.parts), counts)
}

func TestDomeSolidIsClosedAndRejectsInvalidThickness(t *testing.T) {
	dome := mechanismSolid{Kind: "dome", Finish: "casting", Radius: 20, Bore: 18.8, Length: 20}
	if err := dome.validate(); err != nil {
		t.Fatal(err)
	}
	skin := dome.skin(cut{around: 32})
	if len(skin) == 0 || geometry.Volume(skin) <= 0 {
		t.Fatal("dome has no outward enclosed volume")
	}
	bound := (mechanismPart{solid: dome}).swept()
	for _, triangle := range skin {
		for _, point := range triangle {
			if !insideMechanismBound(bound, point) {
				t.Fatalf("dome point %v outside %v", point, bound)
			}
		}
	}
	dome.Bore = dome.Radius
	if err := dome.validate(); err == nil {
		t.Fatal("accepted a zero thickness dome")
	}
	dome.Bore = 18.8
	dome.SweepDeg = 180
	if err := dome.validate(); err == nil {
		t.Fatal("accepted an unsupported partial dome")
	}
}

func TestSanOnofreAssembliesProduceGeometry(t *testing.T) {
	for _, name := range []string{"site", "reactor", "turbine-generator"} {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(movedSet(t, "san-onofre/"+name+".yaml"))
			if err != nil {
				t.Fatal(err)
			}
			spec, err := readMechanism(raw)
			if err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"assembled", "cutaway"} {
				view, err := mechanismSelection(spec, mode)
				if err != nil {
					t.Fatal(err)
				}
				made, err := view.madeAt(sow(1), "quick")
				if err != nil {
					t.Fatalf("%s: %v", mode, err)
				}
				if len(made.native) != len(view.parts) || len(made.native) == 0 {
					t.Fatalf("%s: %d shapes for %d parts", mode, len(made.native), len(view.parts))
				}
			}
		})
	}
}

func TestSanOnofreReactorRejectsMissingSource(t *testing.T) {
	raw, err := os.ReadFile(movedSet(t, "san-onofre/reactor.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := readMechanism([]byte(strings.Replace(string(raw), "https://", "http://", 1))); err == nil {
		t.Fatal("accepted a non-HTTPS source")
	}
}

func TestSanOnofreTurbineTrain(t *testing.T) {
	raw, err := os.ReadFile(movedSet(t, "san-onofre/turbine-generator.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := readMechanism(raw)
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, "assembled")
	if err != nil {
		t.Fatal(err)
	}
	groups := map[string]bool{}
	var driven int
	for _, part := range view.parts {
		groups[strings.Split(part.path, "/")[0]] = true
		if part.animated {
			driven++
		}
	}
	for _, group := range []string{"high-pressure", "low-pressure-1", "low-pressure-2", "low-pressure-3", "generator"} {
		if !groups[group] {
			t.Errorf("missing %s", group)
		}
	}
	if driven == 0 || driven == len(view.parts) {
		t.Fatalf("expected moving and stationary parts; %d of %d move", driven, len(view.parts))
	}
	if _, err := mechanismSelection(spec, "missing-stage"); err == nil {
		t.Fatal("accepted an unknown component")
	}
	t.Logf("turbine generator has %d parts, %d driven", len(view.parts), driven)
}
