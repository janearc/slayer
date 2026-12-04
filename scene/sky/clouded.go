package sky

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

// Puff is a soft cloud lobe, centred on a direction in the backdrop.
type Puff struct {
	centre, right, up maths.Vec
	gate, span        float64
	seed              uint64
}

// NewPuff makes a lobe with an azimuth clockwise from north and an
// elevation above the horizon. Angles are radians.
func NewPuff(azimuth, elevation, radius float64, seed uint64) Puff {
	sinA, cosA := math.Sincos(azimuth)
	sinE, cosE := math.Sincos(elevation)
	return Puff{
		centre: maths.V(sinA*cosE, sinE, -cosA*cosE),
		right:  maths.V(cosA, 0, sinA),
		up:     maths.V(-sinA*sinE, cosE, cosA*sinE),
		gate:   math.Cos(1.55 * radius),
		span:   math.Sin(radius),
		seed:   seed,
	}
}

// Clouded layers painted cumulus forms over a gradient sky. The forms
// carry across sky rays and reflections as distant backdrop light.
type Clouded struct {
	Base  Gradient
	Puffs []Puff
}

// Light applies cloud cover to the base sky in the requested direction.
func (sky Clouded) Light(toward maths.Vec) maths.Light {
	light := sky.Base.Light(toward)
	way := direction(toward)
	if !(way.Y > 0) {
		return light
	}
	for _, puff := range sky.Puffs {
		if way.Dot(puff.centre) <= puff.gate {
			continue
		}
		x := way.Dot(puff.right) / puff.span
		y := way.Dot(puff.up) / puff.span
		broad := noise.Gradient(puff.seed, 2*x, 2*y, .43)
		grain := noise.Gradient(puff.seed+1, 5.3*x, 5.3*y, .81)
		edge := math.Hypot(x, 1.12*y) + .27*broad + .16*grain
		weight := 1 - maths.Smooth(.67, 1.13, edge)
		sunlit := maths.Smooth(-.70, .71, y+.27*x+.56*broad+.18*grain)
		shade := maths.RGB(.70, .75, .83)
		crest := maths.RGB(1.36, 1.37, 1.40)
		cloud := shade.Scale(1 - sunlit).Add(crest.Scale(sunlit))
		light = light.Scale(1 - weight).Add(cloud.Scale(weight))
	}
	return light
}
