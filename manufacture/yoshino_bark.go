package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/texture"
)

// Yoshino bark has reddish and silver-grey patches, with small, mostly
// horizontal lenticels. Noise is sampled in tree-local metres.
type yoshinoBark struct{ seed uint64 }

// At samples the bark colour at a point without filtering.
func (b yoshinoBark) At(point maths.Vec) maths.Light { return b.Within(point, 0) }

// Within filters the Yoshino’s grain and bark marks by the sample footprint.
func (b yoshinoBark) Within(p maths.Vec, footprint float64) maths.Light {
	grey := .5 + .8*noise.Gradient(b.seed, p.X*5, p.Y*2.8, p.Z*5)*texture.Detail(footprint, .19)
	warm := maths.RGB(.185, .101, .075)
	silver := maths.RGB(.33, .285, .251)
	colour := warm.Scale(1 - grey).Add(silver.Scale(grey))
	lenticel := b.lenticel(p, footprint)
	grain := noise.Gradient(b.seed+7, p.X*53, p.Y*89, p.Z*53) * texture.Detail(footprint, .011)
	skin := noise.Gradient(b.seed+11, p.X*30, p.Y*49, p.Z*30) * texture.Detail(footprint, .023)
	return colour.Scale(.85 * (1 + .28*skin + .35*grain - .62*lenticel))
}

// lenticel combines the bark’s large and fine lenticel textures.
func (b yoshinoBark) lenticel(p maths.Vec, footprint float64) float64 {
	coarse := barkLenticels(b.seed+4, p, footprint, .012)
	fine := barkLenticels(b.seed+19, p.Scale(1.9), footprint, .0065)
	return coarse + .72*fine
}

// barkLenticels evaluates the scale and visibility of one lenticel pattern.
func barkLenticels(seed uint64, p maths.Vec, footprint, feature float64) float64 {
	visible := texture.Detail(footprint, feature)
	if visible == 0 {
		return 0
	}
	// Stagger the short marks rather than wrapping them around the trunk.
	shift := noise.Gradient(seed-1, p.X*15, p.Y*7, p.Z*15)
	field := noise.Gradient(seed, p.X*22, p.Y*105+shift*.45, p.Z*22)
	return visible * maths.Smooth(.14, .44, field)
}

// FinishAt returns the bark’s local shading normal and satin finish.
func (b yoshinoBark) FinishAt(p maths.Vec, footprint float64) (maths.Vec, float64) {
	const satin = .085
	if footprint >= .012 {
		return maths.Vec{}, satin
	}
	const step = .0009
	delta := func(x, y, z float64) float64 {
		w := maths.V(x, y, z)
		return -.0016 * (b.lenticel(p.Add(w), footprint) - b.lenticel(p.Sub(w), footprint)) / (2 * step)
	}
	return maths.V(delta(step, 0, 0), delta(0, step, 0), delta(0, 0, step)), satin
}
