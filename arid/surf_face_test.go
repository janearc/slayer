package arid

import (
	"math"
	"testing"
)

// shelfColumns and shelfRows are the size of a shelf ground, and
// shelfWaterline the column of its last sample of water, at 160 m east.
const shelfColumns, shelfRows, shelfWaterline = 70, 12, 40

// shelfHeight is a bed rising 0.05 a metre eastward to 0.1 m under the
// sea at 160 m, sampled every 4 m, and land rising beyond it at a slope:
// the shelf a set's bed lays before every shore, with a beach behind it
// or a cliff.
func shelfHeight(slope float64) func(int, int) float64 {
	return func(column, _ int) float64 {
		east := float64(column-shelfWaterline) * 4
		if east <= 0 {
			return 0.05*east - 0.1
		}
		return slope*east - 0.1
	}
}

// shelf is the shelf ground with land of a slope behind it.
func shelf(slope float64) Ground {
	return shaped(shelfColumns, shelfRows, 4, shelfHeight(slope))
}

// whiteBetween is the mean share of white water over places from one east
// to another, across the shelf's rows.
func whiteBetween(sea *Sea, from, to float64) float64 {
	var sum float64
	const places = 1000
	for index := range places {
		east := from + math.Mod(float64(index)*0.913, to-from)
		south := math.Mod(float64(index)*0.377, 44)
		sum += sea.surf.white(sea.coast.locate(east, south), east, south)
	}
	return sum / places
}

func TestTheShoresOwnSlopeChoosesAFaceOrABeach(t *testing.T) {
	_, beach, beachLine := surfed(t, shelf(0.05))
	_, cliff, cliffLine := surfed(t, shelf(2))
	if beachLine.Faces != 0 || cliffLine.Faces != shelfRows {
		t.Fatalf("the beach has %d faces and the cliff %d of %d",
			beachLine.Faces, cliffLine.Faces, shelfRows)
	}
	// a sample 80 m out takes the share of the shore nearest it
	out := 6*shelfColumns + shelfWaterline - 20
	if beach.surf.faced[out] != 0 || cliff.surf.faced[out] != 1 {
		t.Fatalf("80 m out the beach is %g a face and the cliff %g",
			beach.surf.faced[out], cliff.surf.faced[out])
	}
	if far := cliff.surf.fromShore[out]; math.Abs(far-80) > 1e-9 {
		t.Fatalf("80 m out is %g m from the waterline", far)
	}
}

func TestASteepShoreFoamsInANarrowLine(t *testing.T) {
	_, beach, _ := surfed(t, shelf(0.05))
	_, cliff, _ := surfed(t, shelf(2))
	// over the same shelf, 12 to 40 m from the waterline
	if cliffs, beaches := whiteBetween(cliff, 120, 148),
		whiteBetween(beach, 120, 148); !(cliffs < 0.05 && beaches > 0.3) {
		t.Fatalf("12 to 40 m out the cliff's sea is %g white and the "+
			"beach's %g", cliffs, beaches)
	}
	if line := whiteBetween(cliff, 159, 160); !(line > 0.3) {
		t.Fatalf("the cliff's waterline is %g white", line)
	}
	near, far := whiteBetween(cliff, 155, 157), whiteBetween(cliff, 150, 152)
	if !(near > far && far > 0) {
		t.Fatalf("the cliff's white water is %g 4 m out and %g 9 m out",
			near, far)
	}
}

func TestABeachWhereEveryWaveBreaksIsNotASheetOfFoam(t *testing.T) {
	_, beach, _ := surfed(t, shelf(0.05))
	// the land beside the last sample of water carries all broken
	if beach.surf.breaking[6*shelfColumns+shelfWaterline+1] != 1 {
		t.Fatal("the beach's waterline is not all broken")
	}
	for index := range 200 {
		east := 150 + math.Mod(float64(index)*0.173, 12)
		south := math.Mod(float64(index)*0.377, 44)
		got := beach.surf.white(beach.coast.locate(east, south), east, south)
		if got > collarCover+1e-12 {
			t.Fatalf("at %g, %g the beach is %g white, over %g", east,
				south, got, collarCover)
		}
	}
}

func TestACliffRunsUpNoHigherThanFourWaveHeights(t *testing.T) {
	_, _, counted := surfed(t, shelf(2))
	if most := faceRunupMost * surfSea.Height(); !(counted.RunupMost > 0 &&
		counted.RunupMost <= most) {
		t.Fatalf("the swash runs %g m up a cliff, over %g", counted.RunupMost,
			most)
	}
}

func TestFaceShareFollowsTheSurfSimilarity(t *testing.T) {
	const height, length = 1.0, 64.0
	steepness := math.Sqrt(height / length)
	if share := faceShare(0.4*steepness, height, length); share != 0 {
		t.Errorf("a spilling shore is %g a face", share)
	}
	if share := faceShare(4*steepness, height, length); share != 1 {
		t.Errorf("a surging shore is %g a face", share)
	}
	last := 0.0
	for _, similar := range []float64{0.6, 1, 2, 3} {
		share := faceShare(similar*steepness, height, length)
		if !(share > last && share < 1) {
			t.Errorf("at %g the share %g is not between %g and one",
				similar, share, last)
		}
		last = share
	}
	if share := faceShare(0, height, length); share != 0 {
		t.Errorf("flat ground is %g a face", share)
	}
}

func TestTheRunupOnAFaceIsHeldToEurOtops(t *testing.T) {
	const height, length = 1.5, 80.0
	steepness := math.Sqrt(height / length)
	for _, slope := range []float64{1, 2, 5} {
		mean, deviation := runup(slope, height, length)
		most := height * (4 - 1.5/math.Sqrt(slope/steepness))
		if got := mean + 2*deviation; got > most*(1+1e-12) {
			t.Errorf("at a slope of %g the run-up is %g, over %g", slope,
				got, most)
		}
	}
	held, spread := runup(5, height, length)
	if most := height * (4 - 1.5/math.Sqrt(5/steepness)); math.Abs(
		held+2*spread-most) > 1e-9 {
		t.Errorf("a slope of 5 runs up %g, not %g", held+2*spread, most)
	}
	below, belowSpread := runup(3.3*steepness*(1-1e-9), height, length)
	above, aboveSpread := runup(3.3*steepness*(1+1e-9), height, length)
	if math.Abs(below+2*belowSpread-above-2*aboveSpread) > 1e-6 {
		t.Errorf("the run-up jumps at the surging bound: %g and %g",
			below+2*belowSpread, above+2*aboveSpread)
	}
}
