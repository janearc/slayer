package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestWideV12StandaloneKitAndExactWheelDiameters(t *testing.T) {
	e := engineLayout(wideV12Spec)
	for _, name := range engineComponentNames {
		t.Run(name, func(t *testing.T) {
			row, err := KindNamed("wide-v12-" + name)
			if err != nil {
				t.Fatal(err)
			}
			made, err := MakeWithComplexity(row, Sow(5), "quick")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := made.Things(maths.Local()); err != nil {
				t.Fatal(err)
			}
			if len(EngineComponentReferences(row)) == 0 {
				t.Fatal("component has no reference frames")
			}
			for _, part := range made.parts {
				for _, f := range part.skin() {
					for _, point := range f {
						if !gadgetPointIn(point, made.Bounds()) {
							t.Fatalf("component point %v overran %v", point, made.Bounds())
						}
					}
				}
			}
		})
	}
	turbo := e.component("turbocharger", 1, 0)
	var a gadgetAssembly
	turbo.draw(&a)
	var diameters []float64
	for _, part := range a.object.parts {
		if part.of == engineWheel {
			diameters = append(diameters, part.shape.(roundProfile).points[1][0]*2)
		}
	}
	if len(diameters) != 2 || math.Abs(diameters[0]-.128) > 1e-12 || math.Abs(diameters[1]-.078) > 1e-12 {
		t.Fatalf("wheel diameters = %v", diameters)
	}
	charger := e.component("supercharger", 0, 0)
	a = gadgetAssembly{}
	charger.draw(&a)
	var diameter, throat float64
	for _, part := range a.object.parts {
		if part.of == engineSupercharger {
			for _, point := range part.shape.(roundProfile).points {
				diameter = max(diameter, 2*point[0])
			}
		}
		if part.of == gadgetCasting {
			throat = 2 * part.shape.(roundProfile).points[0][0]
		}
	}
	if math.Abs(diameter-.3048) > 1e-12 || math.Abs(throat-.1524) > 1e-12 || e.spec.SuperchargerFlowCFM != 4400 {
		t.Fatalf("volute %v, outlet %v, reference flow %v", diameter, throat, e.spec.SuperchargerFlowCFM)
	}
}

func TestWideV12ComponentsSnapToOtherComponentFrames(t *testing.T) {
	e := engineLayout(wideV12Spec)
	for _, side := range []float64{-1, 1} {
		head := e.component("cylinder-head", side, 0).ref
		intake := e.component("intake-manifold", side, 0).ref
		fuel := e.component("fuel-manifold", side, 0).ref
		hydraulic := e.component("hydraulic-manifold", side, 0).ref
		rod := e.component("connecting-rod", side, 3).ref
		piston := e.component("piston", side, 3).ref
		crank := e.component("crankshaft", 0, 0).ref
		for _, pair := range []struct {
			part   EngineComponentReference
			port   string
			mate   EngineComponentReference
			target string
		}{
			{intake, "runner-3", head, "intake-3"},
			{fuel, "branch-3", head, "injector-3"},
			{hydraulic, "branch-3", head, "hydraulic-3"},
			{rod, "big-end", crank, "crankpin-4"},
			{rod, "small-end", piston, "wrist-pin"},
		} {
			target := pair.mate.Anchors[pair.target].Within(pair.mate.Installed)
			placed, err := SnapEngineAnchor(pair.part.Anchors[pair.port], target)
			if err != nil {
				t.Fatal(err)
			}
			for _, sample := range []maths.Vec{{}, maths.XAxis, maths.YAxis, maths.ZAxis} {
				if placed.Out(sample).Sub(pair.part.Installed.Out(sample)).Len() > 1e-10 {
					t.Fatalf("%s %s did not snap to %s %s", pair.part.Component, pair.port, pair.mate.Component, pair.target)
				}
			}
		}
	}
}

// anti-test of TestWideV12ComponentsSnapToOtherComponentFrames
func TestEngineSnapRefusesScaledAndLeftHandedFrames(t *testing.T) {
	for _, frame := range []maths.Subspace{
		{Scale: 2},
		{Orientation: maths.Orientation{X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis.Neg()}},
	} {
		if _, err := SnapEngineAnchor(frame, maths.Local()); err == nil {
			t.Fatalf("invalid frame accepted: %v", frame)
		}
	}
}
