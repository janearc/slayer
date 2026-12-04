package manufacture

import (
	"math"
	"reflect"
	"testing"

	"github.com/janearc/slayer/maths"
)

// jacarandaSeeds is how many seeds the jacaranda's tests grow it from,
// as many as the basin's extent test measures.
const jacarandaSeeds = 12

// jacarandaStraightest is the least a limb may stand off the line from
// its foot to its end, at its furthest, as a share of that line's length:
// a limb closer to its line than that is straight.
const jacarandaStraightest = .04

// straying is how far a limb's wood stands off the line from its first
// joint to its last, at its furthest, as a share of that line's length.
func straying(wood []woodJoint) float64 {
	from, to := wood[0].centre, wood[len(wood)-1].centre
	run := to.Sub(from)
	furthest := 0.0
	for _, joint := range wood {
		off := joint.centre.Sub(from)
		along := run.Scale(off.Dot(run) / run.Dot(run))
		furthest = math.Max(furthest, off.Sub(along).Len())
	}
	return furthest / run.Len()
}

// pipeTolerance is how far, as a share, the children's summed
// cross-section at a fork may differ from their parent's.
const pipeTolerance = .01

// scaffoldGap is the least height, in metres, between two scaffolds where
// they leave the trunk.
const scaffoldGap = .2

// The jacaranda's trunk carries its scaffolds one above another, from the
// least to the most, no two at one height; every limb but a twig forks in
// two or three, never more, each child within a step of its parent's end
// and thinner than it; at every fork the children's summed cross-section
// is the parent's, within the tolerance; and no limb is straight.
func TestTheJacarandasLimbsForkAndNoneIsStraight(t *testing.T) {
	for number := range uint64(jacarandaSeeds) {
		limbs := jacarandaSkeleton(Sow(number + 1))
		children := map[int][]jacarandaLimb{}
		for _, limb := range limbs[1:] {
			children[limb.parent] = append(children[limb.parent], limb)
		}
		checkScaffolds(t, limbs)
		for index, limb := range limbs {
			checkForking(t, limb, children[index])
			if stray := straying(limb.wood); stray < jacarandaStraightest {
				t.Errorf("seed %d: a limb of order %d strays %.3f of its "+
					"length, straight", number+1, limb.order, stray)
			}
		}
	}
}

// checkScaffolds fails a jacaranda with fewer scaffolds than the least or
// more than the most, or with two that leave the trunk within the gap of
// each other's height, but the two the trunk's top forks into.
func checkScaffolds(t *testing.T, limbs []jacarandaLimb) {
	t.Helper()
	var heights []float64
	for _, limb := range limbs {
		if limb.order == 1 && limbs[limb.parent].order == 0 {
			heights = append(heights, limb.wood[0].centre.Y)
		}
	}
	if len(heights) < jacarandaLeastLimbs || len(heights) > jacarandaMostLimbs {
		t.Errorf("%d scaffold limbs", len(heights))
	}
	paired := 0
	for a := range heights {
		for b := a + 1; b < len(heights); b++ {
			paired += boolCount(math.Abs(heights[a]-heights[b]) < scaffoldGap)
		}
	}
	if paired > 1 {
		t.Errorf("scaffolds leave the trunk at %.2f m, %d pairs together",
			heights, paired)
	}
}

// checkForking fails a twig that forks at all; a limb that forks into
// fewer than two or more than three; a child that starts further from its
// parent's end than the parent's radius, or as thick as the parent there;
// and a fork whose children's cross-sections sum to other than the
// parent's, by the pipe rule, past the tolerance.
func checkForking(t *testing.T, limb jacarandaLimb, forks []jacarandaLimb) {
	t.Helper()
	if limb.order == jacarandaOrders {
		if len(forks) != 0 {
			t.Errorf("a twig forks into %d", len(forks))
		}
		return
	}
	if len(forks) < 2 || len(forks) > 3 {
		t.Errorf("a limb of order %d forks into %d", limb.order, len(forks))
	}
	end := limb.wood[len(limb.wood)-1]
	summed := 0.0
	for _, fork := range forks {
		start := fork.wood[0]
		summed += math.Pow(start.radius, jacarandaPipeExponent)
		if start.centre.Sub(end.centre).Len() > end.radius ||
			start.radius >= end.radius {
			t.Errorf("a limb of order %d forks at %v of radius %.3f, from "+
				"its end %v of %.3f", limb.order, start.centre, start.radius,
				end.centre, end.radius)
		}
	}
	whole := math.Pow(end.radius, jacarandaPipeExponent)
	if math.Abs(summed-whole) > pipeTolerance*whole {
		t.Errorf("a fork's children sum to %.3g of cross-section, their "+
			"parent's is %.3g", summed, whole)
	}
}

// A straight limb strays none from its line, and is caught as straight:
// the measure the forking test holds every limb to can fail.
func TestAStraightLimbIsCaught(t *testing.T) {
	straight := []woodJoint{{maths.V(0, 0, 0), .1}, {maths.V(.5, 1, 0), .1},
		{maths.V(1, 2, 0), .1}}
	if stray := straying(straight); stray >= jacarandaStraightest {
		t.Errorf("a straight limb strays %.3f of its length", stray)
	}
}

// The same seed grows the same jacaranda, limb for limb, and another
// seed another.
func TestTheJacarandaIsTheSameFromTheSameSeed(t *testing.T) {
	first := jacarandaSkeleton(Sow(23))
	if !reflect.DeepEqual(first, jacarandaSkeleton(Sow(23))) {
		t.Error("one seed grew two jacarandas")
	}
	if reflect.DeepEqual(first, jacarandaSkeleton(Sow(24))) {
		t.Error("two seeds grew one jacaranda")
	}
}

// The jacaranda's crown is broad and open: wider than it is tall over
// its fork, reaching three and a half metres out and six up, its leaf
// sprays along every twig and every limb twigs fork from, its panicles at
// and near every twig's end, and everything it makes inside its box.
func TestTheJacarandaHasABroadCrownOfLeavesAndPanicles(t *testing.T) {
	const reach, high = 3.5, 6.0
	row, err := KindNamed("jacaranda")
	if err != nil {
		t.Fatal(err)
	}
	box := floweringBoxes[jacaranda]
	for number := range uint64(jacarandaSeeds) {
		made, err := Make(row, Sow(number+1))
		if err != nil {
			t.Fatal(err)
		}
		if !holds(box, made.Bounds()) {
			t.Errorf("seed %d: the box %v does not hold %v", number+1, box,
				made.Bounds())
		}
		twigs, branches := 0, 0
		for _, limb := range jacarandaSkeleton(Sow(number + 1)) {
			twigs += boolCount(limb.order == jacarandaOrders)
			branches += boolCount(limb.order == jacarandaOrders-1)
		}
		panicles := twigs * (jacarandaPanicles + jacarandaAxillary)
		for role, want := range map[slot]int{flowerLeaf: twigs*
			jacarandaTwigSprays + branches*jacarandaBranchSprays,
			flowerPetal: panicles, flowerStalk: panicles} {
			group := made.groups[role]
			if group == nil || group.MemberCount() != want {
				t.Fatalf("seed %d: slot %d holds %v, want %d", number+1,
					role, group, want)
			}
		}
		widest, highest := crownOf(made)
		if widest < reach || highest < high ||
			2*widest < highest-jacarandaFirstLimb {
			t.Errorf("seed %d: the crown reaches %.1f m out and %.1f m up",
				number+1, widest, highest)
		}
	}
}

// boolCount is one for true and none for false.
func boolCount(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

// crownOf is how far out and how high a jacaranda's leaves and panicles
// stand.
func crownOf(made good) (float64, float64) {
	widest, highest := 0.0, 0.0
	for _, role := range []slot{flowerLeaf, flowerPetal} {
		for _, member := range made.groups[role].Members() {
			at := member.Space.Origin
			widest = math.Max(widest, math.Hypot(at.X, at.Z))
			highest = math.Max(highest, at.Y)
		}
	}
	return widest, highest
}
