package cereals

import (
	"errors"
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
)

// A field is laid in rows: from its outline's first corner, a row every
// so many metres across the way the rows run and a place every so many
// metres along each, each place inside the outline and kept as often as
// the crop comes up, its plant founded on the ground under it.

// the numbers a field is laid by
const (
	// MostPlants is the most places a field's rows may walk: the places
	// of its rows across the box its outline fills. It bounds the places
	// walked, the rays cast and the plants held. Picked: eight times the
	// distillery's field of 80 by 40 metres.
	MostPlants = 200000
	// DemoWithin and QuickWithin are how far from the eye, metres, a
	// field's plants are drawn at demo and at quick when the field says
	// not. Picked: demo while a leaf's wave is wider than a pixel at the
	// films slayer draws, quick while a tassel's branch is.
	DemoWithin  = 15
	QuickWithin = 60
	// variants is how many different plants a field draws at each level,
	// each its own draws. Picked: enough that no repeat reads in a row.
	variants = 8
	// leastCorners is the fewest corners an outline has. Defined.
	leastCorners = 3
)

// the realms a field's draws are made in, so its plants' draws and its
// places' are not one another's
const (
	plantRealm = 1 // defined: a variant's parts
	placeRealm = 2 // defined: the rows' places
)

// which draw of a place a number is for
const (
	placeAlong   = iota // how far its plant strays along the row
	placeAcross         // how far it strays across the row
	placeKept           // whether a plant came up there
	placeVariant        // which of the plants it is
	placeHeading        // how far its ranks turn from square to the row
	placeLeanWay        // which way it leans
	placeLean           // how far it leans
)

// ErrField is the refusal of a field that cannot be laid: one of fewer
// than three corners, no way for its rows, rows or places no distance
// apart, a far nearer than its near, or more places than MostPlants.
var ErrField = errors.New("cereals: a field needs three corners, a way " +
	"its rows run, rows and places more than none apart, a near no " +
	"farther than its far, and no more places than MostPlants")

// Ground is what a field stands on, as drawn. A place on it is x east and
// z south, in metres, and up is y.
type Ground interface {
	// Under is the ground straight under a place: the point on it, its
	// unit normal turned up, and whether there is ground there at all.
	Under(x, z float64) (point, normal maths.Vec, found bool)
}

// Field is a crop sown in rows, in the scene's metres.
type Field struct {
	// Profile is the crop, read from a book, and Growth how far it has
	// grown on the scene's day.
	Profile Profile
	Growth  Growth
	// Corners is the field's outline, each [x, z], in order round it.
	Corners [][2]float64
	// Along is the way the rows run, [x, z]; Rows is how far apart the
	// rows are, and Spacing how far apart the places in a row.
	Along         [2]float64
	Rows, Spacing float64
	// Near and Far are how far from the eye plants are drawn at demo and
	// at quick; past Far they are drawn at hull.
	Near, Far float64
	// Seed is the number every plant and every place is drawn from.
	Seed uint64
	// Lines, where the field has them, are its rows instead of rows
	// straight across its outline: each a line of corners [x, z] its
	// places are laid along, Spacing apart, as rows that follow a contour
	// are. Its places are still only those inside its outline.
	Lines [][][2]float64
}

// Laid is a field stood on its ground: for each slot, every plant's faces
// of that slot's colour as one group of shared meshes, or nil where no
// plant has any.
type Laid struct {
	Groups []*shape.MeshGroup
	placed []placed
	made   map[variantKey]plant
}

// placed is one plant stood on the ground: where and turned how, and
// which plant at which level it is.
type placed struct {
	space maths.Subspace
	key   variantKey
}

// variantKey is one plant a field draws: its level and its variant.
type variantKey struct{ level, variant int }

// rowFrame is a field's rows as a frame: its first corner, the unit ways
// along and across its rows, and the span its outline fills along each.
type rowFrame struct {
	origin, along, across                      [2]float64
	alongLow, alongHigh, acrossLow, acrossHigh float64
}

// Lay stands a field on its ground about an eye: a plant at each place of
// its rows inside its outline that the crop came up at and that has
// ground under it, drawn as finely as its distance from the eye asks. A
// bare field stands none. The same field, ground and eye lay the same.
func Lay(field Field, ground Ground, eye maths.Vec) (Laid, error) {
	if !field.sayable() {
		return Laid{}, ErrField
	}
	laid := Laid{made: map[variantKey]plant{}}
	switch {
	case field.Growth.Stage == Bare:
	case len(field.Lines) > 0:
		laid.placed = field.alongLines(ground, eye)
	default:
		laid.placed = field.across(ground, eye)
	}
	var err error
	laid.Groups, err = laid.grouped(field)
	return laid, err
}

// across is the plants of a field's rows straight across its outline.
func (field Field) across(ground Ground, eye maths.Vec) []placed {
	var stood []placed
	frame := frameOf(field.Corners, field.Along)
	first, last := spanOf(frame.acrossLow, frame.acrossHigh, field.Rows)
	start, end := spanOf(frame.alongLow, frame.alongHigh, field.Spacing)
	for row := first; row <= last; row++ {
		for place := start; place <= end; place++ {
			if spot, kept := field.stand(ground, eye, frame, row,
				place); kept {
				stood = append(stood, spot)
			}
		}
	}
	return stood
}

// alongLines is the plants of a field's rows along its lines: a place
// every Spacing along each line from its first corner, each run of the
// line a frame of its own, so its plants stray along and across that run
// and stand square to it.
func (field Field) alongLines(ground Ground, eye maths.Vec) []placed {
	var stood []placed
	for row, line := range field.Lines {
		walked := 0.0
		for at := 1; at < len(line); at++ {
			frame, length := runFrame(line[at-1], line[at], walked,
				field.Rows*float64(row))
			first := int(math.Ceil(walked / field.Spacing))
			last := int(math.Ceil((walked+length)/field.Spacing)) - 1
			for place := first; place <= last; place++ {
				if spot, kept := field.stand(ground, eye, frame, row,
					place); kept {
					stood = append(stood, spot)
				}
			}
			walked += length
		}
	}
	return stood
}

// runFrame is a run of a row's line as the frame its places are laid in,
// and how long the run is: the frame's origin set back along the run by
// how far the line was walked before it, and across it by the row's own
// offset, so that a place's number and the row's say where it is.
func runFrame(from, to [2]float64, walked, offset float64) (rowFrame,
	float64) {
	length := math.Hypot(to[0]-from[0], to[1]-from[1])
	along := [2]float64{(to[0] - from[0]) / length,
		(to[1] - from[1]) / length}
	across := [2]float64{-along[1], along[0]}
	return rowFrame{along: along, across: across, origin: [2]float64{
		from[0] - along[0]*walked - across[0]*offset,
		from[1] - along[1]*walked - across[1]*offset}}, length
}

// Places is how many places a field's rows walk: the rows across the box
// its outline fills, square to the way they run, times the places along
// it. It is what MostPlants bounds; a field that cannot be walked walks
// more than any.
func Places(corners [][2]float64, along [2]float64, rows,
	spacing float64) float64 {
	if len(corners) < leastCorners || !(rows > 0) || !(spacing > 0) ||
		!(math.Hypot(along[0], along[1]) > 0) {
		return math.Inf(1)
	}
	frame := frameOf(corners, along)
	return (math.Floor((frame.alongHigh-frame.alongLow)/spacing) + whole) *
		(math.Floor((frame.acrossHigh-frame.acrossLow)/rows) + whole)
}

// Area is how much ground an outline holds, square metres.
func Area(corners [][2]float64) float64 {
	twiceArea := 0.0
	for at, corner := range corners {
		next := corners[(at+1)%len(corners)]
		twiceArea += corner[0]*next[1] - next[0]*corner[1]
	}
	return math.Abs(twiceArea) * half
}

// Plants is how many plants stand.
func (laid Laid) Plants() int { return len(laid.placed) }

// Places is where each plant stands: the point on the ground under it.
func (laid Laid) Places() []maths.Vec {
	places := make([]maths.Vec, 0, len(laid.placed))
	for _, spot := range laid.placed {
		places = append(places, spot.space.Origin)
	}
	return places
}

// Feet is every point of every plant's stalk's foot, where it stands.
func (laid Laid) Feet() []maths.Vec {
	var feet []maths.Vec
	for _, spot := range laid.placed {
		for _, foot := range laid.made[spot.key].feet {
			feet = append(feet, spot.space.Out(foot))
		}
	}
	return feet
}

// Levels is how many plants stand at each level, demo, quick and hull.
func (laid Laid) Levels() [levels]int {
	var counts [levels]int
	for _, spot := range laid.placed {
		counts[spot.key.level]++
	}
	return counts
}

// sayable is whether the field can be laid.
func (field Field) sayable() bool {
	return field.Near >= 0 && field.Far >= field.Near &&
		field.walks() <= MostPlants
}

// walks is how many places the field's rows walk: its lines' places,
// where it has lines, and otherwise what Places says of its outline. A
// line's place every Spacing along it, its first corner's among them.
func (field Field) walks() float64 {
	if len(field.Lines) == 0 {
		return Places(field.Corners, field.Along, field.Rows, field.Spacing)
	}
	if !(field.Spacing > 0) || len(field.Corners) < leastCorners {
		return math.Inf(1)
	}
	total := 0.0
	for _, line := range field.Lines {
		for at := 1; at < len(line); at++ {
			total += math.Hypot(line[at][0]-line[at-1][0],
				line[at][1]-line[at-1][1])
		}
	}
	return math.Floor(total/field.Spacing) + float64(len(field.Lines))
}

// seedOf is the field's seed for one realm of its draws.
func (field Field) seedOf(realm uint64) uint64 {
	return noise.Mix(field.Seed + realm*noise.Golden)
}

// frameOf is an outline's rows as a frame from its first corner.
func frameOf(corners [][2]float64, along [2]float64) rowFrame {
	length := math.Hypot(along[0], along[1])
	way := [2]float64{along[0] / length, along[1] / length}
	frame := rowFrame{origin: corners[0], along: way,
		across: [2]float64{-way[1], way[0]}, alongLow: math.Inf(1),
		alongHigh: math.Inf(-1), acrossLow: math.Inf(1),
		acrossHigh: math.Inf(-1)}
	for _, corner := range corners {
		from := [2]float64{corner[0] - frame.origin[0],
			corner[1] - frame.origin[1]}
		on := from[0]*frame.along[0] + from[1]*frame.along[1]
		off := from[0]*frame.across[0] + from[1]*frame.across[1]
		frame.alongLow, frame.alongHigh = min(frame.alongLow, on),
			max(frame.alongHigh, on)
		frame.acrossLow, frame.acrossHigh = min(frame.acrossLow, off),
			max(frame.acrossHigh, off)
	}
	return frame
}

// spanOf is the first and last number of a step of a length that falls
// within a span.
func spanOf(low, high, step float64) (int, int) {
	return int(math.Ceil(low / step)), int(math.Floor(high / step))
}

// stand is the plant of one place of a row, stood on the ground under it,
// and whether one stands there: none outside the outline, where the crop
// did not come up, or where there is no ground.
func (field Field) stand(ground Ground, eye maths.Vec, frame rowFrame,
	row, place int) (placed, bool) {
	seed, stand := field.seedOf(placeRealm), field.Profile.Stand
	draw := func(which int) float64 {
		return noise.Hash3(seed, int64(row), int64(place), int64(which))
	}
	on := field.Spacing * (float64(place) +
		stand.StrayAlong*(twice*draw(placeAlong)-whole))
	off := field.Rows * (float64(row) +
		stand.StrayAcross*(twice*draw(placeAcross)-whole))
	x := frame.origin[0] + frame.along[0]*on + frame.across[0]*off
	z := frame.origin[1] + frame.along[1]*on + frame.across[1]*off
	if !Inside(field.Corners, x, z) || draw(placeKept) >= stand.Kept {
		return placed{}, false
	}
	point, _, found := ground.Under(x, z)
	if !found {
		return placed{}, false
	}
	key := variantKey{level: field.levelAt(point.Sub(eye).Len()),
		variant: int(draw(placeVariant) * variants)}
	return placed{space: maths.NewSubspace(point, field.turn(frame, draw),
		whole), key: key}, true
}

// turn is how a plant stands: its ranks of leaves square to its row,
// strayed, and leaning a little from straight up.
func (field Field) turn(frame rowFrame,
	draw func(int) float64) maths.Orientation {
	heading := math.Atan2(-frame.across[1], frame.across[0]) +
		field.Profile.Stand.HeadingStray*maths.Degree*
			(twice*draw(placeHeading)-whole)
	leanWay := fullTurn * draw(placeLeanWay)
	axis := maths.V(math.Cos(leanWay), 0, math.Sin(leanWay))
	lean := maths.Rotation(axis,
		field.Profile.Stalk.Lean*maths.Degree*draw(placeLean))
	return lean.Then(maths.Rotation(maths.YAxis, heading))
}

// levelAt is the level a plant is drawn at, by how far from the eye it
// stands.
func (field Field) levelAt(far float64) int {
	switch {
	case far <= field.Near:
		return Demo
	case far <= field.Far:
		return Quick
	}
	return Hull
}

// Inside is whether a place is inside an outline: whether a line from it
// crosses the outline's sides an odd number of times.
func Inside(corners [][2]float64, x, z float64) bool {
	in := false
	for at, one := range corners {
		other := corners[(at+len(corners)-1)%len(corners)]
		if (one[1] > z) != (other[1] > z) &&
			x < (other[0]-one[0])*(z-one[1])/(other[1]-one[1])+one[0] {
			in = !in
		}
	}
	return in
}

// grouped is the stood plants as one group a slot: each plant's mesh of
// that slot, where it has one, placed where the plant stands. Each plant
// is made once, the first time a place asks for it.
func (laid *Laid) grouped(field Field) ([]*shape.MeshGroup, error) {
	meshes := map[variantKey][Slots]*mesh.Mesh{}
	members := make([][]shape.MeshMember, Slots)
	for _, spot := range laid.placed {
		skins, err := laid.meshesOf(field, spot.key, meshes)
		if err != nil {
			return nil, err
		}
		for slot, skin := range skins {
			if skin != nil {
				members[slot] = append(members[slot],
					shape.MeshMember{Mesh: skin, Space: spot.space})
			}
		}
	}
	return groups(members)
}

// meshesOf is one plant's meshes by slot, made and kept the first time
// it is asked for.
func (laid *Laid) meshesOf(field Field, key variantKey,
	meshes map[variantKey][Slots]*mesh.Mesh) ([Slots]*mesh.Mesh, error) {
	if made, known := meshes[key]; known {
		return made, nil
	}
	making := maker{profile: field.Profile, growth: field.Growth,
		detail: details[key.level], seed: field.seedOf(plantRealm)}
	grown := making.plant(key.variant)
	laid.made[key] = grown
	var made [Slots]*mesh.Mesh
	for slot, skin := range grown.skins {
		kept := withArea(skin)
		if len(kept) == 0 {
			continue
		}
		var err error
		if made[slot], err = geometry.FaceMesh(kept, nil); err != nil {
			return made, err
		}
	}
	meshes[key] = made
	return made, nil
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

// withArea is a skin without its faces that have no area: they cover
// nothing, and a mesh refuses them.
func withArea(skin [][3]maths.Vec) [][3]maths.Vec {
	kept := make([][3]maths.Vec, 0, len(skin))
	for _, face := range skin {
		if geometry.HasArea(face) {
			kept = append(kept, face)
		}
	}
	return kept
}
