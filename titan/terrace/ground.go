package terrace

import (
	"errors"
	"slices"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// The flight's ground is two kinds of surface. The drawn ground is the
// map's, as a picture draws it, with the treads cut out of it: its faces
// outside as they were, the parts outside of those the outline crosses,
// the margin graded toward the treads, the uprights where the margin
// meets a tread or crosses a riser, and the risers, in the ground's cover.
//
// The treads are flat, cut from the survey's own triangles past the
// margin, each at its level, those under a tilled outline apart from the
// rest so each takes its cover.

// ErrTilled is the refusal of a tilled outline that is not convex.
var ErrTilled = errors.New("terrace: a tilled outline is convex, of " +
	"three corners or more")

// where a face of the drawn ground lies
const (
	beyond   = iota // wholly outside the outline
	enclosed        // wholly past its margin
	across          // across its edge or its margin's
)

// builder is a mesh being made: its corners, a normal at each, and its
// faces, each three of the corners.
type builder struct {
	points, normals []maths.Vec
	faces           [][triangleCorners]int
}

// Cut is a drawn surface of the map's ground, in the map's metres, with
// the flight laid in it: its faces outside the outline as they were, the
// parts outside of those that cross it, the margin graded from the ground
// at the outline toward the treads, and the uprights of the risers, wound
// as the drawn ground is. The treads are Topsoil's.
func (laid Laid) Cut(drawn *mesh.Mesh) (*mesh.Mesh, error) {
	made := builder{points: drawn.Points(), normals: normalsOf(drawn)}
	for _, face := range drawn.Faces() {
		corners := made.cornersOf(face)
		for at, point := range corners {
			corners[at].h = laid.surveyed(point.x, point.z)
		}
		switch laid.where(corners) {
		case beyond:
			made.faces = append(made.faces, face)
		case across:
			laid.carve(&made, corners)
		}
	}
	laid.raise(&made, woundDown(drawn))
	return made.mesh(drawn.Smooth())
}

// woundDown is whether a drawn ground's faces turn the other way from up,
// seen from over it: whether their plan areas, signed by the way each
// turns, sum below nought.
func woundDown(drawn *mesh.Mesh) bool {
	points, turned := drawn.Points(), 0.0
	for _, face := range drawn.Faces() {
		one, two, three := points[face[0]], points[face[1]], points[face[2]]
		turned += two.Sub(one).Cross(three.Sub(one)).Y
	}
	return turned < 0
}

// Topsoil is the flight's treads past the margin as surfaces, each flat at
// its level, with its water's channels cut out of them: the rest, and the
// ground under any of the tilled outlines. Either is nil where it holds
// none.
func (laid Laid) Topsoil(tilled [][][2]float64) (soil, worked *mesh.Mesh,
	err error) {
	if slices.ContainsFunc(tilled, func(outline [][2]float64) bool {
		return !Convex(outline)
	}) {
		return nil, nil, ErrTilled
	}
	var plain, tillage builder
	for _, each := range laid.pieces {
		if each.nearest != inland {
			continue
		}
		level := laid.Treads[each.tread].Level
		rest := laid.dug([]polygon{each.shape}, each.tread)
		for _, outline := range tilled {
			rest = tillage.till(rest, sidesOf(outline), level)
		}
		for _, shape := range rest {
			plain.floor(shape, level)
		}
	}
	if soil, err = plain.mesh(false); err != nil {
		return nil, nil, err
	}
	worked, err = tillage.mesh(false)
	return soil, worked, err
}

// normalsOf is a mesh's normal at each corner, or straight up at each
// where it has none.
func normalsOf(drawn *mesh.Mesh) []maths.Vec {
	if normals := drawn.VertexNormals(); normals != nil {
		return normals
	}
	normals := make([]maths.Vec, len(drawn.Points()))
	for at := range normals {
		normals[at] = maths.YAxis
	}
	return normals
}

// cornersOf is a face's corners as a polygon's.
func (made builder) cornersOf(face [triangleCorners]int) [triangleCorners]corner {
	var corners [triangleCorners]corner
	for at, index := range face {
		point := made.points[index]
		corners[at] = corner{x: point.X, z: point.Z, y: point.Y,
			normal: made.normals[index]}
	}
	return corners
}

// where is where a face lies: beyond the outline where all of it is past
// one side, enclosed where all of it is past the margin, and otherwise
// across the outline or the margin.
func (laid Laid) where(corners [triangleCorners]corner) int {
	enclosing := true
	for _, each := range laid.sides {
		past := 0
		for _, point := range corners {
			depth := each.into(point.x, point.z)
			if depth < 0 {
				past++
			}
			enclosing = enclosing && depth >= laid.flight.Margin
		}
		if past == triangleCorners {
			return beyond
		}
	}
	if enclosing {
		return enclosed
	}
	return across
}

// carve lays the parts of a face outside the outline as they lie, and the
// part in the margin graded toward the treads.
func (laid Laid) carve(made *builder, corners [triangleCorners]corner) {
	shape := polygon{corners: corners[:], sides: []int{inner, inner, inner}}
	for _, each := range laid.sides {
		values := shape.inward(each)
		made.fan(shape.keep(negated(values), inner))
		shape = shape.keep(values, rim)
	}
	if !shape.solid() {
		return
	}
	for _, each := range laid.banded([]patch{{shape: shape}}) {
		if each.nearest != inland {
			each.tread = min(each.tread, len(laid.Treads)-1)
			laid.grade(made, each)
		}
	}
}

// grade lays a piece of the margin graded toward its tread, and the
// uprights along its sides: to its tread at the margin's edge, and down to
// the tread below where a riser crosses it. Each upright runs its side the
// other way from the piece, as a face beside it does.
func (laid Laid) grade(made *builder, each piece) {
	level := laid.Treads[each.tread].Level
	for index, part := range laid.graded(each, level) {
		made.lay(laid.easedPart(each, part, leanings[index], level))
		for at, along := range part.sides {
			one := part.corners[at]
			other := part.corners[(at+1)%len(part.corners)]
			away := part.away(one, other)
			switch {
			case along == edge:
				one.y = laid.madeAt(each, one, level)
				other.y = laid.madeAt(each, other, level)
				made.faced(other, one, level, away)
			case along == each.tread && each.tread > 0:
				laid.stepped(made, each, other, one, away)
			}
		}
	}
}

// stepped lays the upright where a riser crosses the margin, along a run of
// a piece's side, from the piece's graded ground down to the tread
// below's: split where the lower tread's grading turns, so no part bends.
func (laid Laid) stepped(made *builder, each piece, one, other corner,
	away maths.Vec) {
	upper := laid.Treads[each.tread].Level
	lower := laid.Treads[each.tread-1].Level
	at := func(point corner, level float64) maths.Vec {
		return maths.V(point.x, laid.madeAt(each, point, level), point.z)
	}
	shares := laid.turns(each, one, other, lower)
	for index := 1; index < len(shares); index++ {
		from := one.toward(other, shares[index-1])
		to := one.toward(other, shares[index])
		made.quad(at(from, upper), at(to, upper), at(to, lower),
			at(from, lower), away)
	}
}

// turns is the shares of the way along a run of a margin piece where its
// grading toward a level turns, between the run's ends, in order: where
// the made ground leaves the most the grade allows for the level.
func (laid Laid) turns(each piece, one, other corner,
	level float64) []float64 {
	reach := laid.reachOf(each)
	shares := []float64{0, 1}
	for _, sign := range []float64{-1, 1} {
		first := level - one.y + sign*reach(one)
		second := level - other.y + sign*reach(other)
		if first*second < 0 {
			shares = append(shares, first/(first-second))
		}
	}
	slices.Sort(shares)
	return shares
}

// away is the level way square to a run of a polygon's side, out of the
// polygon.
func (shape polygon) away(one, other corner) maths.Vec {
	middleX, middleZ := shape.middle()
	way := maths.V(other.z-one.z, 0, one.x-other.x).Unit()
	if way.X*(middleX-one.x)+way.Z*(middleZ-one.z) > 0 {
		return way.Scale(-1)
	}
	return way
}

// raise lays the risers: an upright face along each run of each riser,
// from the tread below it to the tread above, facing down the hill, run
// the other way where the drawn ground is wound down, as the uprights the
// margin lays beside it are.
func (laid Laid) raise(made *builder, down bool) {
	for _, riser := range laid.Risers {
		for _, line := range riser.Lines {
			for at := 1; at < len(line); at++ {
				from, to := line[at-1], line[at]
				facing := maths.V(to[1]-from[1], 0, from[0]-to[0]).Unit()
				one := corner{x: from[0], z: from[1], y: riser.High}
				other := corner{x: to[0], z: to[1], y: riser.High}
				if down {
					one, other = other, one
				}
				made.upright(one, other, riser.Low, facing)
			}
		}
	}
}

// till lays the parts of polygons inside an outline as tilled ground at a
// level, and is the parts outside it.
func (made *builder) till(shapes []polygon, sides []side,
	level float64) []polygon {
	var rest []polygon
	for _, shape := range shapes {
		for _, each := range sides {
			values := shape.inward(each)
			if outside := shape.keep(negated(values), inner); outside.solid() {
				rest = append(rest, outside)
			}
			shape = shape.keep(values, inner)
		}
		made.floor(shape, level)
	}
	return rest
}

// leanings are how the margin's made ground leans off the natural ground
// in each of a piece's graded parts, in the order graded gives them:
// raised by the grade into the margin, level, lowered by it. Defined.
var leanings = [3]float64{1, 0, -1}

// easedPart is a graded part of a margin piece as its made ground stands:
// each corner at its made height, its normal the natural ground's turned
// by the grade the part leans by, or straight up where the part is level.
func (laid Laid) easedPart(each piece, part polygon, leaning,
	level float64) polygon {
	inward := laid.sides[each.nearest].inward
	lean := leaning * laid.flight.Grade
	moved := polygon{corners: make([]corner, len(part.corners)),
		sides: part.sides}
	for at, point := range part.corners {
		point.y = laid.madeAt(each, point, level)
		east, south := 0.0, 0.0
		if leaning != 0 {
			east = -point.normal.X/point.normal.Y + lean*inward[0]
			south = -point.normal.Z/point.normal.Y + lean*inward[1]
		}
		point.normal = maths.V(-east, 1, -south).Unit()
		moved.corners[at] = point
	}
	return moved
}

// lay lays a polygon as it stands, wound as the drawn face it was cut
// from, each corner with its own normal.
func (made *builder) lay(shape polygon) {
	for _, triangle := range shape.fan() {
		var points, normals [triangleCorners]maths.Vec
		for at, point := range triangle {
			points[at] = maths.V(point.x, point.y, point.z)
			normals[at] = point.normal
		}
		made.triangle(points, normals)
	}
}

// faced lays the upright between a run and a level, split where the run
// crosses the level, each part facing the lower ground: a way where the
// run stands over the level, and against it where under.
func (made *builder) faced(one, other corner, level float64, way maths.Vec) {
	rise, fall := one.y-level, other.y-level
	if rise*fall < 0 {
		middle := one.toward(other, rise/(rise-fall))
		middle.y = level
		made.faced(one, middle, level, way)
		made.faced(middle, other, level, way)
		return
	}
	if rise+fall < 0 {
		way = way.Scale(-1)
	}
	made.upright(one, other, level, way)
}

// quad lays a face of four corners in order round it, facing a way.
func (made *builder) quad(one, two, three, four, facing maths.Vec) {
	normals := [triangleCorners]maths.Vec{facing, facing, facing}
	made.triangle([triangleCorners]maths.Vec{one, two, three}, normals)
	made.triangle([triangleCorners]maths.Vec{one, three, four}, normals)
}

// floor lays a polygon flat at a level, facing up.
func (made *builder) floor(shape polygon, level float64) {
	up := [triangleCorners]maths.Vec{maths.YAxis, maths.YAxis, maths.YAxis}
	for _, triangle := range shape.fan() {
		points := [triangleCorners]maths.Vec{}
		for at, point := range triangle {
			points[at] = maths.V(point.x, level, point.z)
		}
		if points[1].Sub(points[0]).Cross(points[2].Sub(points[0])).Y < 0 {
			points[1], points[2] = points[2], points[1]
		}
		made.triangle(points, up)
	}
}

// fan lays a polygon cut from the drawn ground as it lies, its normals
// as the ground's.
func (made *builder) fan(shape polygon) {
	for _, triangle := range shape.fan() {
		var points, normals [triangleCorners]maths.Vec
		for at, point := range triangle {
			points[at] = maths.V(point.x, point.y, point.z)
			normals[at] = point.normal
		}
		made.triangle(points, normals)
	}
}

// upright lays the upright face between a run of a surface, from one
// corner to another, and a level under or over it, facing a way; split
// where the run crosses the level, so neither part twists.
func (made *builder) upright(one, other corner, level float64,
	facing maths.Vec) {
	rise, fall := one.y-level, other.y-level
	if rise*fall < 0 {
		middle := one.toward(other, rise/(rise-fall))
		middle.y = level
		made.upright(one, middle, level, facing)
		made.upright(middle, other, level, facing)
		return
	}
	normals := [triangleCorners]maths.Vec{facing, facing, facing}
	top := func(at corner) maths.Vec { return maths.V(at.x, at.y, at.z) }
	foot := func(at corner) maths.Vec { return maths.V(at.x, level, at.z) }
	made.triangle([triangleCorners]maths.Vec{top(one), top(other),
		foot(other)}, normals)
	made.triangle([triangleCorners]maths.Vec{top(one), foot(other),
		foot(one)}, normals)
}

// triangle lays a face of three corners of its own, each with a normal,
// where it has area.
func (made *builder) triangle(points, normals [triangleCorners]maths.Vec) {
	twice := points[1].Sub(points[0]).Cross(points[2].Sub(points[0])).Len()
	if !(twice > 2*leastArea) {
		return
	}
	first := len(made.points)
	made.points = append(made.points, points[:]...)
	made.normals = append(made.normals, normals[:]...)
	made.faces = append(made.faces, [triangleCorners]int{first,
		first + 1, first + 2})
}

// mesh is what was made, shaded smooth by its normals or flat; nil where
// nothing was.
func (made builder) mesh(smooth bool) (*mesh.Mesh, error) {
	if len(made.faces) == 0 {
		return nil, nil
	}
	if !smooth {
		return mesh.New(made.points, made.faces, nil, false)
	}
	return mesh.New(made.points, made.faces, made.normals, true)
}
