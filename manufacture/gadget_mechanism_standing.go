package manufacture

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"

	"github.com/janearc/slayer/maths"
)

// A part of an assembly may vary and may settle.
//
// It varies by a seed: each copy of it, each where its path is, turns,
// leans, swings and grows by its own draw of the seed, within the bounds
// the part says, about its own origin, so a row of copies is not a row of
// clones. The same seed and path vary alike every time.
//
// It settles onto the assembly under it: each copy is moved along the
// assembly's up until its origin rests on the top of the highest box made
// before it in the assembly that lies under its origin within reach above
// and below, as a bag stood on a step rests on the tread. A copy with no
// box under it within reach is refused, and so is one that moves.

// mechanismVary is how far a part's copies vary from one another: a turn
// about their up, either way; a lean from upright, a swing about their
// own x, and a share of their size either way; and the seed they draw by.
type mechanismVary struct {
	Seed     uint64  `yaml:"seed"`
	TurnDeg  float64 `yaml:"turn-deg,omitempty"`
	LeanDeg  float64 `yaml:"lean-deg,omitempty"`
	SwingDeg float64 `yaml:"swing-deg,omitempty"`
	Size     float64 `yaml:"size,omitempty"`
}

// mechanismSettle is how far above and below its origin, in metres, a
// part's copy looks for the box it settles on.
type mechanismSettle struct {
	Reach float64 `yaml:"reach"`
}

const (
	// mostTurn is the most a copy may turn either way, in degrees: half
	// a turn, which is every way.
	mostTurn = 180
	// mostLean is the most a copy may lean or swing, in degrees: on its
	// side.
	mostLean = 90
	// mostSize is the most share of its size a copy may grow or shrink
	// by: half, so none shrinks to nothing.
	mostSize = .5
	// mostReach is the farthest a copy may look for a box to settle on,
	// in metres: picked, a storey.
	mostReach = 10
)

// the draws a copy makes of its seed, one for each way it varies.
const (
	turnDraw = iota
	leanDraw
	leanWayDraw
	swingDraw
	growDraw
)

// errMovingSettle is why a settling part on a joint is refused: it is
// settled once, where it stands at rest.
var errMovingSettle = errors.New("a settled part cannot move: it is on " +
	"a joint or under one")

// checkStanding is why a node's variation or settling cannot be, or
// nothing.
func (node mechanismNode) checkStanding() error {
	if vary := node.Vary; vary != nil && !(vary.TurnDeg >= 0 &&
		vary.TurnDeg <= mostTurn && vary.LeanDeg >= 0 &&
		vary.LeanDeg <= mostLean && vary.SwingDeg >= 0 &&
		vary.SwingDeg <= mostLean && vary.Size >= 0 &&
		vary.Size <= mostSize) {
		return fmt.Errorf("a part varies by a turn to %d degrees, a lean "+
			"and a swing to %d, and a size share to %g", mostTurn,
			mostLean, mostSize)
	}
	if settle := node.Settle; settle != nil && !(settle.Reach > 0 &&
		settle.Reach <= mostReach) {
		return fmt.Errorf("a part settles within a reach above 0 and at "+
			"most %d m", mostReach)
	}
	return nil
}

// varied is a copy's place in its parent, varied by its own draws of the
// seed about its own origin: turned about its up, leaned toward a drawn
// way, swung about its x so its foot goes out along its z, and grown. A
// part that does not vary stands where it was put.
func (vary *mechanismVary) varied(trans maths.Subspace,
	path string) maths.Subspace {
	if vary == nil {
		return trans
	}
	drawn := vary.Seed ^ pathNumber(path)
	turn := across(drawn, turnDraw, 0, 0) * vary.TurnDeg
	lean := unit(drawn, leanDraw, 0, 0) * vary.LeanDeg
	way := unit(drawn, leanWayDraw, 0, 0) * fullTurn
	swing := unit(drawn, swingDraw, 0, 0) * vary.SwingDeg
	size := 1 + across(drawn, growDraw, 0, 0)*vary.Size
	leaning := maths.V(math.Cos(way), 0, math.Sin(way))
	turned := maths.Rotation(maths.YAxis, turn*maths.Degree).
		Then(maths.Rotation(leaning, lean*maths.Degree)).
		Then(maths.Rotation(maths.XAxis, -swing*maths.Degree))
	return maths.NewSubspace(maths.Vec{}, turned, size).Within(trans)
}

// pathNumber is a copy's path as a number to stir into a seed.
func pathNumber(path string) uint64 {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(path))
	return hash.Sum64()
}

// settled is a copy's place in its parent moved along the assembly's up
// so its origin rests on the highest box top under it within reach, of
// the parts made so far; or why there is none.
func (build *mechanismMaker) settled(settle mechanismSettle,
	frames []mechanismFrame, frame mechanismFrame) (maths.Subspace, error) {
	parent := maths.Local()
	if len(frames) > 0 {
		parent = mechanismMotion(frames).At(0)
	}
	origin := parent.Out(frame.trans.Origin)
	start := origin.Add(maths.Up.Scale(settle.Reach))
	nearest, found := 0.0, false
	for _, part := range build.parts {
		if part.solid.Kind != "box" || part.animated {
			continue
		}
		if along, meets := part.topUnder(start, 2*settle.Reach); meets &&
			(!found || along < nearest) {
			nearest, found = along, true
		}
	}
	if !found {
		return maths.Subspace{}, fmt.Errorf("nothing to settle on "+
			"within %g m over or under it", settle.Reach)
	}
	rest := start.Sub(maths.Up.Scale(nearest))
	moved := frame.trans
	moved.Origin = moved.Origin.Add(parent.In(rest).Sub(parent.In(origin)))
	return moved, nil
}

// topUnder is how far down from a point, within far, a box part's top is
// met going straight down the assembly's up, and whether it is: a box
// the point stands inside is not under it.
func (part mechanismPart) topUnder(from maths.Vec,
	far float64) (float64, bool) {
	rest := part.motion.At(0)
	at := rest.In(from)
	way := rest.In(from.Sub(maths.Up)).Sub(at)
	half := mechanismVec(part.solid.Size).Scale(midway)
	enter, leave := math.Inf(-1), math.Inf(1)
	for _, axis := range [...]struct{ at, way, half float64 }{
		{at.X, way.X, half.X}, {at.Y, way.Y, half.Y}, {at.Z, way.Z, half.Z},
	} {
		if axis.way == 0 {
			if math.Abs(axis.at) > axis.half {
				return 0, false
			}
			continue
		}
		near, beyond := (-axis.half-axis.at)/axis.way,
			(axis.half-axis.at)/axis.way
		enter = math.Max(enter, math.Min(near, beyond))
		leave = math.Min(leave, math.Max(near, beyond))
	}
	return enter, enter >= 0 && enter <= leave && enter <= far
}
