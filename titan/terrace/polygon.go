package terrace

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// A polygon here is convex and lies in plan: cut from a face of a surface
// by straight lines, or by contours of a height that is straight across the
// face. Each side says what it lies along, so the risers and the margin's
// edge can be found among the sides of what is cut.

// what a polygon's side lies along, where it is not a contour: a contour's
// side says the contour's index, nought and on
const (
	edge  = -3 // defined: the margin's inner edge
	inner = -2 // defined: a side of the face it was cut from
	rim   = -1 // defined: the flight's outline
)

// the numbers of an outline's turns
const (
	// fullTurn is a whole turn, radians: what a convex outline's corners
	// turn through together. Defined.
	fullTurn = 2 * math.Pi
	// turnTolerance is how far from a whole turn, radians, the outline's
	// turns may add to. Picked: the rounding of a few dozen turns.
	turnTolerance = 1e-9
)

// corner is a corner of a polygon cut from a surface: its place, x east and
// z south, the surface's height there, the survey's height there, and the
// surface's normal there.
type corner struct {
	x, z, y, h float64
	normal     maths.Vec
}

// polygon is a convex polygon in plan: its corners in order round it, and
// what each side, from a corner to the next, lies along.
type polygon struct {
	corners []corner
	sides   []int
}

// side is a side of an outline as a half plane: a place on it, and the
// unit way square to it into the outline.
type side struct {
	from, inward [2]float64
}

// Convex is whether an outline is convex: three corners or more, each
// turning the same way or not at all, and a whole turn round it once.
func Convex(outline [][2]float64) bool {
	if len(outline) < triangleCorners {
		return false
	}
	least, most, total := math.Inf(1), math.Inf(-1), 0.0
	for at := range outline {
		turn := turnAt(outline, at)
		least, most, total = min(least, turn), max(most, turn), total+turn
	}
	return (least >= 0 || most <= 0) &&
		math.Abs(math.Abs(total)-fullTurn) < turnTolerance
}

// turnAt is how far an outline turns, radians, at the corner after a
// corner: from the side into it to the side out of it.
func turnAt(outline [][2]float64, at int) float64 {
	count := len(outline)
	one, two := outline[at], outline[(at+1)%count]
	three := outline[(at+2)%count]
	into := [2]float64{two[0] - one[0], two[1] - one[1]}
	out := [2]float64{three[0] - two[0], three[1] - two[1]}
	return math.Atan2(into[0]*out[1]-into[1]*out[0],
		into[0]*out[0]+into[1]*out[1])
}

// sidesOf is a convex outline's sides as half planes.
func sidesOf(outline [][2]float64) []side {
	turning := math.Copysign(1, twiceArea(outline))
	sides := make([]side, len(outline))
	for at, from := range outline {
		to := outline[(at+1)%len(outline)]
		length := math.Hypot(to[0]-from[0], to[1]-from[1])
		way := [2]float64{(to[0] - from[0]) / length,
			(to[1] - from[1]) / length}
		sides[at] = side{from: from,
			inward: [2]float64{-way[1] * turning, way[0] * turning}}
	}
	return sides
}

// twiceArea is twice an outline's area, signed by the way it turns.
func twiceArea(outline [][2]float64) float64 {
	twice := 0.0
	for at, one := range outline {
		other := outline[(at+1)%len(outline)]
		twice += one[0]*other[1] - other[0]*one[1]
	}
	return twice
}

// into is how far a place is into the outline past a side, metres: below
// nought, it is outside.
func (each side) into(x, z float64) float64 {
	return (x-each.from[0])*each.inward[0] + (z-each.from[1])*each.inward[1]
}

// holds is whether a place is inside the flight's outline or on it.
func (laid Laid) holds(x, z float64) bool {
	for _, each := range laid.sides {
		if each.into(x, z) < 0 {
			return false
		}
	}
	return true
}

// inward is how far each corner of a polygon is into the outline past a
// side.
func (shape polygon) inward(each side) []float64 {
	values := make([]float64, len(shape.corners))
	for at, point := range shape.corners {
		values[at] = each.into(point.x, point.z)
	}
	return values
}

// above is how far the survey stands over a height at each corner.
func (shape polygon) above(height float64) []float64 {
	values := make([]float64, len(shape.corners))
	for at, point := range shape.corners {
		values[at] = point.h - height
	}
	return values
}

// below is how far the survey stands under a height at each corner.
func (shape polygon) below(height float64) []float64 {
	return negated(shape.above(height))
}

// negated is each value with its sign turned.
func negated(values []float64) []float64 {
	turned := make([]float64, len(values))
	for at, value := range values {
		turned[at] = -value
	}
	return turned
}

// keep is the part of a polygon where a value straight across it is
// nought or more, the value given at each corner: its new side along the
// cut says what the cut lies along, and every other side what it did.
func (shape polygon) keep(values []float64, cut int) polygon {
	var kept polygon
	count := len(shape.corners)
	for at := range count {
		next := (at + 1) % count
		one, other := values[at], values[next]
		point, along := shape.corners[at], shape.sides[at]
		switch {
		case one >= 0 && other < 0:
			kept.add(point, along)
			kept.add(point.toward(shape.corners[next], one/(one-other)), cut)
		case one >= 0:
			kept.add(point, along)
		case other >= 0:
			kept.add(point.toward(shape.corners[next], one/(one-other)), along)
		}
	}
	return kept
}

// add puts a corner on a polygon, and what the side from it lies along.
func (shape *polygon) add(point corner, along int) {
	shape.corners = append(shape.corners, point)
	shape.sides = append(shape.sides, along)
}

// toward is the corner a share of the way from one corner to another.
func (point corner) toward(other corner, share float64) corner {
	along := func(one, two float64) float64 { return one + share*(two-one) }
	return corner{x: along(point.x, other.x), z: along(point.z, other.z),
		y: along(point.y, other.y), h: along(point.h, other.h),
		normal: point.normal.Add(other.normal.Sub(point.normal).Scale(share))}
}

// fan is a polygon's triangles, from its first corner.
func (shape polygon) fan() [][triangleCorners]corner {
	var triangles [][triangleCorners]corner
	for at := 2; at < len(shape.corners); at++ {
		triangles = append(triangles, [triangleCorners]corner{
			shape.corners[0], shape.corners[at-1], shape.corners[at]})
	}
	return triangles
}

// planArea is a triangle's area in plan, square metres.
func planArea(triangle [triangleCorners]corner) float64 {
	one, two, three := triangle[0], triangle[1], triangle[2]
	return half * math.Abs((two.x-one.x)*(three.z-one.z)-
		(two.z-one.z)*(three.x-one.x))
}

// area is the polygon's area in plan, square metres.
func (shape polygon) area() float64 {
	total := 0.0
	for _, triangle := range shape.fan() {
		total += planArea(triangle)
	}
	return total
}

// volume is the survey's height summed over the polygon: its area times
// the mean height over it, cubic metres. The height is straight across
// each triangle, so each is its area times its corners' mean.
func (shape polygon) volume() float64 {
	total := 0.0
	for _, triangle := range shape.fan() {
		total += planArea(triangle) * third *
			(triangle[0].h + triangle[1].h + triangle[2].h)
	}
	return total
}

// heights is the lowest and highest the survey stands at the corners.
func (shape polygon) heights() (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for _, point := range shape.corners {
		low, high = min(low, point.h), max(high, point.h)
	}
	return low, high
}

// solid is whether the polygon holds any ground.
func (shape polygon) solid() bool {
	return len(shape.corners) >= triangleCorners && shape.area() > leastArea
}

// middle is the mean of the polygon's corners, which a convex polygon
// holds.
func (shape polygon) middle() (x, z float64) {
	for _, point := range shape.corners {
		x += point.x
		z += point.z
	}
	count := float64(len(shape.corners))
	return x / count, z / count
}
