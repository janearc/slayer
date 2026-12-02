package texture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

// the numbers a cover is read with
const (
	// coverMiddle is where in a blend, as a share of it, a range's edge
	// stands: a blend is centred on the edge it softens.
	coverMiddle = 0.5 // defined: half
	// coverLevel is the slope of ground that lies flat: rise over run.
	coverLevel = 0 // defined: no rise
)

// Range is a stretch of one number, a height or a slope, with soft ends:
// its weight is one inside it, nought well outside it, and eased across a
// blend centred on each end it has. A range has either end, or both.
type Range struct {
	from, until, blend float64
}

// NewRange is the range from one number to another, each end softened over
// a blend, in the number's own units. An end at minus or plus infinity is
// not there: a range with neither end holds every number with weight one.
func NewRange(from, until, blend float64) Range {
	return Range{from: from, until: until, blend: blend}
}

// Weight is how much of the range a number holds, nought to one.
func (stretch Range) Weight(value float64) float64 {
	weight := 1.0
	if !math.IsInf(stretch.from, -1) {
		weight *= maths.Smooth(stretch.from-stretch.blend*coverMiddle,
			stretch.from+stretch.blend*coverMiddle, value)
	}
	if !math.IsInf(stretch.until, 1) {
		weight *= 1 - maths.Smooth(stretch.until-stretch.blend*coverMiddle,
			stretch.until+stretch.blend*coverMiddle, value)
	}
	return weight
}

// coverLayer is one colour laid over the layers before it, where its two
// ranges hold.
type coverLayer struct {
	colour        maths.Light
	height, slope Range
	mottle        Mottle
	strips        coverStrips
}

// Mottle describes an optional alternative colour at several spatial scales.
// ReliefM specifies visible relief at the finest scale in metres.
type Mottle struct {
	Span, ReliefM float64
	Alternate     maths.Light
}

// Cover is ground coloured by rule from where a point stands and which way
// the ground leans there: a base colour everywhere, and over it each layer
// in turn, laid as far as its height and its slope hold. Height is metres
// above the sea, slope is rise over run, so level ground has none and a
// wall a great deal.
//
// It is read by the CPU tracer through Facing, which hands it the way the
// surface faces. Asked by At alone, with no way, it takes the ground to be
// level.
type Cover struct {
	sea        float64
	base       maths.Light
	layers     []coverLayer
	baseMottle Mottle
	datum      maths.Vec
}

// compile-time check that a Cover is read by its way.
var _ Oriented = Cover{}

// NewCover is a cover of one colour, over ground whose sea stands at the
// height in the thing's own space that sea says.
func NewCover(base maths.Light, sea float64) Cover {
	return Cover{sea: sea, base: base}
}

// Over is the cover with one more layer laid over those it has: a colour,
// where the height holds and where the slope holds. It leaves the cover it
// is called on as it was.
func (cover Cover) Over(colour maths.Light, height, slope Range) Cover {
	return cover.OverMottle(colour, height, slope, Mottle{})
}

// WithMottle textures the base colour in stable datum coordinates.
func (cover Cover) WithMottle(mottle Mottle, datum maths.Vec) Cover {
	cover.baseMottle = mottle
	cover.datum = datum
	return cover
}

// OverMottle layers a surface which may also carry mottling.
func (cover Cover) OverMottle(colour maths.Light, height, slope Range, mottle Mottle) Cover {
	return cover.OverStrips(colour, height, slope, mottle, nil)
}

// OverStrips layers a mottled surface within a union of ground ribbons.
func (cover Cover) OverStrips(colour maths.Light, height, slope Range, mottle Mottle, strips []GroundStrip) Cover {
	layers := append(append([]coverLayer(nil), cover.layers...),
		coverLayer{colour: colour, height: height, slope: slope, mottle: mottle, strips: indexCoverStrips(strips)})
	cover.layers = layers
	return cover
}

// At is the cover at a point in the thing's own space, taking the ground
// there to lie level.
func (cover Cover) At(point maths.Vec) maths.Light {
	return cover.paint(point, coverLevel, 0)
}

// Facing is the cover at a point: its place in its own space, in the
// world, and the unit normal of the ground there. The way is the
// normal's lean from up, so a normal that turns toward the eye from
// under a ledge reads as the ground does.
func (cover Cover) Facing(local, _, normal maths.Vec) maths.Light {
	return cover.FacingWithin(local, maths.Vec{}, normal, 0)
}

// FacingWithin filters colour variation at the size of the ray footprint.
func (cover Cover) FacingWithin(local, _, normal maths.Vec, footprint float64) maths.Light {
	return cover.paint(local, leanOf(normal), footprint)
}

// leanOf is a normal's slope, rise over run: how far the ground it stands
// on rises for each metre it runs. A normal with no up is a wall.
func leanOf(normal maths.Vec) float64 {
	return math.Hypot(normal.X, normal.Z) / math.Abs(normal.Y)
}

// paint is the cover at a height above the sea and a slope.
func (cover Cover) paint(point maths.Vec, slope, footprint float64) maths.Light {
	height := point.Y - cover.sea
	place := point.Add(cover.datum)
	colour := cover.baseMottle.colour(cover.base, place, footprint)
	for _, layer := range cover.layers {
		weight := layer.height.Weight(height) * layer.slope.Weight(slope) * layer.strips.weight(place)
		if weight > 0 {
			paint := layer.mottle.colour(layer.colour, place, footprint)
			colour = colour.Scale(1 - weight).Add(paint.Scale(weight))
		}
	}
	return colour
}

func (mottle Mottle) colour(base maths.Light, point maths.Vec, footprint float64) maths.Light {
	if mottle.Span <= 0 {
		return base
	}
	share := .5 + .6*mottle.grain(point, footprint, 28*mottle.Span, 42) +
		.46*mottle.grain(point, footprint, 4.4*mottle.Span, 49) +
		.32*mottle.grain(point, footprint, mottle.Span, 51)
	share = min(1, max(0, share))
	return base.Scale(1 - share).Add(mottle.Alternate.Scale(share))
}

func (Mottle) grain(point maths.Vec, footprint, metres float64, seed uint64) float64 {
	visible := Detail(footprint, metres)
	if visible == 0 {
		return 0
	}
	return visible * noise.Gradient(seed, point.X/metres, 0.72, point.Z/metres)
}

// HasRelief reports whether the cover requests visible surface relief.
func (cover Cover) HasRelief() bool {
	if cover.baseMottle.ReliefM > 0 {
		return true
	}
	for _, layer := range cover.layers {
		if layer.mottle.ReliefM > 0 {
			return true
		}
	}
	return false
}

// FinishAt perturbs the shading normal without adding triangles or raising
// the actual ground. Nearby blade meshes supply depth and silhouette.
func (cover Cover) FinishAt(point maths.Vec, footprint float64) (maths.Vec, float64) {
	height := point.Y - cover.sea
	place := point.Add(cover.datum)
	slope := cover.baseMottle.slope(place, footprint)
	for _, layer := range cover.layers {
		weight := layer.height.Weight(height) * layer.strips.weight(place)
		if weight > 0 {
			slope = slope.Scale(1 - weight).Add(layer.mottle.slope(place, footprint).Scale(weight))
		}
	}
	return slope, 0
}

func (mottle Mottle) slope(point maths.Vec, footprint float64) maths.Vec {
	if mottle.ReliefM <= 0 || mottle.Span <= 0 {
		return maths.Vec{}
	}
	const seed = 55
	step := .13 * mottle.Span
	lift := mottle.ReliefM / (2 * step)
	x, z := maths.V(step, 0, 0), maths.V(0, 0, step)
	grain := func(at maths.Vec) float64 { return mottle.grain(at, footprint, mottle.Span, seed) }
	return maths.V(lift*(grain(point.Add(x))-grain(point.Sub(x))), 0,
		lift*(grain(point.Add(z))-grain(point.Sub(z))))
}
