package seasonal

import (
	"math"
	"testing"
)

// pipeTolerance is how far, as a share, the children's summed
// cross-section at a fork may differ from their parent's at its tip.
const pipeTolerance = .01

// staggerGap is the least distance, in metres, between two children's
// fork points on their parent.
const staggerGap = .1

// forkOf is the children a profile grows from a parent, one of each.
func forkOf(t *testing.T, profile Profile, parent plantAxis) []plantAxis {
	t.Helper()
	children := make([]plantAxis, profile.Children)
	for child := range children {
		grown, err := profile.child(parent, spaceZero, child,
			profile.Scale.Minimum)
		if err != nil {
			t.Fatal(err)
		}
		children[child] = grown
	}
	return children
}

// summedPipe is how a fork's children's cross-sections, by the pipe rule's
// exponent, compare with their parent's at its tip: their sum over its.
func summedPipe(parent plantAxis, children []plantAxis,
	exponent float64) float64 {
	summed := 0.0
	for _, child := range children {
		summed += math.Pow(child.radius, exponent)
	}
	return summed / math.Pow(parent.tip, exponent)
}

// The willow's forks, order by order from a stem to its twigs, are of no
// more than three children; their cross-sections sum to their parent's at
// its tip by the pipe rule, within the tolerance, so no fork is a waist;
// and they leave their parent at points apart, not from one knot.
func TestTheWillowForksByThePipeRuleAndStaggered(t *testing.T) {
	profile, plan := willowPlan(t)
	parent := plan.axes[spaceZero]
	for order := range profile.Orders {
		children := forkOf(t, profile, parent)
		if len(children) > 3 {
			t.Fatalf("order %d forks into %d", order, len(children))
		}
		if ratio := summedPipe(parent, children,
			profile.Forking.Exponent); math.Abs(ratio-1) > pipeTolerance {
			t.Errorf("order %d's children sum to %.3f of their parent's "+
				"cross-section", order, ratio)
		}
		for a := range children {
			for b := a + 1; b < len(children); b++ {
				apart := profile.forkPoint(parent, a).Sub(
					profile.forkPoint(parent, b)).Len()
				if apart < staggerGap {
					t.Errorf("order %d's children %d and %d leave %.3f m "+
						"apart", order, a, b, apart)
				}
			}
		}
		parent = children[spaceOne]
	}
}

// Without its forking block the willow's children all leave one point,
// and sum to far more than their parent's tip: a knot and a waist, what
// the pipe rule and the stagger are for.
func TestAWillowForkingAsItWasIsAKnotAndAWaist(t *testing.T) {
	profile, plan := willowPlan(t)
	exponent := profile.Forking.Exponent
	profile.Forking = nil
	parent := plan.axes[spaceZero]
	children := forkOf(t, profile, parent)
	if ratio := summedPipe(parent, children, exponent); ratio <
		spaceOne+pipeTolerance {
		t.Errorf("the old fork's children sum to %.3f of their parent's",
			ratio)
	}
	if profile.forkPoint(parent, spaceOne) != profile.forkPoint(parent,
		spaceZero) {
		t.Error("the old fork's children leave at two points")
	}
}

// hemsOf is each tip's clump's hem: the lowest any of its shoots hangs.
func hemsOf(t *testing.T, profile Profile, plan Plan) []float64 {
	t.Helper()
	var hems []float64
	for _, index := range plan.tips {
		clump, err := profile.clumpAt(plan.axes[index], "quick", flat)
		if err != nil {
			t.Fatal(err)
		}
		if len(clump) == spaceZero {
			continue
		}
		hem := willowFar
		for _, one := range clump {
			hem = min(hem, placedBox(one).Min.Y)
		}
		hems = append(hems, hem)
	}
	return hems
}

// raggedness is how far apart the highest and the lowest hems are.
func raggedness(hems []float64) float64 {
	highest, lowest := -willowFar, willowFar
	for _, hem := range hems {
		highest, lowest = max(highest, hem), min(lowest, hem)
	}
	return highest - lowest
}

// The hem's measures, in metres: how near its clearance the lowest clump
// sweeps at the most, how far over it the highest stops at the least, and
// how much more ragged the clumped hem is than the even one.
const (
	hemSweep   = 1.5
	hemHigh    = 4.0
	hemRagged  = 1.0
	evenClumps = 1.0
)

// The willow's shoots hang in clumps, one to a tip, each hanging its own
// share of the drop under it: some clumps sweep near the ground and others
// stop high, a ragged hem, not a clean one.
func TestWillowShootsHangInRaggedClumps(t *testing.T) {
	profile, plan := willowPlan(t)
	hems := hemsOf(t, profile, plan)
	clear := profile.Weeping.Clearance
	lowest, highest := willowFar, -willowFar
	for _, hem := range hems {
		lowest, highest = min(lowest, hem), max(highest, hem)
	}
	if lowest > clear+hemSweep || highest < clear+hemHigh {
		t.Errorf("the clumps' hems run from %.2f to %.2f m", lowest, highest)
	}
	even := profile
	policy := *profile.policy
	policy.Value = func(name string) float64 {
		if name == "shoot-clump-least" {
			return evenClumps
		}
		return plantValue(name)
	}
	even.policy = &policy
	if ragged, flatHem := raggedness(hems), raggedness(hemsOf(t, even,
		plan)); ragged < flatHem+hemRagged {
		t.Errorf("the clumped hem is %.2f m ragged, the even one %.2f",
			ragged, flatHem)
	}
}
