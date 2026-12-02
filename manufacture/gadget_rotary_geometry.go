package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

func rotaryRadial(angle float64) maths.Vec {
	sin, cos := math.Sincos(angle)
	return maths.V(cos, sin, 0)
}

// rotaryRotor has three registered apexes and convex display flanks.
func (solid mechanismSolid) rotaryRotor(fine cut) surface {
	steps := max(8, fine.around/3)
	var perimeter []maths.Vec
	for edge := range 3 {
		angle := fullTurn * float64(edge) / 3
		a := rotaryRadial(angle)
		b := rotaryRadial(angle + fullTurn/3)
		n := rotaryRadial(angle + fullTurn/6)
		for corner := range steps {
			t := float64(corner) / float64(steps)
			perimeter = append(perimeter, a.Scale(1-t).Add(b.Scale(t)).Add(n.Scale(.56*t*(1-t))).Scale(solid.Radius))
		}
	}
	return rotaryRing(len(perimeter), solid.Length, func(i int) (outside, inside maths.Vec) {
		point := perimeter[i]
		return point, point.Unit().Scale(solid.Bore)
	})
}

// rotaryHousing follows the apex trace of a rotor that orbits at three
// times its own rate. Wall thickness is specified radially in this study.
func (solid mechanismSolid) rotaryHousing(fine cut) surface {
	steps := max(96, 3*fine.around)
	return rotaryRing(steps, solid.Length, func(i int) (outside, inside maths.Vec) {
		angle := fullTurn * float64(i) / float64(steps)
		axis := rotaryRadial(angle)
		inside = axis.Scale(solid.Radius).Add(rotaryRadial(3 * angle).Scale(solid.Eccentric))
		return inside.Add(axis.Scale(solid.Wall)), inside
	})
}

func rotaryRing(steps int, length float64, edges func(int) (outside, inside maths.Vec)) surface {
	front, back := maths.V(0, 0, -length/2), maths.V(0, 0, length/2)
	corners := func(i int) [4]maths.Vec {
		outside, inside := edges(i % steps)
		return [4]maths.Vec{outside.Add(front), inside.Add(front), inside.Add(back), outside.Add(back)}
	}
	var skin surface
	for i := range steps {
		a, b := corners(i), corners(i+1)
		for j := range a {
			next := (j + 1) % len(a)
			skin = geometry.Quad(skin, a[j], a[next], b[next], b[j])
		}
	}
	return outwardMechanismSkin(skin)
}
