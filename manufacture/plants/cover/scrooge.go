package cover

import (
	"iter"
	"math"
	"sync"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/strategies/scrooge"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
)

// A laid cover as scrooge asks it: a patch of the ground is a node, its
// aggregate the box its plants fill, the mean colour of what they block
// seen from straight above, and how wide its next layer's parts are; a
// patch halves into quarters until it is leafPatch wide, then gives its
// plants. A plant opened is drawn from its near look, blade by blade; a
// plant, or a patch, taken as its aggregate is drawn from its far look.

// the numbers the cover's hierarchy is cut by
const (
	// leafPatch is how wide, metres, a patch is that gives its plants and
	// not smaller patches. Picked: a few dozen plants at a cell a square
	// metre.
	leafPatch = 8
	// plantGrain is how wide a plant's next layer, its blades and shoots,
	// is, as a share of its height. Picked: a blade's bend.
	plantGrain = 0.1
	// shadowCells is how many cells a side a look's shadow straight down is
	// sampled at. Picked: a few millimetres across a clump, as fine as its
	// blades, and two centimetres across a hedge's shrub.
	shadowCells = 128
)

// measure is a look as an aggregate takes it: its box as made, how much
// ground it blocks seen from straight above, square metres, and the mean
// colour of what blocks it.
type measure struct {
	box     maths.Box
	blocked float64
	albedo  maths.Light
}

// Hierarchy is a laid cover as scrooge asks it. Each look is measured
// once, the first time a node asks for it.
type Hierarchy struct {
	laid     *Laid
	looks    Looks
	measured *sync.Map
}

// lookKey names one look: a kind's near look or a stand's, and which.
type lookKey struct {
	kind, stand, variant int
}

// patch is a square of the ground, x and z from low to low plus side, and
// the plants laid in it.
type patch struct {
	tree   Hierarchy
	low    [2]float64
	side   float64
	plants []int
}

// plantNode is one plant laid, as scrooge asks it.
type plantNode struct {
	tree  Hierarchy
	index int
}

// NewHierarchy is a laid cover as scrooge asks it, its looks the ones it
// was laid with.
func NewHierarchy(laid *Laid, looks Looks) Hierarchy {
	return Hierarchy{laid: laid, looks: looks, measured: &sync.Map{}}
}

// Top is the hierarchy's top node: one patch over every plant laid, as
// wide as leafPatch doubled until it holds them.
func (tree Hierarchy) Top() scrooge.Node {
	low := [2]float64{math.Inf(1), math.Inf(1)}
	high := [2]float64{math.Inf(-1), math.Inf(-1)}
	all := make([]int, len(tree.laid.placed))
	for index, spot := range tree.laid.placed {
		all[index] = index
		low = [2]float64{min(low[0], spot.At.X), min(low[1], spot.At.Z)}
		high = [2]float64{max(high[0], spot.At.X), max(high[1], spot.At.Z)}
	}
	side := float64(leafPatch)
	for side < high[0]-low[0] || side < high[1]-low[1] {
		side *= 2
	}
	return patch{tree: tree, low: low, side: side, plants: all}
}

// Choose draws each kind's plant from its near look where scrooge opens
// it at a footprint, and from its far look where scrooge takes it, or a
// patch it is in, as its aggregate; a stand's plant keeps its one look.
// It says how many plants it opened.
func (tree Hierarchy) Choose(at scrooge.Footprint) int {
	opened := 0
	tree.choose(tree.Top(), at, &opened)
	return opened
}

// choose is Choose over one node and everything under it.
func (tree Hierarchy) choose(node scrooge.Node, at scrooge.Footprint,
	opened *int) {
	switch made := node.(type) {
	case patch:
		if scrooge.Resolve(made, at) != scrooge.Open {
			for _, index := range made.plants {
				tree.laid.placed[index].Far = true
			}
			return
		}
		for child := range made.Detail(at) {
			tree.choose(child, at, opened)
		}
	case plantNode:
		far := scrooge.Resolve(made, at) != scrooge.Open
		tree.laid.placed[made.index].Far = far
		if !far {
			*opened++
		}
	}
}

// PatchWidth is how wide, metres, the hierarchy's leaf patches are.
const PatchWidth = leafPatch

// Patches is the leaf patches the cover's plants fall in, leafPatch wide
// on a grid from nought, as scrooge would take them: how many hold a
// plant, the mean share of its ground a patch's plants block and their
// mean colour over all of them, weighted by what they block, and the
// share the fullest patch blocks.
func (tree Hierarchy) Patches() (int, float64, maths.Light, float64) {
	held := map[[2]int][]int{}
	for index, spot := range tree.laid.placed {
		key := [2]int{int(math.Floor(spot.At.X / leafPatch)),
			int(math.Floor(spot.At.Z / leafPatch))}
		held[key] = append(held[key], index)
	}
	total, fullest, blocked, albedo := 0.0, 0.0, 0.0, maths.Light{}
	for key, plants := range held {
		leaf := patch{tree: tree, side: leafPatch, plants: plants,
			low: [2]float64{float64(key[0]) * leafPatch,
				float64(key[1]) * leafPatch}}
		_, each, colour := leaf.sum()
		share := leaf.Coverage(leafPatch)
		total, fullest = total+share, max(fullest, share)
		blocked, albedo = blocked+each, albedo.Add(colour)
	}
	if len(held) == 0 || !(blocked > 0) {
		return len(held), 0, maths.Light{}, 0
	}
	return len(held), total / float64(len(held)), albedo.Scale(1 / blocked),
		fullest
}

// Aggregate is the patch's plants together: the box they fill, the mean
// colour of what they block, weighted by how much each blocks, and how
// wide its quarters, or at a leaf its largest plant, are.
func (made patch) Aggregate() scrooge.Aggregate {
	box, blocked, albedo := made.sum()
	grain := made.side * half * math.Sqrt2
	if made.side <= leafPatch {
		grain = 0
		for _, index := range made.plants {
			grain = max(grain, plantNode{made.tree, index}.Aggregate().Size())
		}
	}
	if blocked > 0 {
		albedo = albedo.Scale(1 / blocked)
	}
	return scrooge.Aggregate{Box: box, Albedo: albedo, Grain: grain}
}

// sum is the box the patch's plants fill, how much they block together,
// square metres, and their colours summed weighted by it.
func (made patch) sum() (maths.Box, float64, maths.Light) {
	box := maths.EmptyBounds()
	blocked, albedo := 0.0, maths.Light{}
	for _, index := range made.plants {
		plant := plantNode{made.tree, index}
		each, area := plant.placed()
		box = enclosing(box, each.box)
		blocked += area
		albedo = albedo.Add(each.albedo.Scale(area))
	}
	return box, blocked, albedo
}

// Coverage is how much of a cell the patch's plants block: their blocked
// ground over the cell's, or over the patch's where the cell is narrower.
// One plant stands to a cell of the cover, so they overlap little.
func (made patch) Coverage(cell float64) float64 {
	_, blocked, _ := made.sum()
	across := max(cell, made.side)
	return min(1, blocked/(across*across))
}

// Detail is the patch's quarters, or at a leaf its plants, where scrooge
// opens it at the footprint; none where it does not.
func (made patch) Detail(at scrooge.Footprint) iter.Seq[scrooge.Node] {
	return func(yield func(scrooge.Node) bool) {
		if scrooge.Resolve(made, at) != scrooge.Open {
			return
		}
		if made.side <= leafPatch {
			for _, index := range made.plants {
				if !yield(plantNode{made.tree, index}) {
					return
				}
			}
			return
		}
		for _, quarter := range made.quarters() {
			if len(quarter.plants) > 0 && !yield(quarter) {
				return
			}
		}
	}
}

// quarters is the patch's four quarters, each with its plants.
func (made patch) quarters() [4]patch {
	width := made.side * half
	var made4 [4]patch
	for at := range made4 {
		low := [2]float64{made.low[0] + width*float64(at%2),
			made.low[1] + width*float64(at/2)}
		made4[at] = patch{tree: made.tree, low: low, side: width}
	}
	for _, index := range made.plants {
		spot := made.tree.laid.placed[index]
		east := min(int((spot.At.X-made.low[0])/width), 1)
		south := min(int((spot.At.Z-made.low[1])/width), 1)
		at := max(east, 0) + 2*max(south, 0)
		made4[at].plants = append(made4[at].plants, index)
	}
	return made4
}

// Aggregate is the plant's box where it stands, the mean colour of what
// it blocks, and how wide its blades and shoots are.
func (plant plantNode) Aggregate() scrooge.Aggregate {
	each, _ := plant.placed()
	tall := plant.tree.laid.placed[plant.index].Height
	return scrooge.Aggregate{Box: each.box, Albedo: each.albedo,
		Grain: plantGrain * tall}
}

// Coverage is how much of a cell the plant blocks: its blocked ground
// over the cell's, or over its own box's where the cell is narrower.
func (plant plantNode) Coverage(cell float64) float64 {
	each, blocked := plant.placed()
	span := each.box.Max.Sub(each.box.Min)
	return min(1, blocked/max(cell*cell, span.X*span.Z))
}

// Detail is nothing: a plant's blades are its near look's, made with it,
// and scrooge opening it draws them.
func (plant plantNode) Detail(scrooge.Footprint) iter.Seq[scrooge.Node] {
	return func(func(scrooge.Node) bool) {}
}

// placed is the plant's look's measure where it stands: its box placed,
// and how much ground it blocks there, scaled.
func (plant plantNode) placed() (measure, float64) {
	spot := plant.tree.laid.placed[plant.index]
	look, key := plant.tree.lookOf(spot)
	made := plant.tree.measureOf(key, look)
	scale := spot.space.Scale
	if scale == 0 {
		scale = 1
	}
	box := placedBox(made.box, spot.space)
	return measure{box: box, blocked: made.blocked * scale * scale,
		albedo: made.albedo}, made.blocked * scale * scale
}

// lookOf is the look a plant's aggregate is worked from, its near look's
// for a kind's, and its key.
func (tree Hierarchy) lookOf(spot placed) (Look, lookKey) {
	if spot.Kind == noKind {
		return tree.looks.Stands[spot.Stand][spot.variant],
			lookKey{kind: noKind, stand: spot.Stand, variant: spot.variant}
	}
	return tree.looks.Near[spot.Kind][spot.variant],
		lookKey{kind: spot.Kind, stand: noStand, variant: spot.variant}
}

// measureOf is a look's measure, worked the first time it is asked.
func (tree Hierarchy) measureOf(key lookKey, look Look) measure {
	if made, known := tree.measured.Load(key); known {
		return made.(measure)
	}
	made := measured(look)
	tree.measured.Store(key, made)
	return made
}

// measured is a look's box, and its shadow straight down.
func measured(look Look) measure {
	box := lookBox(look)
	shade := newShadow([2]float64{box.Min.X, box.Min.Z},
		[2]float64{box.Max.X, box.Max.Z}, shadowCells)
	for slot, parts := range look.Parts {
		for _, part := range parts {
			eachFace(part.Mesh, func(a, b, c maths.Vec) {
				shade.add(part.Space.Out(a), part.Space.Out(b),
					part.Space.Out(c), look.Colours[slot])
			})
		}
	}
	blocked, albedo := shade.result()
	return measure{box: box, blocked: blocked, albedo: albedo}
}

// lookBox is the box a look's parts fill, as made.
func lookBox(look Look) maths.Box {
	box := maths.EmptyBounds()
	for _, parts := range look.Parts {
		for _, part := range parts {
			box = enclosing(box, placedBox(part.Mesh.Bounds(), part.Space))
		}
	}
	return box
}

// placedBox is the box that holds a box placed in a space.
func placedBox(box maths.Box, space maths.Subspace) maths.Box {
	first := space.Out(box.Min)
	made := maths.Box{Min: first, Max: first}
	for corner := range 8 {
		at := maths.V(pickOf(corner, 1, box.Min.X, box.Max.X),
			pickOf(corner, 2, box.Min.Y, box.Max.Y),
			pickOf(corner, 4, box.Min.Z, box.Max.Z))
		point := space.Out(at)
		made = enclosing(made, maths.Box{Min: point, Max: point})
	}
	return made
}

// pickOf is the high or low end of a span, as a bit of a corner's number
// says.
func pickOf(corner, bit int, low, high float64) float64 {
	if corner&bit != 0 {
		return high
	}
	return low
}

// enclosing is the box that holds both.
func enclosing(one, other maths.Box) maths.Box {
	return maths.Box{Min: maths.V(min(one.Min.X, other.Min.X),
		min(one.Min.Y, other.Min.Y), min(one.Min.Z, other.Min.Z)),
		Max: maths.V(max(one.Max.X, other.Max.X),
			max(one.Max.Y, other.Max.Y), max(one.Max.Z, other.Max.Z))}
}

// eachFace visits a mesh's faces, corners in its own space.
func eachFace(solid shape.Shape, visit func(a, b, c maths.Vec)) {
	switch made := solid.(type) {
	case *mesh.Mesh:
		for face := range made.FaceCount() {
			visit(made.Corners(face))
		}
	case *shape.Mesh:
		for _, face := range made.Faces {
			visit(made.Vertices[face[0]], made.Vertices[face[1]],
				made.Vertices[face[2]])
		}
	}
}

// shadow is what faces block seen from straight above, sampled at the
// middles of a grid's cells over a span of x and z: the highest face over
// each cell, and its colour.
type shadow struct {
	low, cell [2]float64
	cells     int
	top       []float64
	colour    []maths.Light
}

// newShadow is an empty shadow over a span, so many cells a side.
func newShadow(low, high [2]float64, cells int) *shadow {
	made := &shadow{low: low, cells: cells,
		cell: [2]float64{max(high[0]-low[0], 0) / float64(cells),
			max(high[1]-low[1], 0) / float64(cells)},
		top:    make([]float64, cells*cells),
		colour: make([]maths.Light, cells*cells)}
	for at := range made.top {
		made.top[at] = math.Inf(-1)
	}
	return made
}

// add lays one face of a colour on the shadow: each cell whose middle it
// covers, seen from above, takes its colour where it is the highest yet.
func (made *shadow) add(a, b, c maths.Vec, colour maths.Light) {
	if !(made.cell[0] > 0) || !(made.cell[1] > 0) {
		return
	}
	area := (b.X-a.X)*(c.Z-a.Z) - (c.X-a.X)*(b.Z-a.Z)
	if area == 0 {
		return
	}
	first, last := made.span(0, min(a.X, b.X, c.X), max(a.X, b.X, c.X))
	top, bottom := made.span(1, min(a.Z, b.Z, c.Z), max(a.Z, b.Z, c.Z))
	for column := first; column <= last; column++ {
		for row := top; row <= bottom; row++ {
			x := made.low[0] + (float64(column)+half)*made.cell[0]
			z := made.low[1] + (float64(row)+half)*made.cell[1]
			u := ((b.X-x)*(c.Z-z) - (c.X-x)*(b.Z-z)) / area
			v := ((c.X-x)*(a.Z-z) - (a.X-x)*(c.Z-z)) / area
			w := 1 - u - v
			if u < 0 || v < 0 || w < 0 {
				continue
			}
			y, at := u*a.Y+v*b.Y+w*c.Y, row*made.cells+column
			if y > made.top[at] {
				made.top[at], made.colour[at] = y, colour
			}
		}
	}
}

// span is the first and last cell along an axis whose middles may lie
// between two places, held to the grid.
func (made *shadow) span(axis int, low, high float64) (int, int) {
	first := int(math.Ceil((low-made.low[axis])/made.cell[axis] - half))
	last := int(math.Floor((high-made.low[axis])/made.cell[axis] - half))
	return max(first, 0), min(last, made.cells-1)
}

// result is how much ground the shadow blocks, square metres, and the
// mean colour over what it blocks.
func (made *shadow) result() (float64, maths.Light) {
	covered, sum := 0, maths.Light{}
	for at, height := range made.top {
		if !math.IsInf(height, -1) {
			covered++
			sum = sum.Add(made.colour[at])
		}
	}
	if covered == 0 {
		return 0, maths.Light{}
	}
	return float64(covered) * made.cell[0] * made.cell[1],
		sum.Scale(1 / float64(covered))
}
