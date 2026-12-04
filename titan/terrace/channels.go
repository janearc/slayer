package terrace

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// A run's channel is a trough cut into its tread: the tread is cut away
// between the channel's sides, and the trough lined in stone, its bed
// falling along the run and its sides standing up to the tread's level.
// The water lies in it a flow deep, and falls from each spout's lip as
// water poured level off a lip falls, dropping as the square of the way.
//
// The falling water is a sheet, as wide as the channel and as thick as
// its flow, thinning as it speeds by its flow's continuity. Water leaves
// the lip slowly and turns hard, so the sheet is no thicker than its
// tightest curve, or its underside would fold back through itself.

// the numbers the water is drawn by
const (
	// quadCorners is the corners of a face of four. Defined.
	quadCorners = 4
	// jetRings is how many places along its fall a falling sheet is drawn
	// at. Picked: a dozen keeps the curve smooth over a few metres' fall.
	jetRings = 12
	// jetSides is how many sides a falling sheet's section has: its top,
	// its two edges and its underside. Defined.
	jetSides = 4
)

// Watered is the flight's water as surfaces in the map's metres: the
// linings of its channels and spouts, and the water running in them and
// falling from each spout into the next. Each is nil where the flight
// carries no water.
func (laid Laid) Watered() (lining, water *mesh.Mesh, err error) {
	var stone, wet builder
	for at, run := range laid.Runs {
		laid.lined(&stone, run)
		laid.flowed(&wet, run)
		if run.Spouted {
			laid.jet(&wet, run, laid.Runs[at+1])
		}
	}
	if lining, err = stone.mesh(false); err != nil {
		return nil, nil, err
	}
	water, err = wet.mesh(true)
	return lining, water, err
}

// dug is the parts of polygons on a tread outside the channels cut in it.
func (laid Laid) dug(shapes []polygon, tread int) []polygon {
	for _, run := range laid.Runs {
		if run.Tread != tread {
			continue
		}
		for _, strip := range laid.strips(run) {
			shapes = outsideOf(shapes, sidesOf(strip))
		}
	}
	return shapes
}

// outsideOf is the parts of polygons outside a convex outline, those that
// hold ground.
func outsideOf(shapes []polygon, sides []side) []polygon {
	var rest []polygon
	for _, shape := range shapes {
		for _, each := range sides {
			values := shape.inward(each)
			if outside := shape.keep(negated(values), inner); outside.solid() {
				rest = append(rest, outside)
			}
			shape = shape.keep(values, inner)
		}
	}
	return rest
}

// strips are a run's channel in plan as convex outlines, one between its
// sides along each part of its line, or two halves of one where it is not
// convex; none that hold no ground.
func (laid Laid) strips(run Run) [][][2]float64 {
	left, right := laid.sidesOfRun(run)
	var strips [][][2]float64
	for at := 1; at < len(run.Line); at++ {
		quad := [][2]float64{left[at-1], left[at], right[at], right[at-1]}
		parts := [][][2]float64{quad}
		if !Convex(quad) {
			parts = [][][2]float64{quad[:triangleCorners],
				{quad[0], quad[2], quad[3]}}
		}
		for _, part := range parts {
			if math.Abs(twiceArea(part)) > 2*leastArea {
				strips = append(strips, part)
			}
		}
	}
	return strips
}

// sidesOfRun is a run's two sides, each a line beside its own, half the
// channel's width to its left and to its right.
func (laid Laid) sidesOfRun(run Run) (left, right [][2]float64) {
	reach := half * laid.flight.Water.Width
	return offset(run.Line, -reach), offset(run.Line, reach)
}

// lined lays a run's lining: its bed falling along it and its sides up to
// the tread's level, each facing the water, and the end it begins at.
func (laid Laid) lined(made *builder, run Run) {
	top := laid.Treads[run.Tread].Level
	left, right := laid.sidesOfRun(run)
	beds := run.Beds
	for now := 1; now < len(run.Line); now++ {
		was := now - 1
		inward := planWay(rightOf(run.Line[was], run.Line[now]))
		made.flat([quadCorners]maths.Vec{placed(left[was], beds[was]),
			placed(left[now], beds[now]), placed(right[now], beds[now]),
			placed(right[was], beds[was])}, maths.YAxis)
		made.flat(standing(left[was], left[now], top, beds[was],
			beds[now]), inward)
		made.flat(standing(right[was], right[now], top, beds[was],
			beds[now]), inward.Scale(-1))
	}
	along := planWay(unitToward(run.Line[0], run.Line[1]))
	made.flat(standing(left[0], right[0], top, beds[0], beds[0]), along)
}

// flowed lays the water in a run: level across the channel, its flow deep
// over the bed, falling with it.
func (laid Laid) flowed(made *builder, run Run) {
	flow := laid.flight.Water.Flow
	left, right := laid.sidesOfRun(run)
	for now := 1; now < len(run.Line); now++ {
		was := now - 1
		made.flat([quadCorners]maths.Vec{
			placed(left[was], run.Beds[was]+flow),
			placed(left[now], run.Beds[now]+flow),
			placed(right[now], run.Beds[now]+flow),
			placed(right[was], run.Beds[was]+flow)}, maths.YAxis)
	}
}

// jet lays the water falling from a run's spout into the next run: a
// sheet the channel's width across along the way water poured level off
// the lip falls, dropping as the square of the way out, to the water a
// width along the next channel; as thick as it runs, thinning as it
// speeds, and never thicker than the tightest of its curve.
func (laid Laid) jet(made *builder, from, into Run) {
	water := laid.flight.Water
	lip := from.Line[len(from.Line)-1]
	top := from.Beds[len(from.Beds)-1] + water.Flow
	land := landing(into, water.Width)
	drop := top - (into.Beds[0] + water.Flow -
		water.Fall*between(into.Line[0], land))
	out := between(lip, land)
	thick := min(water.Flow, out*out/(2*drop))
	east, south := land[0]-lip[0], land[1]-lip[1]
	centres := make([]maths.Vec, jetRings+1)
	sections := make([][jetSides]maths.Vec, jetRings+1)
	for ring := range centres {
		share := float64(ring) / jetRings
		centres[ring] = maths.V(lip[0]+share*east, top-drop*share*share,
			lip[1]+share*south)
		speed := out / math.Hypot(out, 2*drop*share)
		sections[ring] = sectionAbout(centres[ring],
			maths.V(east, -2*drop*share, south), water.Width,
			thick*speed)
	}
	for ring := 1; ring < len(sections); ring++ {
		made.sheet(sections[ring-1], sections[ring], centres[ring-1],
			centres[ring])
	}
}

// sheet lays the faces between two sections of a falling sheet, each
// facing out from the middle of the centres it is drawn about.
func (made *builder) sheet(one, other [jetSides]maths.Vec, from,
	to maths.Vec) {
	middle := from.Add(to).Scale(half)
	for side := range jetSides {
		next := (side + 1) % jetSides
		corners := [quadCorners]maths.Vec{one[side], one[next], other[next],
			other[side]}
		out := corners[0].Add(corners[1]).Add(corners[2]).Add(
			corners[3]).Scale(1.0 / quadCorners).Sub(middle).Unit()
		made.flat(corners, out)
	}
}

// landing is where a jet falls into a run: a width along its line from
// its first corner, or half its first part where that is shorter.
func landing(into Run, width float64) [2]float64 {
	first, next := into.Line[0], into.Line[1]
	reach := min(width, half*between(first, next))
	way := unitToward(first, next)
	return [2]float64{first[0] + way[0]*reach, first[1] + way[1]*reach}
}

// sectionAbout is the corners of a sheet's section about a centre,
// square to a way: as wide as a width level across the way, and as thick
// as a thickness square to the way and across, in order round it.
func sectionAbout(centre, way maths.Vec, width,
	thickness float64) [jetSides]maths.Vec {
	across := maths.V(-way.Z, 0, way.X).Unit().Scale(half * width)
	over := across.Cross(way).Unit().Scale(half * thickness)
	return [jetSides]maths.Vec{centre.Add(across).Add(over),
		centre.Sub(across).Add(over), centre.Sub(across).Sub(over),
		centre.Add(across).Sub(over)}
}

// standing is the four corners of an upright face between two places,
// from a top down to a height under each.
func standing(one, other [2]float64, top, under, otherUnder float64,
) [quadCorners]maths.Vec {
	return [quadCorners]maths.Vec{placed(one, top), placed(other, top),
		placed(other, otherUnder), placed(one, under)}
}

// flat lays a face of four corners in order round it facing a way, its
// normal that way at each corner.
func (made *builder) flat(corners [quadCorners]maths.Vec, way maths.Vec) {
	made.facing(corners, [quadCorners]maths.Vec{way, way, way, way}, way)
}

// facing lays a face of four corners in order round it as two triangles,
// both wound the way the whole face turns nearer a way, with a normal at
// each corner: so a pinched or twisted face is wound one way through.
func (made *builder) facing(corners, normals [quadCorners]maths.Vec,
	way maths.Vec) {
	across := corners[2].Sub(corners[0]).Cross(corners[3].Sub(corners[1]))
	if across.Dot(way) < 0 {
		corners[1], corners[3] = corners[3], corners[1]
		normals[1], normals[3] = normals[3], normals[1]
	}
	for _, three := range [2][triangleCorners]int{{0, 1, 2}, {0, 2, 3}} {
		var points, turned [triangleCorners]maths.Vec
		for at, index := range three {
			points[at], turned[at] = corners[index], normals[index]
		}
		made.triangle(points, turned)
	}
}

// placed is a place in plan at a height.
func placed(point [2]float64, height float64) maths.Vec {
	return maths.V(point[0], height, point[1])
}

// planWay is a way in plan as a level way.
func planWay(way [2]float64) maths.Vec { return maths.V(way[0], 0, way[1]) }
