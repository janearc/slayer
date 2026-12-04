package seasonal

import (
	"reflect"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// hillRun is how far a hill runs for each metre it rises: the
// distillery's willows stand on ground that falls about one in 2.3
// (measured there, testdata/distillery/distillery.yaml).
const hillRun = 2.3

// hill is ground through a plant's foot rising one in hillRun toward x.
func hill(x, _ float64) float64 { return x / hillRun }

// willowOn is the willow's profile and its scaffold grown on a ground,
// or the test's end.
func willowOn(t *testing.T, ground Ground) (Profile, Plan) {
	t.Helper()
	profile, _ := willowPlan(t)
	plan, err := profile.PlanOn(willowSeed, ground)
	if err != nil {
		t.Fatal(err)
	}
	return profile, plan
}

// lowestOver is the least any point of the shoots stands over the hill
// under it.
func lowestOver(shoots []Attachment) float64 {
	lowest := willowFar
	for _, one := range shoots {
		for _, drawn := range []*mesh.Mesh{one.Wood, one.Green} {
			for _, point := range drawn.Points() {
				at := one.Pose.Out(point)
				lowest = min(lowest, at.Y-hill(at.X, at.Z))
			}
		}
	}
	return lowest
}

// willowFar is further than any part of a willow stands from its foot.
const willowFar = 1000.0

// On a hill, the willow told the ground hangs every shoot to stop its
// clearance over the ground under it, none of it, leaves and all, nearer
// the ground than that less a leaf; and it still hangs a full curtain.
func TestWeepingShootsClearTheGivenGround(t *testing.T) {
	profile, plan := willowOn(t, hill)
	shoots, err := profile.Shoots(plan, "quick")
	if err != nil {
		t.Fatal(err)
	}
	if len(shoots) < profile.Weeping.Shoots*len(plan.tips)/2 {
		t.Errorf("%d shoots hang on the hill", len(shoots))
	}
	least := profile.Weeping.Clearance - profile.LeafLength
	if lowest := lowestOver(shoots); lowest < least {
		t.Errorf("a shoot comes %.2f m over the hill, want %.2f or more",
			lowest, least)
	}
}

// Shoots hung for flat ground go into the hill on its rising side: the
// ground is what keeps them out of it.
func TestShootsHungForFlatGroundGoIntoAHill(t *testing.T) {
	profile, plan := willowOn(t, nil)
	shoots, err := profile.Shoots(plan, "quick")
	if err != nil {
		t.Fatal(err)
	}
	if lowest := lowestOver(shoots); lowest >= 0 {
		t.Errorf("shoots hung for flat ground stay %.2f m over the hill",
			lowest)
	}
}

// On a hill, the willow's buttresses leave its bole inside the bark, over
// the ground, thicker than their ends, and go into the ground under their
// ends by its sink; and each stem's foot stands at or under the lowest
// ground about it.
func TestAButtressedFootFlaresIntoTheGivenGround(t *testing.T) {
	const near = 1e-9
	profile, plan := willowOn(t, hill)
	if len(plan.roots) < profile.Roots.Count.Minimum {
		t.Fatalf("%d buttresses", len(plan.roots))
	}
	sink := plantValue("root-sink")
	for _, root := range plan.roots {
		out := maths.V(root.root.X, 0, root.root.Z).Len()
		if out >= plan.axes[0].radius+profile.StemSpread ||
			root.root.Y <= hill(root.root.X, root.root.Z) ||
			root.tip >= root.radius {
			t.Errorf("a buttress leaves the bole %.2f m out, at %v, %.3f "+
				"to %.3f m thick", out, root.root, root.radius, root.tip)
		}
		under := hill(root.end.X, root.end.Z) - sink
		if root.end.Y > under+near || root.end.Y < under-near {
			t.Errorf("a buttress ends at %.3f m, the ground under it %.3f",
				root.end.Y, under+sink)
		}
	}
	for _, stem := range plan.axes[:profile.Stems] {
		lowest := Ground(hill).lowestAbout(stem.root, stem.radius)
		if stem.root.Y > lowest+near {
			t.Errorf("a stem's foot stands at %.3f m, over the ground's "+
				"lowest %.3f about it", stem.root.Y, lowest)
		}
	}
}

// Buttresses grown for flat ground stand in the air on the falling side
// of a hill: the ground is what puts them into it.
func TestButtressesGrownForFlatGroundFloatOverAHill(t *testing.T) {
	_, plan := willowOn(t, nil)
	floats := false
	for _, root := range plan.roots {
		floats = floats || root.end.Y > hill(root.end.X, root.end.Z)
	}
	if !floats {
		t.Error("no buttress grown for flat ground ends over the hill")
	}
}

// The same seed on the same ground grows the same willow, its wood, its
// roots and its shoots; on flat ground it is the willow Plan grows.
func TestAWillowOnTheGroundIsTheSameFromTheSameSeed(t *testing.T) {
	profile, plan := willowOn(t, hill)
	_, again := willowOn(t, hill)
	if !reflect.DeepEqual(plan.woody(), again.woody()) ||
		!reflect.DeepEqual(plan.tips, again.tips) {
		t.Error("one seed on one hill grew two willows")
	}
	shoots, err := profile.Shoots(plan, "quick")
	if err != nil {
		t.Fatal(err)
	}
	more, err := profile.Shoots(again, "quick")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(shoots, more) {
		t.Error("one seed on one hill hung two curtains")
	}
	_, flatPlan := willowOn(t, nil)
	_, plain := willowPlan(t)
	if !reflect.DeepEqual(flatPlan.woody(), plain.woody()) {
		t.Error("a willow told no ground is not the willow Plan grows")
	}
}
