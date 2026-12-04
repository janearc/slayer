package geometry

import (
	"math"
	"testing"
)

func TestFieldCellUsesTetrahedronSignClassification(t *testing.T) {
	corners := [8]int{3, 5, 0, 6, 4, 7, 2, 1}
	outside := []float64{1, 0, math.Copysign(0, -1), math.NaN(), math.Inf(1), 3, 2, 4}
	inside := []float64{-1, -2, -3, -4, -5, -6, math.Inf(-1), -7}
	if fieldCellCrosses(outside, corners) || fieldCellCrosses(inside, corners) {
		t.Fatal("one sign was reported as a crossing")
	}
	for index, old := range outside {
		outside[index] = -1
		if !fieldCellCrosses(outside, corners) {
			t.Fatalf("missed inside corner at index %d", index)
		}
		outside[index] = old
	}
	for index, old := range inside {
		inside[index] = math.NaN()
		if !fieldCellCrosses(inside, corners) {
			t.Fatalf("missed outside corner at index %d", index)
		}
		inside[index] = old
	}
}
