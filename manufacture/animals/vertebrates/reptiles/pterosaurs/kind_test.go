package pterosaurs

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

// TestLoftedBuildsTheSameThingsTwice holds the lofted pterosaur to the
// manufactory's rule that the same asking makes the same thing: the same
// number of things, each with the same bounds.
func TestLoftedBuildsTheSameThingsTwice(t *testing.T) {
	for _, kind := range []Lofted{{}, {Standing: true}, {Plain: true}, {Silver: true}} {
		first, err := kind.Build(0)
		if err != nil {
			t.Fatal(err)
		}
		second, err := kind.Build(0)
		if err != nil {
			t.Fatal(err)
		}
		if len(first) == 0 || len(first) != len(second) {
			t.Fatalf("%+v: %d things, then %d", kind, len(first), len(second))
		}
		for index := range first {
			if first[index].Shape.Bounds() != second[index].Shape.Bounds() {
				t.Fatalf("%+v: thing %d has different bounds on the second build", kind, index)
			}
		}
	}
}

// TestLoftedRefusesAPhaseThatIsNotANumber is the anti-test: a wingbeat
// phase that is not finite is refused, not drawn.
func TestLoftedRefusesAPhaseThatIsNotANumber(t *testing.T) {
	for _, phase := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		things, err := (Lofted{}).Build(phase)
		if err == nil || things != nil {
			t.Fatalf("phase %v gave %d things and error %v", phase, len(things), err)
		}
	}
}

// groundTolerance is how far, in metres, the lowest part of a standing
// animal may sit from the ground plane at y equals nought.
const groundTolerance = 0.02

// lowestPartHeight is the least y of any point of any piece but the
// ground itself.
func lowestPartHeight(pieces []pterosaurPiece) float64 {
	lowest := math.Inf(1)
	for _, piece := range pieces {
		if piece.name == "ground" {
			continue
		}
		for _, point := range piece.points {
			lowest = math.Min(lowest, point.Y)
		}
	}
	return lowest
}

// liftedPieces is the pieces with every point raised by rise metres.
func liftedPieces(pieces []pterosaurPiece, rise float64) []pterosaurPiece {
	lifted := make([]pterosaurPiece, len(pieces))
	for index, piece := range pieces {
		piece.points = append([]maths.Vec(nil), piece.points...)
		for at := range piece.points {
			piece.points[at].Y += rise
		}
		lifted[index] = piece
	}
	return lifted
}

// TestStandingPterosaurRestsOnTheGround checks that the lowest part of
// the standing animal is on the ground plane, within groundTolerance.
func TestStandingPterosaurRestsOnTheGround(t *testing.T) {
	pieces := pterosaurStanding(0).pieces(newPterosaurLooks())
	pieces = append(pieces, groundPiece())
	if low := lowestPartHeight(pieces); math.Abs(low) > groundTolerance {
		t.Fatalf("lowest part is at y=%v, want 0 within %v", low, groundTolerance)
	}
}

// TestLiftedPterosaurFailsTheGroundCheck is the anti-test: the same pose
// raised by ten times the tolerance is refused by the same measure.
func TestLiftedPterosaurFailsTheGroundCheck(t *testing.T) {
	pieces := pterosaurStanding(0).pieces(newPterosaurLooks())
	lifted := liftedPieces(pieces, 10*groundTolerance)
	if low := lowestPartHeight(lifted); math.Abs(low) <= groundTolerance {
		t.Fatalf("a lifted pose is at y=%v, inside the tolerance", low)
	}
}
