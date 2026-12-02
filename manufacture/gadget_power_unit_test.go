package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func TestGadgetMechanismPowerUnitSelectsAndPhasesSixInjectors(t *testing.T) {
	const source = "propulsion/nissan-vr38dett-nismo.yaml"
	spec, err := readEmbeddedMechanism(source)
	if err != nil {
		t.Fatal(err)
	}
	whole, err := mechanismSelection(spec, "assembled")
	if err != nil {
		t.Fatal(err)
	}
	for _, port := range []string{"fuel-feed", "charge-air-left", "charge-air-right", "engine-harness-bulkhead", "coolant-return", "oil-cooler-feed"} {
		if _, ok := whole.mounts[port]; !ok {
			t.Fatalf("missing vehicle connection %s", port)
		}
	}
	partByName := map[string]mechanismPart{}
	for _, part := range whole.parts {
		partByName[part.path] = part
	}
	for cylinder := 1; cylinder <= 6; cylinder++ {
		bank := "left"
		if cylinder%2 == 0 {
			bank = "right"
		}
		needle := partByName[fmt.Sprintf("fuel-system/%s-rail/injector-%d/needle-and-armature/needle", bank, cylinder)]
		at := time.Second * time.Duration(cylinder-1) / 3
		if needle.motion == nil {
			t.Fatalf("no needle for cylinder %d", cylinder)
		}
		peak := needle.motion.At(at)
		closed := needle.motion.At(at + time.Second/6)
		replay := needle.motion.At(at - 2*time.Second)
		if math.Abs(peak.Origin.Sub(closed.Origin).Len()-.0011) > 1e-9 || replay.Origin.Sub(peak.Origin).Len() > 1e-9 {
			t.Fatalf("bad opening or repeat at cylinder %d", cylinder)
		}
		coil := partByName[fmt.Sprintf("ignition-system/%s-ignition/coil-%d/primary-winding", bank, cylinder)]
		if coil.motion == nil || coil.motion.At(0) != coil.motion.At(at+time.Second/6) || coil.solid.Kind != "helix" {
			t.Fatalf("expected fixed continuous winding at cylinder %d", cylinder)
		}
	}
	for _, caseOf := range []struct {
		their, hidden string
		min           int
	}{
		{"cutaway/fuel-system/right-rail/injector-2", "outer-shell", 12},
		{"cutaway/ignition-system/right-ignition/coil-2", "shell", 10},
		{"cutaway/engine-management/ecu", "shield-lid", 50},
	} {
		part, err := mechanismSelection(spec, caseOf.their)
		if err != nil {
			t.Fatal(err)
		}
		if len(part.parts) < caseOf.min {
			t.Fatal("incomplete filtered mechanism", caseOf.their)
		}
		for _, leaf := range part.parts {
			if strings.HasSuffix(leaf.path, "/"+caseOf.hidden) {
				t.Fatal("retained cover in", caseOf.their)
			}
		}
		if _, err := part.made(sow(1)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGadgetMechanismFixedRingPlanetary(t *testing.T) {
	spec, err := readEmbeddedMechanism("propulsion/libraries/planetary-stage-study.yaml")
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, "cutaway/reduction")
	if err != nil {
		t.Fatal(err)
	}
	made, err := view.made(sow(1))
	if err != nil {
		t.Fatal(err)
	}
	if len(made.native) < 16 {
		t.Fatal("incomplete planetary assembly")
	}
	nodes := map[string]mechanismPart{}
	for _, part := range view.parts {
		nodes[part.path] = part
	}
	part := func(name string) mechanismPart {
		t.Helper()
		leaf, ok := nodes["reduction/"+name]
		if !ok {
			t.Fatal("no part", name)
		}
		return leaf
	}
	ring := part("ring-gear")
	sun := part("sun-input/sun")
	carrier := part("output-carrier/output-shaft")
	const tol = 1e-8
	at := 250 * time.Millisecond
	carrierPose := carrier.motion.At(at)
	angle := math.Atan2(carrierPose.Orientation.X.Y, carrierPose.Orientation.X.X)
	if math.Abs(angle-math.Pi/7) > tol || ring.motion.At(0) != ring.motion.At(at) {
		t.Fatal("stationary ring or carrier ratio")
	}
	for i := 1; i <= 3; i++ {
		planet := part(fmt.Sprintf("output-carrier/planet-%d/gear", i))
		pin := part(fmt.Sprintf("output-carrier/planet-pin-%d", i))
		a, b := planet.motion.At(0), planet.motion.At(at)
		dot := a.Orientation.X.Dot(b.Orientation.X)
		cross := a.Orientation.X.Cross(b.Orientation.X).Z
		if math.Abs(math.Atan2(cross, dot)+math.Pi/3) > tol {
			t.Fatalf("incorrect planet spin %d", i)
		}
		bore := pin.motion.At(at).Origin
		crank := sun.motion.At(at).Origin
		r := math.Hypot(b.Origin.X-crank.X, b.Origin.Y-crank.Y)
		if math.Abs(r-(sun.solid.Radius+planet.solid.Radius)) > tol ||
			math.Abs(r-(ring.solid.Radius-planet.solid.Radius)) > tol ||
			math.Hypot(b.Origin.X-bore.X, b.Origin.Y-bore.Y) > tol {
			t.Fatalf("incorrect moving planet seat %d", i)
		}
	}
}

func TestGadgetMechanismRejectsRecursiveTemplate(t *testing.T) {
	profile := []byte(`version: gadget-assembly/v1
name: recursive
title: cycle fixture
sources: [https://example.com]
geometry-notes: synthetic
libraries: [library.yaml]
drives: {crank: {hz: 1}}
parts: [{id: root, use: a}]
`)
	_, err := ReadGadgetAssemblyWithLibraries("test.yaml", profile, "", func(string) ([]byte, error) {
		return []byte(`version: gadget-library/v1
templates:
  a: [{id: child, use: b}]
  b: [{id: grandchild, use: a}]
`), nil
	})
	if err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("accepted template cycle: %v", err)
	}
}

func TestGadgetMechanismWideV12ExportsItsMovingCrankOutput(t *testing.T) {
	wide, err := NewVEngineAssembly(wideV12Spec, assembledEngine)
	if err != nil {
		t.Fatal(err)
	}
	from, err := wide.MountsAndBounds(125*time.Millisecond, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	next, err := wide.MountsAndBounds(375*time.Millisecond, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	a, b := from.Mounts["crank-output"], next.Mounts["crank-output"]
	if a.Origin != b.Origin || a.Origin.Z != wide.crankOutputZ() ||
		math.Abs(a.Orientation.X.Dot(b.Orientation.X)) > 1e-12 ||
		a.Orientation.Z != b.Orientation.Z {
		t.Fatal("crank mounting axis or angular indexing escaped the output")
	}
}
