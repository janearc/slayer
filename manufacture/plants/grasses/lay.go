package grasses

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/shape"
)

// the numbers a sward is stood on its ground by
const (
	// stray is the most a tuft strays from the middle of its cell, either
	// way along each axis, as a share of the cell. Picked: enough that no
	// rows read, little enough that no gaps open.
	stray = 0.25
	// fadeFrom is where tufts begin to thin, as a share of the reach: from
	// there they thin to none at the reach, so where the blades end and
	// the cover's own colour carries the ground is no line. Picked.
	fadeFrom = 0.6
)

// which draw of a cell a number is for
const (
	cellAcross  = iota // how far its tuft strays across
	cellAlong          // how far its tuft strays along
	cellKeep           // whether its tuft stands
	cellTussock        // whether its tuft is a tussock
	cellKind           // which of the tufts it is
	cellTurn           // how far it turns about its up
)

// Ground is what a sward stands on, as the camera that draws it sees it.
// A place on it is x east and z south, in metres, and up is y.
type Ground interface {
	// Under is the ground straight under a place: the point on it, its
	// unit normal turned up, and whether there is ground there at all.
	Under(x, z float64) (point, normal maths.Vec, found bool)
	// Share is how much of the ground at a point, facing as normal says,
	// is the surface the sward grows on: nought to one.
	Share(point, normal maths.Vec) float64
	// Seen is whether the camera may see what stands at a place, at any
	// height, or what stands there may shade what it sees. It is asked
	// before Under, so it must be cheap and may say yes too often.
	Seen(x, z float64) bool
}

// Laid is a sward stood on its ground: for each slot, the sward's living
// colours and then its straw, the tufts' blades of that colour as one
// group of shared meshes, or nil where no blade is that colour.
type Laid struct {
	Groups []*shape.MeshGroup
	tufts  []tuft
	placed []placed
}

// placed is one tuft stood on the ground: where and turned how, and
// which of the sward's tufts it is.
type placed struct {
	space maths.Subspace
	kind  int
}

// Lay stands a sward on its ground about an eye: a tuft in each cell
// within the sward's reach that the eye sees, kept by a draw as often as
// the ground is the sward's surface, thinning to none at the reach. The
// same sward, ground and eye lay the same tufts every time.
func Lay(sward Sward, ground Ground, eye maths.Vec) (Laid, error) {
	if !sward.sayable() {
		return Laid{}, ErrSward
	}
	laid := Laid{tufts: sward.tufts()}
	cell := sward.cell()
	first, last := cellOf(eye.X-sward.Near, cell), cellOf(eye.X+sward.Near,
		cell)
	top, bottom := cellOf(eye.Z-sward.Near, cell),
		cellOf(eye.Z+sward.Near, cell)
	for column := first; column <= last; column++ {
		for row := top; row <= bottom; row++ {
			if spot, kept := sward.stand(ground, eye, column, row,
				cell); kept {
				laid.placed = append(laid.placed, spot)
			}
		}
	}
	var err error
	laid.Groups, err = laid.grouped(sward.slots())
	return laid, err
}

// Thinning is the band, metres from the eye, across which the sward's
// tufts thin from whole to none: what stands on the ground past it is
// the cover's to carry, eased in across the same band.
func (sward Sward) Thinning() (from, until float64) {
	return sward.Near * fadeFrom, sward.Near
}

// cellOf is the number of the cell a place along one axis is in.
func cellOf(place, cell float64) int {
	return int(math.Floor(place / cell))
}

// stand is the tuft of one cell, stood on the ground under it, and
// whether one stands there: none past the reach, where there is no
// ground, where the eye does not see, or where the draw says not.
func (sward Sward) stand(ground Ground, eye maths.Vec, column, row int,
	cell float64) (placed, bool) {
	seed := sward.seedOf(cellRealm)
	draw := func(which int) float64 {
		return noise.Hash3(seed, int64(column), int64(row), int64(which))
	}
	x := cell * (float64(column) + half + stray*(2*draw(cellAcross)-1))
	z := cell * (float64(row) + half + stray*(2*draw(cellAlong)-1))
	if math.Hypot(x-eye.X, z-eye.Z) > sward.Near || !ground.Seen(x, z) {
		return placed{}, false
	}
	point, normal, found := ground.Under(x, z)
	far := point.Sub(eye).Len()
	if !found || far > sward.Near {
		return placed{}, false
	}
	from, until := sward.Thinning()
	fade := 1 - maths.Smooth(from, until, far)
	if draw(cellKeep) >= ground.Share(point, normal)*fade {
		return placed{}, false
	}
	kind := int(draw(cellKind) * tuftKinds)
	if draw(cellTussock) < sward.Tussocks {
		kind = tuftKinds + int(draw(cellKind)*tussockKinds)
	}
	turn := maths.Upright(normal).Then(maths.Rotation(maths.YAxis,
		fullTurn*draw(cellTurn)))
	return placed{space: maths.NewSubspace(point, turn, 1), kind: kind}, true
}

// grouped is the laid tufts as one group a slot: each tuft's mesh of that
// slot, where it has one, placed where the tuft stands.
func (laid Laid) grouped(slots int) ([]*shape.MeshGroup, error) {
	made, err := meshes(laid.tufts)
	if err != nil {
		return nil, err
	}
	members := make([][]shape.MeshMember, slots)
	for _, spot := range laid.placed {
		for slot, skin := range made[spot.kind] {
			if skin != nil {
				members[slot] = append(members[slot],
					shape.MeshMember{Mesh: skin, Space: spot.space})
			}
		}
	}
	return groups(members)
}

// groups is a group of each slot's members, or nil for a slot with none.
func groups(members [][]shape.MeshMember) ([]*shape.MeshGroup, error) {
	made := make([]*shape.MeshGroup, len(members))
	for slot, each := range members {
		if len(each) == 0 {
			continue
		}
		var err error
		if made[slot], err = shape.NewMeshGroup(each); err != nil {
			return nil, err
		}
	}
	return made, nil
}

// Tufts is how many tufts stand.
func (laid Laid) Tufts() int { return len(laid.placed) }

// Blades is how many blades stand, in every tuft.
func (laid Laid) Blades() int {
	count := 0
	for _, spot := range laid.placed {
		count += len(laid.tufts[spot.kind].roots)
	}
	return count
}

// Places is where each tuft stands: the point on the ground under it.
func (laid Laid) Places() []maths.Vec {
	places := make([]maths.Vec, 0, len(laid.placed))
	for _, spot := range laid.placed {
		places = append(places, spot.space.Origin)
	}
	return places
}

// Roots is where each blade meets the ground, tuft by tuft.
func (laid Laid) Roots() []maths.Vec {
	roots := make([]maths.Vec, 0, laid.Blades())
	for _, spot := range laid.placed {
		for _, root := range laid.tufts[spot.kind].roots {
			roots = append(roots, spot.space.Out(root))
		}
	}
	return roots
}
