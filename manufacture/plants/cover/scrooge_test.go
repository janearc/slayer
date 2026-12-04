package cover

import (
	"fmt"
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/strategies/scrooge"
)

// the numbers the cover's hierarchy is tested by
const (
	// blockedTolerance is how far, as a share, a patch's blocked ground may
	// stray from its plants' drawn, and colourTolerance its mean colour's.
	// Picked: plants overlap a little, and the shadows are sampled on
	// different grids.
	blockedTolerance = 0.15
	colourTolerance  = 0.1
	// detailCell is how wide a cell of the drawn plants' shadow is,
	// metres. Picked: finer than a blade.
	detailCell = 0.005
	// bigCell is a cell wider than any test patch, metres, so a patch's
	// coverage of it says all the ground it blocks. Picked.
	bigCell = 1000
	// wrongBrightness is how much brighter than what is drawn the
	// anti-test's hierarchy is told its colours are. Picked.
	wrongBrightness = 2
	// sharp is a footprint's spread fine enough to open every node, and
	// lightTolerance the share the light may differ by. Picked.
	sharp, lightTolerance = 1e-7, 1e-9
)

// leafOf is the first leaf patch under a node, opened at a footprint.
func leafOf(t *testing.T, node scrooge.Node, at scrooge.Footprint) patch {
	t.Helper()
	made, isPatch := node.(patch)
	if !isPatch {
		t.Fatalf("a %T, not a patch", node)
	}
	if made.side <= leafPatch {
		return made
	}
	for child := range made.Detail(at) {
		return leafOf(t, child, at)
	}
	t.Fatalf("a patch %g m wide opens to nothing", made.side)
	return patch{}
}

// drawnShadow is what a patch's plants block seen from straight above,
// drawn from their near looks where they stand, and its mean colour.
func drawnShadow(tree Hierarchy, leaf patch, looks Looks) (float64,
	maths.Light) {
	box := leaf.Aggregate().Box
	cells := int(math.Ceil(max(box.Max.X-box.Min.X,
		box.Max.Z-box.Min.Z) / detailCell))
	shade := newShadow([2]float64{box.Min.X, box.Min.Z},
		[2]float64{box.Max.X, box.Max.Z}, cells)
	for _, index := range leaf.plants {
		spot := tree.laid.placed[index]
		look := looks.Near[spot.Kind][spot.variant]
		for slot, parts := range look.Parts {
			for _, part := range parts {
				space := part.Space.Within(spot.space)
				eachFace(part.Mesh, func(a, b, c maths.Vec) {
					shade.add(space.Out(a), space.Out(b), space.Out(c),
						look.Colours[slot])
				})
			}
		}
	}
	return shade.result()
}

// aggregateKept is why a patch's aggregate does not keep what its plants
// drawn block and their colour, or nil.
func aggregateKept(leaf patch, blocked float64, albedo maths.Light) error {
	said := leaf.Coverage(bigCell) * bigCell * bigCell
	if math.Abs(said-blocked) > blockedTolerance*blocked {
		return fmt.Errorf("the patch says it blocks %g m2, its plants "+
			"drawn block %g", said, blocked)
	}
	mean := leaf.Aggregate().Albedo
	for at, pair := range [][2]float64{{mean.R, albedo.R},
		{mean.G, albedo.G}, {mean.B, albedo.B}} {
		if math.Abs(pair[0]-pair[1]) > colourTolerance*pair[1] {
			return fmt.Errorf("the patch's colour %v strays from its "+
				"plants' drawn %v in channel %d", mean, albedo, at)
		}
	}
	return nil
}

// treeOf lays the test cover on level ground and is its hierarchy, its
// aggregates worked from looks of the colours given.
func treeOf(t *testing.T, colours []maths.Light) (Hierarchy, Looks) {
	t.Helper()
	cover := testCover()
	looks := testLooks(t, cover)
	laid, err := Place(cover, looks, groundOf(t, flat),
		maths.V(0, eyeHeight, 0))
	if err != nil {
		t.Fatalf("Place: %v", err)
	}
	told := testLooks(t, cover)
	for kind := range told.Near {
		for variant := range told.Near[kind] {
			told.Near[kind][variant].Colours = colours
		}
	}
	return NewHierarchy(&laid, told), looks
}

// TestPatchKeepsItsPlantsLook opens the test cover's hierarchy to a leaf
// patch: its aggregate blocks as much ground as its plants drawn, in
// their mean colour, within the tolerances; and every layer opened keeps
// scrooge's contract.
func TestPatchKeepsItsPlantsLook(t *testing.T) {
	tree, looks := treeOf(t, testColours(1))
	at := scrooge.Footprint{From: maths.V(0, eyeHeight, 0), Spread: sharp}
	if err := scrooge.Frugal(tree.Top(), at, lightTolerance); err != nil {
		t.Fatalf("the top patch: %v", err)
	}
	leaf := leafOf(t, tree.Top(), at)
	if len(leaf.plants) < fewest/2 {
		t.Fatalf("the leaf patch holds %d plants", len(leaf.plants))
	}
	blocked, albedo := drawnShadow(tree, leaf, looks)
	if err := aggregateKept(leaf, blocked, albedo); err != nil {
		t.Fatal(err)
	}
}

// TestPatchOfWrongColoursCaught works a hierarchy's aggregates from
// colours twice what its plants are drawn in: the check finds it.
func TestPatchOfWrongColoursCaught(t *testing.T) {
	tree, looks := treeOf(t, testColours(wrongBrightness))
	at := scrooge.Footprint{From: maths.V(0, eyeHeight, 0), Spread: sharp}
	leaf := leafOf(t, tree.Top(), at)
	blocked, albedo := drawnShadow(tree, leaf, looks)
	if aggregateKept(leaf, blocked, albedo) == nil {
		t.Fatal("a patch whose colours are twice its plants' passed")
	}
}
