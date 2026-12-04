package cover

import (
	"math"
	"slices"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/shape"
)

// the numbers a stand is laid by
const (
	// hedgeStray is how far a hedge's plant strays either way across and
	// along its line, as a share of its spacing. Picked: planted by hand.
	hedgeStray = 0.15
	// noKind is the kind of a stand's plant, and noStand the stand of a
	// kind's. Defined: no index.
	noKind, noStand = -1, -1
)

// Laid is a cover laid on its ground: for each kind and each stand, its
// plants of each colour as one group of shared meshes, or nil where none
// is that colour.
type Laid struct {
	Kinds, Stands [][]*shape.MeshGroup
	placed        []placed
}

// Plant is one plant laid: the kind it is, or the stand it is of, the
// other noKind or noStand; where its foot stands, how tall it stands, and
// whether it is drawn from a far look.
type Plant struct {
	Kind, Stand int
	At          maths.Vec
	Height      float64
	Far         bool
}

// placed is one plant laid, where and turned how, and which look it is.
type placed struct {
	Plant
	space   maths.Subspace
	variant int
}

// place is a cell's ground as the kinds read it: the point and normal
// there, how much of it is the cover's surface, how steep it is, how wet
// it lies, and how far from a cliff's edge, as a share of the reach.
type place struct {
	point, normal          maths.Vec
	share, slope, wet, far float64
}

// Lay lays a cover on its ground about an eye: in each cell of its outline
// the eye sees, out of its clearings, a plant of the kind a draw picks as
// often as each kind takes to the ground there; then its stands, each
// plant where the stand puts it, out of the clearings. The same cover,
// looks, ground and eye lay the same plants every time.
func Lay(cover Cover, looks Looks, ground Ground, eye maths.Vec) (Laid,
	error) {
	laid, err := Place(cover, looks, ground, eye)
	if err != nil {
		return Laid{}, err
	}
	return laid, laid.Group(looks)
}

// Place is Lay without its groups: where every plant stands and which
// look it is, each near or far by its distance from the eye, so the looks
// each is drawn from may be chosen again before Group makes them.
func Place(cover Cover, looks Looks, ground Ground, eye maths.Vec) (Laid,
	error) {
	if err := cover.refusal(looks); err != nil {
		return Laid{}, err
	}
	laid := Laid{}
	cover.layCells(&laid, looks, cover.patchLevels(), ground, eye)
	for number, stand := range cover.Stands {
		cover.layStand(&laid, number, stand, looks.Stands[number], ground)
	}
	return laid, nil
}

// Group makes the laid plants' groups from the looks each is drawn from.
func (laid *Laid) Group(looks Looks) error {
	var err error
	laid.Kinds, laid.Stands, err = laid.grouped(looks)
	return err
}

// Plants is every plant laid, kinds' first.
func (laid Laid) Plants() []Plant {
	made := make([]Plant, 0, len(laid.placed))
	for _, each := range laid.placed {
		made = append(made, each.Plant)
	}
	return made
}

// Count is how many plants were laid, kinds' and stands'.
func (laid Laid) Count() int { return len(laid.placed) }

// Far is how many plants laid are drawn from far looks.
func (laid Laid) Far() int {
	far := 0
	for _, each := range laid.placed {
		if each.Far {
			far++
		}
	}
	return far
}

// layCells lays a plant in each cell of the outline's box where one
// stands.
func (cover Cover) layCells(laid *Laid, looks Looks, levels []float64,
	ground Ground, eye maths.Vec) {
	low, high := bounds(cover.Outline)
	cell := cover.cell()
	first, last := cellOf(low[0], cell), cellOf(high[0], cell)
	top, bottom := cellOf(low[1], cell), cellOf(high[1], cell)
	for column := first; column <= last; column++ {
		for row := top; row <= bottom; row++ {
			if spot, kept := cover.stand(looks, levels, ground, eye, column,
				row); kept {
				laid.placed = append(laid.placed, spot)
			}
		}
	}
}

// stand is the plant of one cell, and whether one stands there: none
// outside the outline, in a clearing, where the eye does not see, where
// there is no ground, or where the draw picks no kind.
func (cover Cover) stand(looks Looks, levels []float64, ground Ground,
	eye maths.Vec, column, row int) (placed, bool) {
	draw := cover.drawer(cellRealm, column, row)
	cell := cover.cell()
	x := cell * (float64(column) + half + stray*(2*draw(drawAcross)-1))
	z := cell * (float64(row) + half + stray*(2*draw(drawAlong)-1))
	if !inside(cover.Outline, x, z) || cover.cleared(x, z) ||
		!ground.Seen(x, z) {
		return placed{}, false
	}
	here, found := cover.read(ground, x, z)
	if !found {
		return placed{}, false
	}
	kind, picked := pick(cover.weights(here, levels), draw(drawKind))
	if !picked {
		return placed{}, false
	}
	far := here.point.Sub(eye).Len() > cover.Near
	chosen := looks.Near[kind]
	if far {
		chosen = looks.Far[kind]
	}
	each := cover.Kinds[kind]
	tall := each.Least + (each.Most-each.Least)*draw(drawHeight)
	return plantAt(Plant{Kind: kind, Stand: noStand, Height: tall,
		Far: far}, here, chosen, draw), true
}

// plantAt is a plant of a look drawn from looks, stood upright on a place
// and turned as drawn, scaled to its height, or the look's own where it
// says none, and sunk as far as the ground falls across its foot.
func plantAt(plant Plant, here place, looks []Look,
	draw func(int) float64) placed {
	variant := min(int(draw(drawVariant)*float64(len(looks))), len(looks)-1)
	look := looks[variant]
	if !(plant.Height > 0) {
		plant.Height = look.Height
	}
	scale := plant.Height / look.Height
	sunk := look.Foot * scale * here.slope
	foot := here.point.Sub(maths.YAxis.Scale(sunk))
	turn := maths.Rotation(maths.YAxis, fullTurn*draw(drawTurn))
	plant.At = here.point
	return placed{Plant: plant, space: maths.NewSubspace(foot, turn, scale),
		variant: variant}
}

// read is the ground under a place as the kinds read it, and whether
// there is any.
func (cover Cover) read(ground Ground, x, z float64) (place, bool) {
	point, normal, found := ground.Under(x, z)
	if !found {
		return place{}, false
	}
	return place{point: point, normal: normal,
		share: ground.Share(point, normal), slope: slopeOf(normal),
		wet: cover.wetness(ground, point),
		far: cover.edgeFar(ground, point, normal)}, true
}

// weights is the share of a cell each kind takes at a place: its share,
// eased by the slope, the wet, the cliff's edge and its patches, and by
// how much of the ground is the cover's surface; where together they ask
// more than the cell, each keeps its share of one.
func (cover Cover) weights(here place, levels []float64) []float64 {
	made := make([]float64, len(cover.Kinds))
	total := 0.0
	for index, kind := range cover.Kinds {
		made[index] = here.share * kind.Share * kind.takes(here) *
			cover.patched(index, levels[index], here.point)
		total += made[index]
	}
	if total > 1 {
		for index := range made {
			made[index] /= total
		}
	}
	return made
}

// takes is how much a kind takes to a place: whole on gentle ground,
// none from its steepest, its dry share to its wet share as the ground is
// wet, and its share at a cliff's edge up to whole at the edge's reach.
func (kind Kind) takes(here place) float64 {
	steep := 1 - maths.Smooth(kind.SteepUntil, kind.SteepNone, here.slope)
	wet := kind.Dry + (kind.Wet-kind.Dry)*here.wet
	edge := kind.AtEdge + (1-kind.AtEdge)*here.far
	return steep * wet * edge
}

// pick is the kind a draw falls on among the weights, and whether it falls
// on any: past them all, the cell stands bare.
func pick(weights []float64, draw float64) (int, bool) {
	sum := 0.0
	for index, weight := range weights {
		sum += weight
		if draw < sum {
			return index, true
		}
	}
	return 0, false
}

// patched is whether a kind with patches grows at a point, one or nought:
// its patch noise there is over the level that covers its share. A kind
// with none grows everywhere.
func (cover Cover) patched(index int, level float64, point maths.Vec) float64 {
	patches := cover.Kinds[index].Patches
	if patches == nil {
		return 1
	}
	if cover.patchAt(index, point.X, point.Z) >= level {
		return 1
	}
	return 0
}

// patchAt is a kind's patch noise at a place.
func (cover Cover) patchAt(index int, x, z float64) float64 {
	span := cover.Kinds[index].Patches.Span
	return noise.Fractal(cover.seedOf(patchRealm+uint64(index)), x/span, 0,
		z/span, patchOctaves)
}

// patchLevels is each kind's patch level: the noise over which its share
// of the outline's box lies, sampled on a grid across it. A kind with no
// patches has none.
func (cover Cover) patchLevels() []float64 {
	levels := make([]float64, len(cover.Kinds))
	low, high := bounds(cover.Outline)
	across := int(math.Sqrt(patchSamples))
	for index, kind := range cover.Kinds {
		if kind.Patches == nil {
			continue
		}
		samples := make([]float64, 0, across*across)
		for column := range across {
			for row := range across {
				x := low[0] + (high[0]-low[0])*(float64(column)+half)/
					float64(across)
				z := low[1] + (high[1]-low[1])*(float64(row)+half)/
					float64(across)
				samples = append(samples, cover.patchAt(index, x, z))
			}
		}
		slices.Sort(samples)
		at := int(float64(len(samples)) * (1 - kind.Patches.Share))
		levels[index] = samples[min(at, len(samples)-1)]
	}
	return levels
}

// wetness is how wet the ground lies at a point, nought to one: by a wet
// line near it, or by how far it lies under the ground about it.
func (cover Cover) wetness(ground Ground, point maths.Vec) float64 {
	wet := 0.0
	for _, line := range cover.Wet.Lines {
		off := distanceTo(line.Line, point.X, point.Z)
		wet = max(wet, 1-min(off/line.Reach, 1))
	}
	ways := [sides][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	sum, count := 0.0, 0
	for _, way := range ways {
		around, _, found := ground.Under(point.X+way[0]*cover.Wet.Around,
			point.Z+way[1]*cover.Wet.Around)
		if found {
			sum, count = sum+around.Y, count+1
		}
	}
	if count == 0 {
		return wet
	}
	low := sum/float64(count) - point.Y
	return max(wet, maths.Smooth(0, cover.Wet.Depth, low))
}

// edgeFar is how far down its fall line a place is from a cliff's edge,
// as a share of the edge's reach: the nearest of a few places down it
// whose ground is steeper than the edge's steep, and whole where none is.
// Level ground has no fall line.
func (cover Cover) edgeFar(ground Ground, point, normal maths.Vec) float64 {
	level := math.Hypot(normal.X, normal.Z)
	if !(level > 0) {
		return 1
	}
	for step := 1; step <= edgeSteps; step++ {
		along := cover.Edge.Downhill * float64(step) / edgeSteps
		_, below, found := ground.Under(point.X+normal.X/level*along,
			point.Z+normal.Z/level*along)
		if found && slopeOf(below) >= cover.Edge.Steep {
			return float64(step-1) / edgeSteps
		}
	}
	return 1
}

// layStand lays a stand's plants: along its hedge's line or about its
// clump's middle, each founded on the ground under it, none in a
// clearing or where there is no ground.
func (cover Cover) layStand(laid *Laid, number int, stand Stand,
	looks []Look, ground Ground) {
	for index := range stand.plants() {
		draw := cover.drawer(standRealm+uint64(number), index, 0)
		x, z := stand.placeOf(index, draw)
		if cover.cleared(x, z) {
			continue
		}
		point, normal, found := ground.Under(x, z)
		if !found {
			continue
		}
		here := place{point: point, normal: normal, slope: slopeOf(normal)}
		plant := Plant{Kind: noKind, Stand: number}
		laid.placed = append(laid.placed, plantAt(plant, here, looks, draw))
	}
}

// placeOf is where a stand's plant of an index stands: every spacing
// along its hedge, strayed a little, or drawn evenly over its clump.
func (stand Stand) placeOf(index int, draw func(int) float64) (float64,
	float64) {
	if len(stand.Line) == 0 {
		reach := stand.Across * math.Sqrt(draw(drawRadius))
		around := fullTurn * draw(drawAcross)
		return stand.At[0] + reach*math.Cos(around),
			stand.At[1] + reach*math.Sin(around)
	}
	at, way := along(stand.Line, float64(index)*stand.Spacing)
	on := hedgeStray * stand.Spacing * (2*draw(drawAlong) - 1)
	off := hedgeStray * stand.Spacing * (2*draw(drawAcross) - 1)
	return at[0] + way[0]*on - way[1]*off, at[1] + way[1]*on + way[0]*off
}

// along is the place a distance along a line of corners, and the unit way
// the line runs there; past its end, its last corner.
func along(line [][2]float64, distance float64) ([2]float64, [2]float64) {
	walked := 0.0
	way := [2]float64{1, 0}
	for at := 1; at < len(line); at++ {
		from, to := line[at-1], line[at]
		run := math.Hypot(to[0]-from[0], to[1]-from[1])
		if !(run > 0) {
			continue
		}
		way = [2]float64{(to[0] - from[0]) / run, (to[1] - from[1]) / run}
		if walked+run >= distance {
			share := distance - walked
			return [2]float64{from[0] + way[0]*share,
				from[1] + way[1]*share}, way
		}
		walked += run
	}
	return line[len(line)-1], way
}

// grouped is the laid plants as one group for each kind's and each
// stand's colours, each plant's mesh of that colour placed where it
// stands.
func (laid Laid) grouped(looks Looks) ([][]*shape.MeshGroup,
	[][]*shape.MeshGroup, error) {
	kinds := membersFor(looks.Near)
	stands := membersFor(looks.Stands)
	for _, spot := range laid.placed {
		into, look := kinds, Look{}
		switch {
		case spot.Kind == noKind:
			into, look = stands, looks.Stands[spot.Stand][spot.variant]
		case spot.Far:
			look = looks.Far[spot.Kind][spot.variant]
		default:
			look = looks.Near[spot.Kind][spot.variant]
		}
		which := max(spot.Kind, spot.Stand)
		for slot, parts := range look.Parts {
			for _, part := range parts {
				if slot < len(into[which]) {
					into[which][slot] = append(into[which][slot],
						shape.MeshMember{Mesh: part.Mesh,
							Space: part.Space.Within(spot.space)})
				}
			}
		}
	}
	madeKinds, err := groups(kinds)
	if err != nil {
		return nil, nil, err
	}
	madeStands, err := groups(stands)
	return madeKinds, madeStands, err
}

// membersFor is an empty list of members for each colour of each kind or
// stand, as many colours as its first look has.
func membersFor(looks [][]Look) [][][]shape.MeshMember {
	made := make([][][]shape.MeshMember, len(looks))
	for index, each := range looks {
		made[index] = make([][]shape.MeshMember, len(each[0].Parts))
	}
	return made
}

// groups is a group of each colour's members, or nil for a colour with
// none.
func groups(members [][][]shape.MeshMember) ([][]*shape.MeshGroup, error) {
	made := make([][]*shape.MeshGroup, len(members))
	for which, colours := range members {
		made[which] = make([]*shape.MeshGroup, len(colours))
		for slot, each := range colours {
			if len(each) == 0 {
				continue
			}
			var err error
			made[which][slot], err = shape.NewMeshGroup(each)
			if err != nil {
				return nil, err
			}
		}
	}
	return made, nil
}

// cleared is whether a place lies in any of the cover's clearings.
func (cover Cover) cleared(x, z float64) bool {
	for _, outline := range cover.Clear {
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

// bounds is the least and the most x and z an outline's corners reach.
func bounds(outline [][2]float64) ([2]float64, [2]float64) {
	low := [2]float64{math.Inf(1), math.Inf(1)}
	high := [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, corner := range outline {
		low = [2]float64{min(low[0], corner[0]), min(low[1], corner[1])}
		high = [2]float64{max(high[0], corner[0]), max(high[1], corner[1])}
	}
	return low, high
}

// distanceTo is how far a place is from a line of corners, or from its one
// corner.
func distanceTo(line [][2]float64, x, z float64) float64 {
	nearest := math.Hypot(x-line[0][0], z-line[0][1])
	for at := 1; at < len(line); at++ {
		from, to := line[at-1], line[at]
		run := [2]float64{to[0] - from[0], to[1] - from[1]}
		square := run[0]*run[0] + run[1]*run[1]
		share := 0.0
		if square > 0 {
			share = ((x-from[0])*run[0] + (z-from[1])*run[1]) / square
		}
		share = min(max(share, 0), 1)
		nearest = min(nearest, math.Hypot(x-from[0]-run[0]*share,
			z-from[1]-run[1]*share))
	}
	return nearest
}

// cellOf is the number of the cell a place along one axis is in.
func cellOf(place, cell float64) int {
	return int(math.Floor(place / cell))
}

// slopeOf is the rise over run of ground facing a normal.
func slopeOf(normal maths.Vec) float64 {
	return math.Hypot(normal.X, normal.Z) / math.Abs(normal.Y)
}
