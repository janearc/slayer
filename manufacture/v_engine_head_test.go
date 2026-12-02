package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

func TestWideV12HeadShowsFiveChamberFacesAndOutboardIntake(t *testing.T) {
	e := engineLayout(wideV12Spec)
	shape := headBay{bore: e.bore}
	if got := geometry.Volume(shape.skin(cut{around: 32})); !(got > 0) {
		t.Fatalf("head chamber casting has an inward skin: %g", got)
	}
	for _, side := range []float64{-1, 1} {
		kind, err := KindNamed("wide-v12-cylinder-head")
		if err != nil {
			t.Fatal(err)
		}
		head, err := MakeWithComplexity(kind, Sow(5), "demo")
		if err != nil {
			t.Fatal(err)
		}
		counts := head.partCounts()
		for slot, expected := range map[slot]int{
			engineIntakeFace: 18, engineExhaustFace: 12,
			engineValve: 30, enginePlugNose: 18, engineInjectorNose: 6,
		} {
			if got := counts[slot]; got != expected {
				t.Errorf("%s: %d parts, want %d", head.dressed[slot].Name, got, expected)
			}
		}
		f := e.headFrame(side)
		cold := e.headPortFrame(side, e.station(2), true)
		hot := e.headPortFrame(side, e.station(2), false)
		coldLocal, hotLocal := f.In(cold.Origin), f.In(hot.Origin)
		if side*coldLocal.X <= 0 || side*hotLocal.X >= 0 {
			t.Fatalf("bank %g intake and exhaust on wrong sides: %v and %v", side, coldLocal, hotLocal)
		}
		if math.Abs(cold.Orientation.Z.Dot(hot.Orientation.Z)+1) > 1e-10 {
			t.Fatalf("bank %g has nonopposed port normals: %v and %v", side, cold.Orientation.Z, hot.Orientation.Z)
		}
		if _, err := head.Things(maths.Local()); err != nil {
			t.Fatal(err)
		}
	}
}
