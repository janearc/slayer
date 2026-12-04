package texture

import (
	"testing"

	"github.com/janearc/slayer/maths"
)

// spellBoard is a board's wood for the spell test: oak's colours and ring.
var spellBoard = Wood{Early: maths.RGB(.6, .45, .3),
	Late: maths.RGB(.3, .2, .1), Pith: maths.V(0, .3, .3), Ring: .004,
	Wander: 1, Years: .5, Seed: 9}

// TestWoodFadesToItsRunsAndItsAverage looks at a board across its rings
// from near, where it is At, from a pixel of a few rings, where the runs
// of years still differ, and from far, where it is its Average. The
// anti-test: with no Years, every run is the same tone.
func TestWoodFadesToItsRunsAndItsAverage(t *testing.T) {
	point := maths.V(.4, .05, .02)
	if spellBoard.Within(point, 0) != spellBoard.At(point) {
		t.Fatal("a ray with no pixel does not see the rings themselves")
	}
	if far := spellBoard.Within(point, 1); far != spellBoard.Average() {
		t.Fatalf("a metre's pixel sees %v, not the average %v", far,
			spellBoard.Average())
	}
	spread := func(wood Wood) float64 {
		least, most := 1.0, 0.0
		for step := range 200 {
			across := maths.V(.4, .002*float64(step), .02)
			seen := wood.Within(across, .008).Luminance()
			least, most = min(least, seen), max(most, seen)
		}
		return most - least
	}
	alike := spellBoard
	alike.Years = 0
	if !(spread(spellBoard) > 10*spread(alike)) {
		t.Fatalf("runs of years spread %v across the board, alike years %v",
			spread(spellBoard), spread(alike))
	}
}
