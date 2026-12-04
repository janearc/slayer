package seasonal

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// Forking is how a tree's branches divide, an optional block of a
// profile: the pipe rule's exponent, by which its children's radii, each
// raised to it, sum to their parent's at its tip, so no fork is a waist;
// and the stagger, the share of its parent's length back from its end
// over which the children after the first leave it, not from one knot.
//
// Its arching is the share each branch of the last order bends down from
// its way, less for the orders before, so the limbs arch over.
//
// A row without one forks as it always did: every child from its parent's
// end, its radius by the radius power. The pipe rule's exponent runs from
// 2, Leonardo's rule of areas, to 3, as measured trees do (recalled, not
// read: en.wikipedia.org/wiki/Pipe_model_theory).
type Forking struct {
	Exponent float64
	Stagger  float64
	Arching  float64
}

// The least and the most a pipe rule's exponent may be.
const (
	leastPipeExponent = 2
	mostPipeExponent  = 3
)

// validForking refuses a forking block that cannot divide: an exponent
// outside the pipe rule's range, or of no number; a stagger or an arching
// less than none or past the most. A profile without one is valid.
func (profile Profile) validForking() error {
	forking := profile.Forking
	if forking == nil {
		return nil
	}
	switch {
	case !(forking.Exponent >= leastPipeExponent &&
		forking.Exponent <= mostPipeExponent):
		return fmt.Errorf("manufacture: the pipe rule of %s takes an "+
			"exponent from %d to %d, not %g", profile.Kind, leastPipeExponent,
			mostPipeExponent, forking.Exponent)
	case !(forking.Stagger >= spaceZero &&
		forking.Stagger <= profile.value("most-stagger")) ||
		!(forking.Arching >= spaceZero &&
			forking.Arching <= profile.value("most-arching")):
		return fmt.Errorf("manufacture: invalid forking for %s", profile.Kind)
	}
	return nil
}

// childRadius is a child's radius at its foot: by the pipe rule from its
// parent's tip where the profile forks so, and else by the radius power
// from its parent's foot, as it always was.
func (profile Profile) childRadius(parent plantAxis, length float64) float64 {
	if profile.Forking == nil {
		run := parent.end.Sub(parent.root).Len()
		return parent.radius * math.Pow(length/run, profile.RadiusPower)
	}
	return parent.tip * math.Pow(float64(profile.Children),
		-spaceOne/profile.Forking.Exponent)
}

// forkPoint is where a child leaves its parent: the first at its end, and
// where the profile staggers its forks, each after it further back along
// the parent by its share of the stagger.
func (profile Profile) forkPoint(parent plantAxis, child int) maths.Vec {
	if profile.Forking == nil || child == spaceZero {
		return parent.end
	}
	back := profile.Forking.Stagger * float64(child) /
		float64(profile.Children)
	return parent.end.Sub(parent.end.Sub(parent.root).Scale(back))
}

// arched is a child's way bent down by its order's share of the profile's
// arching, so each order arches further over than the one before.
func (profile Profile) arched(direction maths.Vec, order int) maths.Vec {
	if profile.Forking == nil || profile.Forking.Arching == spaceZero {
		return direction
	}
	bend := profile.Forking.Arching * float64(order) /
		float64(profile.Orders)
	return direction.Sub(maths.YAxis.Scale(bend)).Unit()
}
