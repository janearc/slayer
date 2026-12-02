package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

func TestWashingtonMonumentRaysSeeRecessedWindowsAndLamps(t *testing.T) {
	for _, lit := range []bool{false, true} {
		monument, err := (washingtonMonument{lit: lit}).made(sow(1))
		if err != nil {
			t.Fatal(err)
		}
		parts, err := monument.Things(maths.Local())
		if err != nil {
			t.Fatal(err)
		}
		for _, outward := range []maths.Vec{maths.XAxis, maths.XAxis.Neg(), maths.ZAxis, maths.ZAxis.Neg()} {
			tangent := maths.YAxis.Cross(outward)
			for _, x := range []float64{-1.8, 1.8} {
				for _, aim := range []struct {
					y, inset float64
					role     slot
				}{
					{153.62, .32, washingtonGlass},
					{washingtonBeaconY, .12, washingtonLens},
					{155, 0, washingtonCrown},
				} {
					mouth := washingtonHalf * (washingtonTip - aim.y) / (washingtonTip - washingtonShoulder)
					ray := maths.NewRay(maths.YAxis.Scale(aim.y).Add(tangent.Scale(x)).Add(outward.Scale(mouth+1)), outward.Neg())
					first := 2.0
					material := ""
					red := 0.0
					for _, part := range parts {
						hitter, ok := part.Shape.(shape.Hitter)
						if !ok {
							t.Fatalf("monument part %q has no ray test", part.Material.Name)
						}
						if depth, hit := hitter.Hit(part.At(0).RayIn(ray), 0, first); hit {
							first, material, red = depth, part.Material.Name, part.Material.Glow.R
						}
					}
					if material != monument.dressed[aim.role].Name || math.Abs(first-1-aim.inset) > 1e-5 {
						t.Fatalf("face %v, x=%g, y=%g: hit %q with inset %g", outward, x, aim.y, material, first-1)
					}
					if (red > 0) != (lit && aim.role == washingtonLens) {
						t.Fatalf("face %v, x=%g, y=%g: unexpected glow %g", outward, x, aim.y, red)
					}
				}
			}
		}
	}
}
