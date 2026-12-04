package carve

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

// solid is a shape as carving asks it: how far a point is outside it,
// below nought inside, and the box it fills.
type solid interface {
	distance(p maths.Vec) float64
	bounds() (low, high maths.Vec)
}

// The arithmetic of a carve rounds every product on its own. Go may fuse a
// product and a sum into one multiply-add, rounded once, on a machine that
// has one and not on another; an explicit float64 conversion forbids it.
// So no product here is maths.Vec's, whose Dot, Len and Scale do not.

// product is a times b, rounded before anything is added to it.
func product(a, b float64) float64 { return float64(a * b) }

// dot is a and b multiplied part by part and summed, each product rounded.
func dot(a, b maths.Vec) float64 {
	return product(a.X, b.X) + product(a.Y, b.Y) + product(a.Z, b.Z)
}

// length is how long a is, by dot.
func length(a maths.Vec) float64 { return math.Sqrt(dot(a, a)) }

// scaled is a times s, each part rounded.
func scaled(a maths.Vec, s float64) maths.Vec {
	return maths.V(product(a.X, s), product(a.Y, s), product(a.Z, s))
}

// vec is a checked list of three numbers as a place.
func vec(list []float64) maths.Vec { return maths.V(list[0], list[1], list[2]) }

// shape is the one shape a checked shaping holds; a capsule is a tube of
// two points.
func (shaped Shaped) shape() solid {
	switch {
	case shaped.Box != nil:
		return *shaped.Box
	case shaped.Loft != nil:
		return shaped.Loft.solid()
	case shaped.Convex != nil:
		return shaped.Convex.solid()
	case shaped.Ellipsoid != nil:
		return *shaped.Ellipsoid
	case shaped.Capsule != nil:
		return Tube{Points: [][]float64{shaped.Capsule.From,
			shaped.Capsule.To}, Radius: shaped.Capsule.Radius}
	}
	return *shaped.Tube
}

// distance is how far p is from the box, below nought inside.
func (box Box) distance(p maths.Vec) float64 {
	low, high := box.bounds()
	middle, reach := scaled(low.Add(high), half), scaled(high.Sub(low), half)
	q := maths.V(math.Abs(p.X-middle.X)-reach.X,
		math.Abs(p.Y-middle.Y)-reach.Y, math.Abs(p.Z-middle.Z)-reach.Z)
	out := maths.V(math.Max(q.X, 0), math.Max(q.Y, 0), math.Max(q.Z, 0))
	return length(out) + math.Min(math.Max(q.X, math.Max(q.Y, q.Z)), 0)
}

// bounds is the box's corners.
func (box Box) bounds() (maths.Vec, maths.Vec) {
	return vec(box.Min), vec(box.Max)
}

// distance is about how far p is from the ellipsoid: how far out it is in
// lengths of the radii, times the shortest radius. It is the distance on a
// ball and near enough on any ellipsoid to set a surface by.
func (shape Ellipsoid) distance(p maths.Vec) float64 {
	centre, radii := vec(shape.Centre), vec(shape.Radii)
	q := p.Sub(centre)
	reach := length(maths.V(q.X/radii.X, q.Y/radii.Y, q.Z/radii.Z))
	return product(reach-1, math.Min(radii.X, math.Min(radii.Y, radii.Z)))
}

// bounds is the box about the ellipsoid.
func (shape Ellipsoid) bounds() (maths.Vec, maths.Vec) {
	centre, radii := vec(shape.Centre), vec(shape.Radii)
	return centre.Sub(radii), centre.Add(radii)
}

// distance is how far p is from the tube: from the nearest of its
// segments, less its radius.
func (shape Tube) distance(p maths.Vec) float64 {
	nearest := math.Inf(1)
	for index := 1; index < len(shape.Points); index++ {
		from, to := vec(shape.Points[index-1]), vec(shape.Points[index])
		nearest = math.Min(nearest, segment(p, from, to))
	}
	return nearest - shape.Radius
}

// bounds is the box about the tube's points, widened by its radius.
func (shape Tube) bounds() (maths.Vec, maths.Vec) {
	low, high := vec(shape.Points[0]), vec(shape.Points[0])
	for _, point := range shape.Points[1:] {
		each := vec(point)
		low = maths.V(math.Min(low.X, each.X), math.Min(low.Y, each.Y),
			math.Min(low.Z, each.Z))
		high = maths.V(math.Max(high.X, each.X), math.Max(high.Y, each.Y),
			math.Max(high.Z, each.Z))
	}
	pad := maths.V(shape.Radius, shape.Radius, shape.Radius)
	return low.Sub(pad), high.Add(pad)
}

// segment is how far p is from the line from from to to; a line of no
// length is its one point.
func segment(p, from, to maths.Vec) float64 {
	along, at := to.Sub(from), p.Sub(from)
	share := 0.0
	if long := dot(along, along); long > 0 {
		share = math.Min(math.Max(dot(at, along)/long, 0), 1)
	}
	return length(at.Sub(scaled(along, share)))
}

// at is the noise at p, held from minus one to one: octaves of gradient
// noise, each finer by finer and weaker by as much than the last, over the
// sum of their strengths. Each octave has its own seed, the next after the
// last's. Gradient's own last bit is its package's and the machine's.
func (rough Noise) at(p maths.Vec) float64 {
	sum, strength, total := 0.0, 1.0, 0.0
	fine := 1 / rough.Scale
	for octave := range rough.Octaves {
		q := scaled(p, fine)
		sum += product(strength, noise.Gradient(uint64(rough.Seed+octave),
			q.X, q.Y, q.Z))
		total += strength
		strength, fine = strength/finer, product(fine, finer)
	}
	return math.Min(math.Max(sum/total, -1), 1)
}

// finer is how much finer and weaker each octave of noise is than the one
// before it.
const finer = 2

// half is a half, of a box's span to its half-widths and of a cube to its
// middle.
const half = 0.5
