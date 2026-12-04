package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

// A drawn solid is a mechanism solid whose shape is given as points. A
// turned solid is a profile, radius against height, turned about local z,
// as a lathe turns work or a coppersmith raises a pot. A tube is a round
// section swept along a path, bending smoothly through each of its points.

const (
	// drawnMostPoints is the most points a profile or a path may give:
	// picked, many more than a smooth pot or a bent pipe needs.
	drawnMostPoints = 512
	// drawnLeastProfile is the fewest points of a profile that turn into
	// something with room inside: defined, a triangle's three.
	drawnLeastProfile = 3
	// drawnLeastPath is the fewest points a path runs between: defined.
	drawnLeastPath = 2
	// drawnFarthest is the farthest a point may stand from the solid's
	// own middle, in metres: the bound every mechanism solid's sizes keep.
	drawnFarthest = 1000
	// drawnClosest is the least size of a drawn solid, in metres: its
	// widest radius, a tube's radius and the step between two points of a
	// path. The least size every mechanism solid keeps.
	drawnClosest = .00001
	// tubeSpanSteps is how many rings a tube takes from one point of its
	// path to the next: picked, so a right-angled bend is cut in eight.
	tubeSpanSteps = 8
	// tubeLeastAround is the fewest sides round a tube: picked, the
	// fewest a ring is cut into.
	tubeLeastAround = 12
	// catmullSixth is how far along the chord across a Catmull-Rom span's
	// neighbours its Bezier handles reach: defined, a sixth, for the
	// uniform spline (Catmull and Rom, 1974).
	catmullSixth = 1.0 / 6
)

// The reasons a solid's points are refused before its sizes are read.
var (
	errProfileKind = errors.New("a profile requires a turned solid")
	errPathKind    = errors.New("a path requires a tube")
)

// drawnRefusal is why a solid's profile or path cannot be: given to a kind
// that takes none; or nothing.
func (solid mechanismSolid) drawnRefusal() error {
	if solid.Kind != "turned" && len(solid.Profile) != 0 {
		return errProfileKind
	}
	if solid.Kind != "tube" && len(solid.Path) != 0 {
		return errPathKind
	}
	return nil
}

// validDrawn is whether a turned solid or a tube has a shape: a profile
// it can turn, or a path of distinct points and a radius; and no size
// its kind does not take.
func (solid mechanismSolid) validDrawn() bool {
	bare := solid.Size == [3]float64{} && solid.Bore == 0 &&
		solid.Length == 0 && solid.Taper == 0 && solid.SweepDeg == 0
	if solid.Kind == "turned" {
		return bare && solid.Radius == 0 && solid.validProfile()
	}
	return bare && solid.Radius >= drawnClosest &&
		solid.Radius <= drawnFarthest && solid.validPath()
}

// validProfile is whether a profile has enough points and not too many,
// each a radius of nought or more and a height, within reach of the
// solid's middle, and reaches out from the axis somewhere.
func (solid mechanismSolid) validProfile() bool {
	count := len(solid.Profile)
	if count < drawnLeastProfile || count > drawnMostPoints {
		return false
	}
	widest := 0.0
	for _, point := range solid.Profile {
		if !(point[0] >= 0 && point[0] <= drawnFarthest) ||
			!(math.Abs(point[1]) <= drawnFarthest) {
			return false
		}
		widest = max(widest, point[0])
	}
	return widest >= drawnClosest
}

// validPath is whether a path has enough points and not too many, each
// within reach of the solid's middle and apart from the one before it.
func (solid mechanismSolid) validPath() bool {
	count := len(solid.Path)
	if count < drawnLeastPath || count > drawnMostPoints {
		return false
	}
	for index, point := range solid.Path {
		here := mechanismVec(point)
		if !(here.Len() <= drawnFarthest) {
			return false
		}
		if index > 0 && !(here.Sub(mechanismVec(solid.Path[index-1])).Len() >=
			drawnClosest) {
			return false
		}
	}
	return true
}

// turned is a turned solid's skin: its profile turned about local z, its
// faces turned out whichever way round the profile runs.
func (solid mechanismSolid) turned(fine cut) surface {
	upright := maths.NewSubspace(maths.Vec{},
		maths.Rotation(maths.XAxis, math.Pi/2), 1)
	skin := (roundProfile{turnedProfile{points: solid.Profile}}).skin(fine)
	return outwardMechanismSkin(skin.placed(upright))
}

// tube is a tube's skin: a ring round each of its centres, square to the
// path there, carried along the path without twisting, and capped at
// each end.
func (solid mechanismSolid) tube(fine cut) surface {
	centres := solid.tubeCentres()
	around := max(fine.around, tubeLeastAround)
	last := len(centres) - 1
	rings := make([][]maths.Vec, len(centres))
	across := maths.Vec{}
	for index, centre := range centres {
		ahead, behind := centres[min(index+1, last)], centres[max(index-1, 0)]
		along := ahead.Sub(behind).Unit()
		across = squareTo(across, along)
		rings[index] = ringAbout(centre, along, across, solid.Radius, around)
	}
	return outwardMechanismSkin(geometry.Loft[face](rings))
}

// tubeCentres is the middle of each of a tube's rings: each point of its
// path and, between each two, more on the Catmull-Rom spline through
// them all, which bends smoothly through every point.
func (solid mechanismSolid) tubeCentres() []maths.Vec {
	points := make([]maths.Vec, len(solid.Path))
	for index, point := range solid.Path {
		points[index] = mechanismVec(point)
	}
	last := len(points) - 1
	centres := make([]maths.Vec, 0, last*tubeSpanSteps+1)
	for span := range last {
		before, after := points[max(span-1, 0)], points[min(span+2, last)]
		for step := range tubeSpanSteps {
			share := float64(step) / tubeSpanSteps
			centres = append(centres, catmullRom(before, points[span],
				points[span+1], after, share))
		}
	}
	return append(centres, points[last])
}

// catmullRom is the point a share of the way from b to c on the uniform
// Catmull-Rom spline through a, b, c and d, found as the Bezier span
// with the same ends and slopes, by de Casteljau's steps between points.
func catmullRom(a, b, c, d maths.Vec, share float64) maths.Vec {
	near := b.Add(c.Sub(a).Scale(catmullSixth))
	far := c.Sub(d.Sub(b).Scale(catmullSixth))
	first := drawnBetween(b, near, share)
	second := drawnBetween(near, far, share)
	third := drawnBetween(far, c, share)
	return drawnBetween(drawnBetween(first, second, share),
		drawnBetween(second, third, share), share)
}

// drawnBetween is the point a share of the way from one point to another.
func drawnBetween(from, to maths.Vec, share float64) maths.Vec {
	return from.Add(to.Sub(from).Scale(share))
}

// squareTo is a unit direction square to along, as near as can be to the
// one before, so each ring is the last carried on without a twist (the
// parallel transport of a frame along a curve); for the first ring, the
// axis along least points, made square to it.
func squareTo(before, along maths.Vec) maths.Vec {
	if before == (maths.Vec{}) {
		before = maths.XAxis
		if math.Abs(along.Y) < math.Abs(along.X) {
			before = maths.YAxis
		}
		if math.Abs(along.Z) < math.Abs(before.Dot(along)) {
			before = maths.ZAxis
		}
	}
	return before.Sub(along.Scale(before.Dot(along))).Unit()
}

// ringAbout is a ring of corners of a radius round a centre, square to
// along, the first of them out along across.
func ringAbout(centre, along, across maths.Vec, radius float64,
	around int) []maths.Vec {
	other := along.Cross(across)
	ring := make([]maths.Vec, around)
	for side := range ring {
		sin, cos := math.Sincos(fullTurn * float64(side) / float64(around))
		ring[side] = centre.Add(across.Scale(cos * radius)).
			Add(other.Scale(sin * radius))
	}
	return ring
}

// drawnBounds is the box a turned solid or a tube fills in its own space:
// its widest radius round its axis from its lowest to its highest point,
// or its centres and its radius round them.
func (solid mechanismSolid) drawnBounds() maths.Box {
	if solid.Kind == "turned" {
		widest, low, high := 0.0, math.Inf(1), math.Inf(-1)
		for _, point := range solid.Profile {
			widest = max(widest, point[0])
			low, high = min(low, point[1]), max(high, point[1])
		}
		return maths.NewBox(maths.V(-widest, -widest, low),
			maths.V(widest, widest, high))
	}
	centres := solid.tubeCentres()
	box := maths.NewBox(centres[0], centres[0])
	for _, centre := range centres {
		box = enclosing(box, maths.NewBox(centre, centre))
	}
	reach := maths.V(solid.Radius, solid.Radius, solid.Radius)
	return maths.NewBox(box.Min.Sub(reach), box.Max.Add(reach))
}

// key is what a solid's mesh is kept under: the same for two solids of
// one kind, finish and size, whose meshes are the same.
func (solid mechanismSolid) key() string { return fmt.Sprintf("%v", solid) }
