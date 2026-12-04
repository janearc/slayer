// Package cover lays plants over the ground: a cell to so many square
// metres of an outline, a plant to a cell of one of the cover's kinds, as
// often as each kind takes to the ground there (its slope, how wet it
// lies, how near a cliff's edge, which patch); and stands of plants the
// set places along lines and in clumps. Each plant is a shared mesh.
package cover

//go:generate sh mocks/generate.sh

import (
	"errors"
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
)

// the numbers a cover is laid by
const (
	// MostPlants is the most plants a cover may lay: its outline's cells
	// and its stands' plants. It bounds the cells walked, the rays cast and
	// the members held. Picked: a cell and a half a square metre over the
	// distillery's hill to its cliff, about 670,000, and its hedges, under
	// a million; at 213,000 plants laid its plan drew in 4.3 GB.
	MostPlants = 1000000
	// stray is the most a plant strays from the middle of its cell, either
	// way along each axis, as a share of the cell. Picked, as the strew's.
	stray = 0.45
	// edgeSteps is how many places down the fall line a cliff's edge is
	// looked for. Picked: a quarter of the reach apart.
	edgeSteps = 4
	// patchSamples is how many places across the outline a kind's patches
	// are sampled at to find the level that covers its share. Picked.
	patchSamples = 4096
	// patchOctaves is how many octaves a kind's patches are drawn with.
	// Picked: a patch with ragged edges.
	patchOctaves = 3
	// boundary is how many cells per cell-width of outline a cell meeting
	// the outline's edge is counted, and per corner. Picked: a bound.
	boundary = 4
	// leastLine is the fewest corners a hedge's line has, and leastCorners
	// the fewest an outline has. Defined.
	leastLine    = 2
	leastCorners = 3
)

// the numbers of the arithmetic
const (
	half     = 0.5         // defined: the middle of a span
	fullTurn = 2 * math.Pi // defined: a whole turn, in radians
	sides    = 4           // defined: east, west, north and south
)

// the realms a cover's draws are made in, so its cells', its patches' and
// its stands' draws are not one another's
const (
	cellRealm  = 1       // defined: the outline's cells
	patchRealm = 2       // defined: the first kind's patches
	standRealm = 1 << 16 // defined: past any count of kinds
)

// which draw of a cell or a stand's plant a number is for
const (
	drawAcross  = iota // how far it strays across its cell
	drawAlong          // how far it strays along its cell
	drawKind           // which kind stands there, if any
	drawHeight         // how tall it stands
	drawVariant        // which of its kind's variants it is
	drawTurn           // how far it turns about its up
	drawRadius         // how far from a clump's middle it stands
)

// ErrCover is the refusal of a cover that cannot be laid. A kind or a
// stand that cannot be laid, or a cover past MostPlants, is refused with
// it and says which and why.
var ErrCover = errors.New("cover: a cover needs an outline of three " +
	"corners or more, a density, kinds whose numbers are sound, stands " +
	"of sound lines, spacings and counts, and no more than MostPlants")

// Ground is what a cover grows on, as the camera that draws it sees it. A
// place on it is x east and z south, in metres, and up is y.
type Ground interface {
	// Under is the ground straight under a place: the point on it, its
	// unit normal turned up, and whether there is ground there at all.
	Under(x, z float64) (point, normal maths.Vec, found bool)
	// Share is how much of the ground at a point, facing as normal says,
	// is the surface the cover grows on: nought to one.
	Share(point, normal maths.Vec) float64
	// Seen is whether the camera may see what stands at a place, or what
	// stands there may shade what it sees. It is asked before Under, so
	// it must be cheap and may say yes too often.
	Seen(x, z float64) bool
}

// Cover is plants as a set says them. Lengths are metres, shares nought to
// one, places [x, z], x east and z south.
type Cover struct {
	// Outline is where the kinds grow, and Density how many cells it
	// holds to a square metre, each a plant at most.
	Outline [][2]float64
	Density float64
	// Kinds are the plants that grow in the outline's cells.
	Kinds []Kind
	// Wet is how wet a place lies, and Edge how a cliff's edge is found.
	Wet  Wet
	Edge Edge
	// Near is how far from the eye a kind's plants are drawn from its near
	// looks; past it, from its far ones.
	Near float64
	// Clear are outlines no plant stands in, each its corners round it.
	Clear [][][2]float64
	// Stands are plants the set places along lines and in clumps.
	Stands []Stand
	// Seed is the number every draw is made from.
	Seed uint64
}

// Kind is one plant of a cover, and where it grows.
type Kind struct {
	// Name is what a refusal calls it.
	Name string
	// Share is the share of cells it takes on ground that suits it
	// wholly; where the kinds ask more than every cell, each keeps its
	// share of one.
	Share float64
	// Least and Most bound how tall it stands.
	Least, Most float64
	// SteepUntil is the slope, rise over run, it grows whole to, and
	// SteepNone the slope from which it grows none, eased between.
	SteepUntil, SteepNone float64
	// Dry and Wet are the shares of its cells it keeps on dry ground and
	// on ground wholly wet, eased between by how wet the ground lies.
	Dry, Wet float64
	// AtEdge is the share of its cells it keeps at a cliff's edge, eased
	// up to whole at the edge's reach from it.
	AtEdge float64
	// Patches, where said, keeps it to patches.
	Patches *Patches
}

// Patches is a kind grown in patches about Span metres across, covering
// Share of the outline.
type Patches struct {
	Span, Share float64
}

// Wet is how wet the ground lies: a place lying Depth under the ground
// Around metres from it on four sides is wholly wet, and so is a place on
// a wet line, wet fading to none at its reach.
type Wet struct {
	Around, Depth float64
	Lines         []WetLine
}

// WetLine is ground wet along a line of corners [x, z] or about one
// place, out to Reach metres.
type WetLine struct {
	Line  [][2]float64
	Reach float64
}

// Edge is how a cliff's edge is found: ground steeper than Steep, rise
// over run, within Downhill metres down the fall line of a place.
type Edge struct {
	Downhill, Steep float64
}

// Stand is plants the set places: along a line every Spacing metres, or
// Count of them within Across metres of a place.
type Stand struct {
	// Name is what a refusal calls it.
	Name string
	// Line is a hedge's corners, in order along it, and Spacing how far
	// apart its plants stand.
	Line    [][2]float64
	Spacing float64
	// At is a clump's middle, Across how far from it its plants stand and
	// Count how many.
	At     [2]float64
	Across float64
	Count  int
}

// Look is one plant as made, in its own space: up is y and its foot at
// the origin; for each of its colours its parts, each a shared mesh placed
// in the plant, none where it has none; and each colour's reflectance,
// linear, which its aggregate is worked from.
//
// Height is how tall it stands as made, and Foot how far from its middle
// it roots, so it sinks as far as the ground falls across its foot. A
// plant laid places its parts, never copies them.
type Look struct {
	Parts        [][]shape.MeshMember
	Colours      []maths.Light
	Height, Foot float64
}

// Whole is a look of one mesh a colour, each placed as made, nil where it
// has none, in its colours.
func Whole(meshes []*mesh.Mesh, colours []maths.Light, height,
	foot float64) Look {
	parts := make([][]shape.MeshMember, len(meshes))
	for slot, each := range meshes {
		if each != nil {
			parts[slot] = []shape.MeshMember{{Mesh: each,
				Space: maths.Local()}}
		}
	}
	return Look{Parts: parts, Colours: colours, Height: height, Foot: foot}
}

// Looks are the plants a cover lays as made: for each kind its looks near
// the eye and far from it, and for each stand its looks. A kind's looks
// share their colours, and so do a stand's.
type Looks struct {
	Near, Far [][]Look
	Stands    [][]Look
}

// refusal is why the cover cannot be laid with these looks, or nil.
func (cover Cover) refusal(looks Looks) error {
	if len(cover.Outline) < leastCorners || !(cover.Density > 0) ||
		!(cover.Near >= 0) || !cover.Wet.sound() || !cover.Edge.sound() {
		return ErrCover
	}
	if err := cover.looksFault(looks); err != nil {
		return err
	}
	for _, kind := range cover.Kinds {
		if fault := kind.fault(); fault != "" {
			return fmt.Errorf("%w: the kind %q %s", ErrCover, kind.Name, fault)
		}
	}
	for _, stand := range cover.Stands {
		if fault := stand.fault(); fault != "" {
			return fmt.Errorf("%w: the stand %q %s", ErrCover, stand.Name,
				fault)
		}
	}
	if plants := cover.Plants(); plants > MostPlants {
		return fmt.Errorf("%w: it may lay %.0f plants, past the most, %d",
			ErrCover, plants, MostPlants)
	}
	return nil
}

// looksFault is why the looks do not fit the cover's kinds and stands, or
// nil: a kind or a stand with no look, or a look with no height or not a
// colour to each of its colours' parts.
func (cover Cover) looksFault(looks Looks) error {
	if len(looks.Near) != len(cover.Kinds) ||
		len(looks.Far) != len(cover.Kinds) ||
		len(looks.Stands) != len(cover.Stands) {
		return fmt.Errorf("%w: looks for %d kinds and %d stands, not %d "+
			"and %d", ErrCover, len(looks.Near), len(looks.Stands),
			len(cover.Kinds), len(cover.Stands))
	}
	all := append(append(append([][]Look{}, looks.Near...), looks.Far...),
		looks.Stands...)
	for _, each := range all {
		if len(each) == 0 {
			return fmt.Errorf("%w: a kind or a stand has no look", ErrCover)
		}
		for _, look := range each {
			if !(look.Height > 0) || len(look.Colours) != len(look.Parts) {
				return fmt.Errorf("%w: a look stands no height, or says "+
					"%d colours for %d", ErrCover, len(look.Colours),
					len(look.Parts))
			}
		}
	}
	return nil
}

// sound is whether the wet is: a depth and an around more than none, and
// every line a corner or more with a reach.
func (wet Wet) sound() bool {
	if !(wet.Around > 0) || !(wet.Depth > 0) {
		return false
	}
	for _, line := range wet.Lines {
		if len(line.Line) == 0 || !(line.Reach > 0) {
			return false
		}
	}
	return true
}

// sound is whether the edge is: a downhill and a steep more than none.
func (edge Edge) sound() bool {
	return edge.Downhill > 0 && edge.Steep > 0
}

// fault is why a kind cannot be laid, or nothing.
func (kind Kind) fault() string {
	shares := []float64{kind.Share, kind.Dry, kind.Wet, kind.AtEdge}
	for _, each := range shares {
		if !(each >= 0 && each <= 1) {
			return "has a share past nought to one"
		}
	}
	switch {
	case !(kind.Least > 0) || !(kind.Most >= kind.Least):
		return fmt.Sprintf("stands %g to %g m", kind.Least, kind.Most)
	case !(kind.SteepUntil >= 0) || !(kind.SteepNone > kind.SteepUntil):
		return fmt.Sprintf("grows whole to %g and none from %g",
			kind.SteepUntil, kind.SteepNone)
	case kind.Patches != nil && (!(kind.Patches.Span > 0) ||
		!(kind.Patches.Share > 0 && kind.Patches.Share <= 1)):
		return "has patches of no span or no share"
	}
	return ""
}

// fault is why a stand cannot be laid, or nothing: a hedge of one corner
// or no spacing, or a clump of no plants or no reach.
func (stand Stand) fault() string {
	if len(stand.Line) > 0 {
		if len(stand.Line) < leastLine || !(stand.Spacing > 0) {
			return fmt.Sprintf("is a hedge of %d corners %g m apart",
				len(stand.Line), stand.Spacing)
		}
		return ""
	}
	if stand.Count < 1 || !(stand.Across > 0) {
		return fmt.Sprintf("is a clump of %d plants within %g m",
			stand.Count, stand.Across)
	}
	return ""
}

// Plants is the most plants the cover may lay: its outline's cells, each
// cell inside it or on its edge, and every stand's plants. It is what
// MostPlants bounds, and no eye lays more.
func (cover Cover) Plants() float64 {
	cell := cover.cell()
	total := area(cover.Outline)/(cell*cell) +
		boundary*(perimeter(cover.Outline)/cell+float64(len(cover.Outline)))
	for _, stand := range cover.Stands {
		total += float64(stand.plants())
	}
	return total
}

// plants is how many plants a stand places.
func (stand Stand) plants() int {
	if len(stand.Line) == 0 {
		return stand.Count
	}
	return int(math.Floor(length(stand.Line)/stand.Spacing)) + 1
}

// cell is how wide a cell of the outline is, metres.
func (cover Cover) cell() float64 { return 1 / math.Sqrt(cover.Density) }

// seedOf is the cover's seed for one realm of its draws.
func (cover Cover) seedOf(realm uint64) uint64 {
	return noise.Mix(cover.Seed + realm*noise.Golden)
}

// drawer is the draws of one place in one realm of the cover.
func (cover Cover) drawer(realm uint64, first, second int) func(int) float64 {
	seed := cover.seedOf(realm)
	return func(which int) float64 {
		return noise.Hash3(seed, int64(first), int64(second), int64(which))
	}
}

// area is how much ground an outline holds, square metres.
func area(outline [][2]float64) float64 {
	twice := 0.0
	for at, corner := range outline {
		next := outline[(at+1)%len(outline)]
		twice += corner[0]*next[1] - next[0]*corner[1]
	}
	return math.Abs(twice) * half
}

// perimeter is how long an outline's edge is, round it, metres.
func perimeter(outline [][2]float64) float64 {
	closed := append(append([][2]float64{}, outline...), outline[0])
	return length(closed)
}

// length is how long a line of corners is, along it, metres.
func length(line [][2]float64) float64 {
	total := 0.0
	for at := 1; at < len(line); at++ {
		total += math.Hypot(line[at][0]-line[at-1][0],
			line[at][1]-line[at-1][1])
	}
	return total
}
