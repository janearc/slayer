package strew

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
)

// Ground is what a strew lies on, as the camera that draws it sees it. A
// place on it is x east and z south, in metres, and up is y.
type Ground interface {
	// Under is the ground straight under a place: the point on it, its
	// unit normal turned up, and whether there is ground there at all.
	Under(x, z float64) (point, normal maths.Vec, found bool)
	// Seen is whether the camera may see what lies at a place, or what
	// lies there may shade what it sees. It is asked before Under, so it
	// must be cheap and may say yes too often.
	Seen(x, z float64) bool
}

// Laid is a strew laid on its ground: for each colour, the stones of that
// colour as one group of shared meshes, or nil where no stone is it.
type Laid struct {
	Groups []*shape.MeshGroup
	placed []placed
	walled int
}

// placed is one stone laid: where, turned how and how large, which shape
// and colour it is, the point on the ground under it, and how far it is
// sunk into the ground, metres.
type placed struct {
	space         maths.Subspace
	shape, colour int
	ground        maths.Vec
	depth         float64
}

// Lay lays a strew on its ground about an eye: in each class, a stone in
// each cell within the class's reach the eye sees, kept by a draw as often
// as the ground's slope asks, none in a clearing; then its walls, whole,
// clearings or none. The same strew, shapes, ground and eye lay the same
// stones every time.
func Lay(strew Strew, shapes []*mesh.Mesh, ground Ground,
	eye maths.Vec) (Laid, error) {
	if err := strew.refusal(len(shapes)); err != nil {
		return Laid{}, err
	}
	heights := heightsOf(shapes)
	laid := Laid{}
	for _, each := range strew.classes() {
		strew.layClass(&laid, each, heights, ground, eye)
	}
	for number, wall := range strew.Walls {
		strew.layWall(&laid, number, wall, heights, ground)
	}
	var err error
	laid.Groups, err = laid.grouped(shapes, strew.Colours)
	return laid, err
}

// Count is how many stones were laid, walls and all.
func (laid Laid) Count() int { return len(laid.placed) }

// Walled is how many of the stones laid stand in walls.
func (laid Laid) Walled() int { return laid.walled }

// heightsOf is how high each shape stands over its foot, as made.
func heightsOf(shapes []*mesh.Mesh) []float64 {
	heights := make([]float64, len(shapes))
	for kind, each := range shapes {
		box := each.Bounds()
		heights[kind] = box.Max.Y - box.Min.Y
	}
	return heights
}

// cellOf is the number of the cell a place along one axis is in.
func cellOf(place, cell float64) int {
	return int(math.Floor(place / cell))
}

// layClass lays one class's stones: a stone a cell of the square about
// the eye its reach spans, where one is kept.
func (strew Strew) layClass(laid *Laid, each class, heights []float64,
	ground Ground, eye maths.Vec) {
	first := cellOf(eye.X-each.reach, each.cell)
	last := cellOf(eye.X+each.reach, each.cell)
	top := cellOf(eye.Z-each.reach, each.cell)
	bottom := cellOf(eye.Z+each.reach, each.cell)
	for column := first; column <= last; column++ {
		for row := top; row <= bottom; row++ {
			spot, kept := strew.stand(ground, eye, each, heights, column, row)
			if kept {
				laid.placed = append(laid.placed, spot)
			}
		}
	}
}

// stand is the stone of one cell of a class, and whether one lies there:
// none past the reach, in a clearing, where the eye does not see, where
// there is no ground, or where the draw says not.
func (strew Strew) stand(ground Ground, eye maths.Vec, each class,
	heights []float64, column, row int) (placed, bool) {
	draw := strew.drawer(classRealm+uint64(each.index), column, row)
	x := each.cell * (float64(column) + half + stray*(2*draw(drawAcross)-1))
	z := each.cell * (float64(row) + half + stray*(2*draw(drawAlong)-1))
	if math.Hypot(x-eye.X, z-eye.Z) > each.reach || strew.cleared(x, z) ||
		!ground.Seen(x, z) {
		return placed{}, false
	}
	point, normal, found := ground.Under(x, z)
	far := point.Sub(eye).Len()
	if !found || far > each.reach {
		return placed{}, false
	}
	fade := 1 - maths.Smooth(each.reach*fadeFrom, each.reach, far)
	if draw(drawKeep) >= strew.weight(ground, point, normal)*fade {
		return placed{}, false
	}
	length := each.length(strew.Power, draw(drawSize))
	return strew.stone(draw, heights, point, normal, length), true
}

// weight is the share of the steepest ground's stones a place keeps: the
// flat share, eased up to whole as the ground there, or the ground the
// uphill reach above it, grows steep. Level ground has no uphill.
func (strew Strew) weight(ground Ground, point, normal maths.Vec) float64 {
	steep := slopeOf(normal)
	if level := math.Hypot(normal.X, normal.Z); level > 0 {
		x := point.X - normal.X/level*strew.Uphill
		z := point.Z - normal.Z/level*strew.Uphill
		if _, above, found := ground.Under(x, z); found {
			steep = max(steep, slopeOf(above))
		}
	}
	rise := maths.Smooth(strew.SteepFrom, strew.SteepUntil, steep)
	return strew.Flat + (1-strew.Flat)*rise
}

// slopeOf is the rise over run of ground facing a normal.
func slopeOf(normal maths.Vec) float64 {
	return math.Hypot(normal.X, normal.Z) / math.Abs(normal.Y)
}

// stone is a stone of a length on the ground at a point: of the shape and
// colour drawn, upright on the normal and turned about it as drawn, and
// sunk along the normal by its share of its height.
func (strew Strew) stone(draw func(int) float64, heights []float64,
	point, normal maths.Vec, length float64) placed {
	up := normal.Unit()
	kind := int(draw(drawShape) * float64(len(heights)))
	depth := strew.sink(length) * heights[kind] * length
	turn := maths.Upright(up).Then(maths.Rotation(maths.YAxis,
		fullTurn*draw(drawTurn)))
	return placed{space: maths.NewSubspace(point.Sub(up.Scale(depth)), turn,
		length), shape: kind, colour: int(draw(drawColour) *
		float64(strew.Colours)), ground: point, depth: depth}
}

// cleared is whether a place lies in any of the strew's clearings.
func (strew Strew) cleared(x, z float64) bool {
	for _, outline := range strew.Clear {
		if inside(outline, x, z) {
			return true
		}
	}
	return false
}

// inside is whether a place lies inside an outline: a line from it toward
// greater x crosses an odd number of the outline's edges.
func inside(outline [][2]float64, x, z float64) bool {
	in := false
	for at := range outline {
		from, to := outline[at], outline[(at+1)%len(outline)]
		if (from[1] > z) != (to[1] > z) &&
			x < from[0]+(z-from[1])*(to[0]-from[0])/(to[1]-from[1]) {
			in = !in
		}
	}
	return in
}

// grouped is the laid stones as one group a colour, each its shape's mesh
// placed where it lies.
func (laid Laid) grouped(shapes []*mesh.Mesh,
	colours int) ([]*shape.MeshGroup, error) {
	members := make([][]shape.MeshMember, colours)
	for _, spot := range laid.placed {
		members[spot.colour] = append(members[spot.colour],
			shape.MeshMember{Mesh: shapes[spot.shape], Space: spot.space})
	}
	made := make([]*shape.MeshGroup, colours)
	for colour, each := range members {
		if len(each) == 0 {
			continue
		}
		var err error
		if made[colour], err = shape.NewMeshGroup(each); err != nil {
			return nil, err
		}
	}
	return made, nil
}
