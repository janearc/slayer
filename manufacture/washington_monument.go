package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

type washingtonMonument struct{ lit bool }

const (
	washingtonShoulder = 152.4
	washingtonHalf     = 10.5029 / 2
	washingtonTip      = 169.294675
	washingtonBeaconY  = 516 * .3048
	// washingtonBaseWidth is the shaft's width at its base, in metres.
	washingtonBaseWidth = 16.8021
)

const (
	washingtonCrown slot = iota + 2
	washingtonReveal
	washingtonGlass
	washingtonLens
)

// The National Register nomination gives a 500 ft shaft, 55 ft 1½ in
// wide at the base and 34 ft 5½ in at the shoulders. The top stands
// 555 ft 5⅛ in above the entrance floor.
func (monument washingtonMonument) made(seed) (good, error) {
	const (
		baseWidth  = washingtonBaseWidth
		marbleLine = 45.72
	)
	object := good{dressed: looks{
		0:                plain("early warm marble", .708, .674, .617),
		1:                plain("upper pale marble", .793, .780, .744),
		washingtonCrown:  plain("weathered pyramidion marble", .727, .725, .697),
		washingtonReveal: plain("pyramidion cut marble", .61, .59, .55),
		washingtonGlass:  plain("recessed observation glazing", .017, .026, .033),
		washingtonLens:   plain("interior obstruction lens", .10, .018, .02),
	}}
	if monument.lit {
		object.dressed[washingtonLens].Glow = maths.RGB(.98, .0012, .0008)
	}
	ring := func(y, width float64) []maths.Vec {
		half := width / 2
		return []maths.Vec{
			maths.V(-half, y, -half), maths.V(half, y, -half),
			maths.V(half, y, half), maths.V(-half, y, half),
		}
	}
	band := baseWidth + (2*washingtonHalf-baseWidth)*marbleLine/washingtonShoulder
	base, seam, top := ring(0, baseWidth), ring(marbleLine, band), ring(washingtonShoulder, 2*washingtonHalf)
	object.parts = append(object.parts,
		part{shape: alfaLoft{[][]maths.Vec{base, seam}}, space: maths.Local(), of: 0},
		part{shape: alfaLoft{[][]maths.Vec{seam, top}}, space: maths.Local(), of: 1},
	)
	var skins [4]surface
	for _, outward := range []maths.Vec{maths.XAxis, maths.ZAxis, maths.XAxis.Neg(), maths.ZAxis.Neg()} {
		washingtonFace(&skins, outward)
	}
	for i, skin := range skins {
		object.parts = append(object.parts, part{shape: gardenSkin(skin), space: maths.Local(), of: washingtonCrown + slot(i)})
	}
	return object, nil
}

// washingtonFace adds one face of the pyramidion to the four skins, facing
// outward: its marble, its reveals, its glazing and its obstruction lens.
func washingtonFace(skins *[4]surface, outward maths.Vec) {
	stone, reveal, glass, lens := &skins[0], &skins[1], &skins[2], &skins[3]
	along := maths.YAxis.Cross(outward)
	half := func(y float64) float64 {
		return washingtonHalf * (washingtonTip - y) / (washingtonTip - washingtonShoulder)
	}
	at := func(x, y, inset float64) maths.Vec {
		return along.Scale(x).Add(maths.YAxis.Scale(y)).Add(outward.Scale(half(y) - inset))
	}
	strip := func(low, high, lowerLeft, lowerRight, upperLeft, upperRight float64) {
		*stone = quad(*stone, at(lowerLeft, low, 0), at(lowerRight, low, 0),
			at(upperRight, high, 0), at(upperLeft, high, 0))
	}
	full := func(low, high float64) {
		strip(low, high, -half(low), half(low), -half(high), half(high))
	}
	// The two openings in a row share a height and are centered at ±1.8 m.
	const center = 1.8
	around := func(low, high, halfWidth float64) {
		strip(low, high, -half(low), -center-halfWidth, -half(high), -center-halfWidth)
		strip(low, high, -center+halfWidth, center-halfWidth, -center+halfWidth, center-halfWidth)
		strip(low, high, center+halfWidth, half(low), center+halfWidth, half(high))
	}

	// The east observation windows are taller than the other six.
	const sill = 153.44
	head := sill + 18*.0254
	if outward == maths.XAxis {
		head = sill + 24.5*.0254
	}
	const windowHalf = .9144 / 2
	full(washingtonShoulder, sill)
	around(sill, head, windowHalf)
	for _, x := range []float64{-center, center} {
		window := func(inset float64) [4]maths.Vec {
			return [4]maths.Vec{at(x-windowHalf, sill, inset), at(x+windowHalf, sill, inset),
				at(x+windowHalf, head, inset), at(x-windowHalf, head, inset)}
		}
		outer, inner := window(0), window(.32)
		washingtonJamb(reveal, outer[:], inner[:])
		*glass = quad(*glass, inner[0], inner[1], inner[2], inner[3])
	}

	// Each 14-inch opening is drilled through the stone above its window.
	// The lamp sits behind the marble face, at the back of the opening.
	const radius = 7 * .0254
	lower, upper := washingtonBeaconY-radius, washingtonBeaconY+radius
	full(head, lower)
	around(lower, upper, radius)
	for _, x := range []float64{-center, center} {
		var square, mouth, lamp [16]maths.Vec
		for i := range square {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(len(square)))
			edge := radius / math.Max(math.Abs(sin), math.Abs(cos))
			square[i] = at(x+edge*cos, washingtonBeaconY+edge*sin, 0)
			mouth[i] = at(x+radius*cos, washingtonBeaconY+radius*sin, 0)
			lamp[i] = at(x+radius*cos, washingtonBeaconY+radius*sin, .12)
		}
		for i := range square {
			j := (i + 1) % len(square)
			*stone = quad(*stone, square[i], square[j], mouth[j], mouth[i])
			*lens = append(*lens, face{at(x, washingtonBeaconY, .12), lamp[i], lamp[j]})
		}
		washingtonJamb(reveal, mouth[:], lamp[:])
	}
	*stone = append(*stone, face{at(-half(upper), upper, 0), at(half(upper), upper, 0), at(0, washingtonTip, 0)})
}

// The outer and inner rings both run counterclockwise from the outside.
func washingtonJamb(skin *surface, outer, inner []maths.Vec) {
	for i := range outer {
		j := (i + 1) % len(outer)
		*skin = quad(*skin, outer[i], outer[j], inner[j], inner[i])
	}
}
