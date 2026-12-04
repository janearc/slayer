package terrain

import (
	"math"
	"testing"
)

// the shelf the tests lay: a sea half a metre over the model's flat face,
// samples five metres apart
const (
	testLevel = 0.5 // picked: the study's sea
	testStep  = 5   // picked: the study's step
)

// laidWindow is a window of across by down samples, testStep apart, each
// height from its column and row.
func laidWindow(t *testing.T, across, down int,
	height func(column, row int) float64) Window {
	t.Helper()
	window, err := BuildWindow(0, 0, across, down, testStep,
		func(column, row int) (float64, error) {
			return height(column, row), nil
		})
	if err != nil {
		t.Fatal(err)
	}
	return window
}

// shore is six samples by two: land in the first column, two metres up,
// and the model's sea at nought past it.
func shore(t *testing.T) Window {
	t.Helper()
	return laidWindow(t, 6, 2, func(column, _ int) float64 {
		if column == 0 {
			return 2
		}
		return 0
	})
}

// near is whether two heights agree to a nanometre.
func near(one, other float64) bool { return math.Abs(one-other) < 1e-9 }

// A drowned height falls the slope times its distance from the land: four
// samples out, twenty metres, at 0.05 it is a metre under the sea. The
// land is left, and the count is the drowned heights.
func TestBeddedFallsBySlopeTimesTheDistanceFromLand(t *testing.T) {
	laid, count := shore(t).Bedded(testLevel, 30, 0.05) // picked
	if got := laid.At(4, 1); !near(got, testLevel-1) {
		t.Errorf("twenty metres out the shelf is at %g, want -0.5", got)
	}
	if laid.At(0, 0) != 2 || count != 10 {
		t.Errorf("the land is at %g and %d were laid, want 2 and 10",
			laid.At(0, 0), count)
	}
}

// The shelf never lifts the ground: five metres out it would stand a
// quarter metre under the sea, above the model's face, which it keeps.
func TestBeddedNeverLiftsTheGround(t *testing.T) {
	laid, _ := shore(t).Bedded(testLevel, 30, 0.05) // picked
	if got := laid.At(1, 0); got != 0 {
		t.Errorf("five metres out the ground is at %g, want 0", got)
	}
}

// The shelf goes no deeper than the depth: at a slope of one, twenty-five
// metres out is held two metres under the sea.
func TestBeddedHoldsTheShelfToTheDepth(t *testing.T) {
	laid, _ := shore(t).Bedded(testLevel, 2, 1) // picked
	if got := laid.At(5, 0); !near(got, testLevel-2) {
		t.Errorf("the shelf at its foot is at %g, want -1.5", got)
	}
}

// A lone island's shelf falls the same way every way from it, by the
// straight distance: east, north, along the diagonal and to the corners
// of a seven by seven window with land at its middle.
func TestBeddedLaysALoneIslandsShelfByStraightDistance(t *testing.T) {
	island := laidWindow(t, 7, 7, func(column, row int) float64 {
		if column == 3 && row == 3 {
			return 10
		}
		return 0
	})
	const slope = 0.1                              // picked
	laid, _ := island.Bedded(testLevel, 30, slope) // picked
	for _, place := range [][2]int{{6, 3}, {3, 0}, {5, 5}, {0, 0}, {6, 6}} {
		away := testStep * math.Hypot(float64(place[0]-3),
			float64(place[1]-3))
		want := testLevel - slope*away
		if got := laid.At(place[0], place[1]); !near(got, want) {
			t.Errorf("at %v the shelf is at %g, want %g", place, got, want)
		}
	}
}

// Anti: a window with no land is all at the depth.
func TestBeddedLaysASeaWithNoLandAtTheDepth(t *testing.T) {
	sea := laidWindow(t, 4, 3, func(int, int) float64 { return 0 })
	laid, count := sea.Bedded(testLevel, 30, 0.05) // picked
	if got := laid.At(2, 1); !near(got, testLevel-30) || count != 12 {
		t.Errorf("the sea is at %g with %d laid, want -29.5 and 12", got,
			count)
	}
}

// Anti: the window bedded is a copy; the one it was made from keeps its
// own heights.
func TestBeddedLeavesTheWindowItCameFrom(t *testing.T) {
	window := shore(t)
	window.Bedded(testLevel, 30, 1) // picked
	if got := window.At(5, 0); got != 0 {
		t.Errorf("the window's last height became %g", got)
	}
}

// Anti: a depth or a slope of nought, below it or without end lays none.
func TestBeddedLaysNoneForADepthOrSlopeThatIsNotOne(t *testing.T) {
	for _, bad := range []float64{0, -1, math.Inf(1), math.NaN()} {
		for _, pair := range [][2]float64{{bad, 0.05}, {30, bad}} {
			laid, count := shore(t).Bedded(testLevel, pair[0], pair[1])
			if count != 0 || laid.At(5, 0) != 0 {
				t.Errorf("depth %g, slope %g laid %d heights", pair[0],
					pair[1], count)
			}
		}
	}
}
