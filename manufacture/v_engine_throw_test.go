package manufacture

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestRotatingThrowKinematicClosureAndBounds(t *testing.T) {
	one, err := NewVEngineThrow(wideV12Spec)
	if err != nil {
		t.Fatal(err)
	}
	made, err := one.madeAt(Sow(5), "demo")
	if err != nil {
		t.Fatal(err)
	}
	parts, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	book, err := one.MountsAndBounds(0, time.Second)
	if err != nil || !book.BoundKnown {
		t.Fatalf("missing sweep bound: %+v, %v", book, err)
	}
	for i := range 33 {
		at := time.Duration(i) * time.Second / 32
		entry, err := one.PoseAt(at)
		if err != nil {
			t.Fatal(err)
		}
		crank := entry.Parts[throwCrank].Pose
		for bank, side := range []float64{-1, 1} {
			rod := entry.Parts[throwLeftRod+bank].Pose
			wrist := entry.Parts[throwLeftPiston+bank].Pose.Origin
			seat := crank.Out(maths.V(0, one.radius, side*one.pitchHalf))
			if rod.Origin.Sub(seat).Len() > 1e-10 ||
				rod.Out(maths.V(0, one.length, 0)).Sub(wrist).Len() > 1e-10 ||
				math.Abs(wrist.Z-side*one.pitchHalf) > 1e-10 {
				t.Fatalf("crank-slider closure failed at %v on bank %d", at, bank)
			}
		}
		for _, p := range parts {
			b := p.Shape.Bounds()
			pose := p.At(at)
			for _, x := range []float64{b.Min.X, b.Max.X} {
				for _, y := range []float64{b.Min.Y, b.Max.Y} {
					for _, z := range []float64{b.Min.Z, b.Max.Z} {
						v := pose.Out(maths.V(x, y, z))
						lo, hi := book.Bounds.Min, book.Bounds.Max
						if v.X < lo.X || v.Y < lo.Y || v.Z < lo.Z || v.X > hi.X || v.Y > hi.Y || v.Z > hi.Z {
							t.Fatalf("part escaped swept bound at %v: %v", at, v)
						}
					}
				}
			}
		}
	}
	a, err := one.PoseAt(time.Second / 4)
	if err != nil {
		t.Fatal(err)
	}
	b, err := one.PoseAt(-3 * time.Second / 4)
	if err != nil || !reflect.DeepEqual(a.Parts, b.Parts) {
		t.Fatalf("backwards phase differs: %v", err)
	}
}
