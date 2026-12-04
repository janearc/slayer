package terrace

import "math"

// The margin is the band inside the outline, Margin metres wide, across
// which the made ground is graded back into the natural. At a depth into
// it the made ground departs from the natural ground toward the tread's
// level by at most the grade times the depth, so at the outline it is the
// natural ground and nothing steps there.
//
// Each piece of the margin is graded by the side of the outline it is
// nearest, so its depth is straight across it, and is parted where the
// made ground is raised by the most the grade allows, lies on the level,
// or is lowered by the most; across each part the made ground is straight.

// inland is the side a piece is nearest past the margin: none, for the
// tread proper is level. Defined.
const inland = -1

// depth is how far a place is inside the outline, metres: how far past the
// side nearest it; below nought outside.
func (laid Laid) depth(x, z float64) float64 {
	nearest := math.Inf(1)
	for _, each := range laid.sides {
		nearest = min(nearest, each.into(x, z))
	}
	return nearest
}

// eased is the made ground over natural ground at a height, a depth into
// the margin, toward a level: the natural moved toward the level by at most
// the grade times the depth.
func (laid Laid) eased(natural, level, depth float64) float64 {
	reach := laid.flight.Grade * depth
	return natural + min(max(level-natural, -reach), reach)
}

// Made is the made ground's height over the floor at a place, and whether
// the outline holds it: the tread's level past the margin, and in the
// margin the survey eased toward the level.
func (laid Laid) Made(x, z float64) (float64, bool) {
	tread, inside := laid.TreadUnder(x, z)
	if !inside {
		return 0, false
	}
	return laid.madeOn(x, z, tread), true
}

// madeOn is the made ground's height at a place inside the outline as a
// tread lays it.
func (laid Laid) madeOn(x, z float64, tread int) float64 {
	level := laid.Treads[tread].Level
	depth := laid.depth(x, z)
	if depth >= laid.flight.Margin {
		return level
	}
	return laid.eased(laid.surveyed(x, z), level, depth)
}

// Margin is how wide the flight's margin is, metres.
func (laid Laid) Margin() float64 { return laid.flight.Margin }

// parted is a tread's polygon parted by the margin: the part past it, and
// the part of the margin nearest each side, those that hold ground.
func (laid Laid) parted(shape polygon, tread int) []piece {
	past := shape
	for _, each := range laid.sides {
		past = past.keep(shifted(past.inward(each), -laid.flight.Margin), edge)
	}
	var pieces []piece
	if past.solid() {
		pieces = append(pieces, piece{shape: past, tread: tread,
			nearest: inland})
	}
	for index := range laid.sides {
		if part := laid.nearSide(shape, index); part.solid() {
			pieces = append(pieces, piece{shape: part, tread: tread,
				nearest: index})
		}
	}
	return pieces
}

// nearSide is the part of a polygon in the margin that is nearer one side
// of the outline than any other.
func (laid Laid) nearSide(shape polygon, index int) polygon {
	near := laid.sides[index]
	part := shape.keep(shifted(negated(shape.inward(near)),
		laid.flight.Margin), edge)
	for other, each := range laid.sides {
		if other != index {
			part = part.keep(apart(part.inward(each), part.inward(near)),
				inner)
		}
	}
	return part
}

// graded is a margin piece's parts toward a level: where the made ground
// is raised by the most the grade allows, where it lies on the level, and
// where it is lowered by the most. A piece past the margin is one part.
func (laid Laid) graded(each piece, level float64) []polygon {
	if each.nearest == inland {
		return []polygon{each.shape}
	}
	reach := laid.reachOf(each)
	beyond := func(shape polygon, sign float64) []float64 {
		values := make([]float64, len(shape.corners))
		for at, point := range shape.corners {
			values[at] = level - point.y + sign*reach(point)
		}
		return values
	}
	over := beyond(each.shape, -1)
	rest := each.shape.keep(negated(over), inner)
	under := beyond(rest, 1)
	return []polygon{each.shape.keep(over, inner),
		rest.keep(under, inner), rest.keep(negated(under), inner)}
}

// reachOf is how far a margin piece's made ground may depart from the
// natural at a corner: the grade times its depth past its nearest side.
func (laid Laid) reachOf(each piece) func(corner) float64 {
	near := laid.sides[each.nearest]
	return func(point corner) float64 {
		return laid.flight.Grade * near.into(point.x, point.z)
	}
}

// madeAt is the made ground at a corner of a piece toward a level, over
// the natural ground at the corner's height.
func (laid Laid) madeAt(each piece, point corner, level float64) float64 {
	if each.nearest == inland {
		return level
	}
	near := laid.sides[each.nearest]
	return laid.eased(point.y, level, near.into(point.x, point.z))
}

// moved is the earth cut from a piece of the survey and filled on it to lay
// it toward a level, cubic metres.
func (laid Laid) moved(each piece, level float64) (cut, fill float64) {
	for _, part := range laid.graded(each, level) {
		raised := part.lifted(func(point corner) float64 {
			return laid.madeAt(each, point, level) - point.y
		})
		fill += raised.keep(raised.above(0), inner).volume()
		cut -= raised.keep(raised.below(0), inner).volume()
	}
	return cut, fill
}

// balanced is the level a tread's cut and fill balance at, its margin's
// with them: sought by halving between the lowest and highest of its
// ground, as what it fills less what it cuts grows with the level.
func (laid Laid) balanced(pieces []piece) float64 {
	low, high := math.Inf(1), math.Inf(-1)
	for _, each := range pieces {
		least, most := each.shape.heights()
		low, high = min(low, least), max(high, most)
	}
	for range sought {
		middle, net := half*(low+high), 0.0
		for _, each := range pieces {
			cut, fill := laid.moved(each, middle)
			net += fill - cut
		}
		if net < 0 {
			low = middle
		} else {
			high = middle
		}
	}
	return half * (low + high)
}

// lifted is a polygon whose survey height at each corner is a value of the
// corner: straight across it where the value is straight across the
// polygon, so its volume is the value's sum over it.
func (shape polygon) lifted(value func(corner) float64) polygon {
	moved := polygon{corners: make([]corner, len(shape.corners)),
		sides: shape.sides}
	for at, point := range shape.corners {
		point.h = value(point)
		moved.corners[at] = point
	}
	return moved
}

// shifted is each value with an amount added.
func shifted(values []float64, amount float64) []float64 {
	moved := make([]float64, len(values))
	for at, value := range values {
		moved[at] = value + amount
	}
	return moved
}

// apart is each of some values less the matching one of others.
func apart(values, others []float64) []float64 {
	less := make([]float64, len(values))
	for at, value := range values {
		less[at] = value - others[at]
	}
	return less
}
