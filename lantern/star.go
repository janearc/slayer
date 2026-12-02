package lantern

import (
	"github.com/janearc/celestial/bands"
	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/janearc/slayer/emit"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

// Star is one star by itself, at a place and a size: a glowing ball and
// the light it gives. A lantern is a star with a swarm round it, and a
// set can ask for the star alone.
//
// Kelvin is the star's surface, its light a black body there; Green is how
// bright that light is at the star's own radius, in the green, so a star a
// thousand times larger lights what is round it as the small one did.
type Star struct {
	At            maths.Vec
	Radius        float64
	Kelvin, Green float64
}

// glow is the glow of a star's ball, in the light it gives off itself, as
// the colour of a hot surface: a warm white, a little brighter in red.
var glow = maths.RGB(3.2, 2.9, 2.4)

// Place puts the star's ball and its light into a world, the ball first.
func (star Star) Place(world *thing.World) {
	here := thing.Still(maths.Subspace{Origin: star.At})
	glowing := &thing.Material{Name: "the star", Glow: glow}
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: star.Radius},
		Material: glowing, Motion: here})
	world.Lamp(star.light().When(0))
}

// light is the star's light: a black body at Kelvin, scaled so its green
// at the star's radius is Green.
func (star Star) light() emit.Point {
	spectrum := bands.Split(swatch.Blackbody(star.Kelvin))
	unit := emit.Point{Light: spectrum}.When(0).Strength.G
	radius := star.Radius
	scale := star.Green * radius * radius / unit
	return emit.Point{At: star.At, Light: spectrum.Scale(scale),
		Beyond: radius * 1.02}
}
