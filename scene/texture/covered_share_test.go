package texture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

// the surfaces of the shore cover by their number in Share
const (
	shoreRock  = 0 // defined: the base
	shoreSand  = 1 // defined: the first layer laid
	shoreGrass = 2 // defined: the second
)

// The shares of a cover's surfaces at a point make one, wherever the
// point is: low and level, high and level, in a blend, on a wall.
func TestCoverSharesMakeOne(t *testing.T) {
	cover := coveredShore()
	for _, sample := range []struct {
		height float64
		normal maths.Vec
	}{
		{0, coveredLevel}, {30, coveredLevel}, {6, coveredLevel},
		{20, coveredLevel}, {0, coveredSteep}, {13, coveredLevel},
	} {
		point := maths.V(1, coveredSea+sample.height, 2)
		sum := 0.0
		for surface := shoreRock; surface <= shoreGrass; surface++ {
			sum += cover.Share(surface, point, sample.normal)
		}
		if math.Abs(sum-1) > coveredTolerance {
			t.Errorf("at %v m, facing %v, the shares make %v",
				sample.height, sample.normal, sum)
		}
	}
}

// A surface holds a point wholly where it lies and nothing laid after it
// does: sand low and level, grass high and level, rock on a wall.
func TestCoverShareIsWholeWhereASurfaceLies(t *testing.T) {
	cover := coveredShore()
	for name, sample := range map[string]struct {
		surface int
		height  float64
		normal  maths.Vec
	}{
		"sand low":   {shoreSand, 0, coveredLevel},
		"grass high": {shoreGrass, 30, coveredLevel},
		"rock steep": {shoreRock, 30, coveredSteep},
	} {
		point := maths.V(0, coveredSea+sample.height, 0)
		if got := cover.Share(sample.surface, point,
			sample.normal); math.Abs(got-1) > coveredTolerance {
			t.Errorf("%s: share %v, want one", name, got)
		}
	}
}

// Anti: a surface holds none of a point where it does not lie, nor where
// a layer laid after it covers it wholly: no grass low, no sand high, no
// sand or grass on a wall, and no rock under the sand.
func TestCoverShareIsNoughtWhereASurfaceIsNot(t *testing.T) {
	cover := coveredShore()
	for name, sample := range map[string]struct {
		surface int
		height  float64
		normal  maths.Vec
	}{
		"grass low":     {shoreGrass, 0, coveredLevel},
		"sand high":     {shoreSand, 30, coveredLevel},
		"sand on wall":  {shoreSand, 0, coveredSteep},
		"grass on wall": {shoreGrass, 30, coveredSteep},
		"rock in sand":  {shoreRock, 0, coveredLevel},
	} {
		point := maths.V(0, coveredSea+sample.height, 0)
		if got := cover.Share(sample.surface, point,
			sample.normal); got > coveredTolerance {
			t.Errorf("%s: share %v, want none", name, got)
		}
	}
}

// the hand-off the tests lay: a mottled ground handing off between two
// and four metres of an eye at the origin. picked.
const (
	handFrom  = 2.0
	handUntil = 4.0
	// handNear and handFar are places in the band's near side and well
	// past it, metres east of the eye.
	handNear = 1.0
	handFar  = 9.0
)

// handMottle is a mottle with grains and relief that show at a point.
var handMottle = Mottle{Span: 1, ReliefM: 0.1,
	Alternate: maths.RGB(0.6, 0.5, 0.2)}

// handed is a mottled grass ground, and the same handing off its grass.
func handed() (plain, hand Cover) {
	plain = NewCover(coveredGrass, coveredSea).WithMottle(handMottle,
		maths.Vec{})
	return plain, plain.WithHandOff(0, maths.V(0, coveredSea, 0),
		handFrom, handUntil)
}

// Within the hand-off's near side the cover is the mix its grains are
// drawn about, with no relief; past the band it is the cover untouched.
func TestHandOffRaisesTheMottleAcrossItsBand(t *testing.T) {
	plain, hand := handed()
	near := maths.V(handNear, coveredSea, 0.3)
	mean := coveredGrass.Scale(mottleMean).Add(
		handMottle.Alternate.Scale(mottleMean))
	if got := hand.At(near); !sameLight(got, mean) {
		t.Errorf("near the eye: %v, want the mean %v", got, mean)
	}
	if slope, _ := hand.FinishAt(near, 0); slope != (maths.Vec{}) {
		t.Errorf("near the eye the relief is %v, want none", slope)
	}
	far := maths.V(handFar, coveredSea, 0.3)
	if !sameLight(hand.At(far), plain.At(far)) {
		t.Errorf("past the band: %v, want %v", hand.At(far), plain.At(far))
	}
	handSlope, _ := hand.FinishAt(far, 0)
	plainSlope, _ := plain.FinishAt(far, 0)
	if handSlope != plainSlope {
		t.Errorf("past the band the relief is %v, want %v", handSlope,
			plainSlope)
	}
}

// Anti: a cover that hands nothing off shows its grains and relief near
// the eye too, so the hand-off is what took them away.
func TestNoHandOffKeepsTheMottleNear(t *testing.T) {
	plain, _ := handed()
	near := maths.V(handNear, coveredSea, 0.3)
	mean := coveredGrass.Scale(mottleMean).Add(
		handMottle.Alternate.Scale(mottleMean))
	if sameLight(plain.At(near), mean) {
		t.Error("the plain cover is its mean near the eye")
	}
	if slope, _ := plain.FinishAt(near, 0); slope == (maths.Vec{}) {
		t.Error("the plain cover has no relief near the eye")
	}
}

// A cover says the band a surface hands off over, for the base and for a
// layer laid after it, and that the others hand nothing off.
func TestHandOffIsSaidBySurface(t *testing.T) {
	eye := maths.V(1, 2, 3)
	cover := coveredShore().WithHandOff(shoreGrass, eye, handFrom,
		handUntil)
	at, from, until, said := cover.HandOff(shoreGrass)
	if !said || at != eye || from != handFrom || until != handUntil {
		t.Errorf("the grass hands off at %v from %v to %v, said %v", at,
			from, until, said)
	}
	for _, surface := range []int{shoreRock, shoreSand} {
		if _, _, _, said := cover.HandOff(surface); said {
			t.Errorf("surface %d hands off, and none was said", surface)
		}
	}
	based := coveredShore().WithHandOff(shoreRock, eye, handFrom, handUntil)
	if _, from, _, said := based.HandOff(shoreRock); !said ||
		from != handFrom {
		t.Errorf("the base hands off from %v, said %v", from, said)
	}
}

// Anti: handing off one surface leaves the cover it was made from as it
// was.
func TestHandOffLeavesTheCoverItWasMadeFrom(t *testing.T) {
	cover := coveredShore()
	_ = cover.WithHandOff(shoreSand, maths.V(0, 0, 0), handFrom, handUntil)
	if _, _, _, said := cover.HandOff(shoreSand); said {
		t.Error("the first cover hands off too")
	}
}

// the grains' weights, spans and seeds as the mottle drew them before any
// hand-off: the base formula the next test holds to
const (
	baseMiddle       = .5
	baseCoarse       = .6
	baseMiddleWeight = .46
	baseFine         = .32
	baseCoarseSpan   = 28
	baseMiddleSpan   = 4.4
	baseCoarseSeed   = 42
	baseMiddleSeed   = 49
	baseFineSeed     = 51
)

// baseColour is a mottled surface's colour as it was drawn before any
// hand-off, written out again.
func baseColour(mottle Mottle, base maths.Light, point maths.Vec,
	footprint float64) maths.Light {
	if mottle.Span <= 0 {
		return base
	}
	share := baseMiddle +
		baseCoarse*mottle.grain(point, footprint,
			baseCoarseSpan*mottle.Span, baseCoarseSeed) +
		baseMiddleWeight*mottle.grain(point, footprint,
			baseMiddleSpan*mottle.Span, baseMiddleSeed) +
		baseFine*mottle.grain(point, footprint, mottle.Span, baseFineSeed)
	share = min(1, max(0, share))
	return base.Scale(1 - share).Add(mottle.Alternate.Scale(share))
}

// baseUlps is how many units in the last place a colour written out
// again in a test may stand from the package's: Go may fuse a multiply
// and an add in one place and not the other (the spec allows it), so the
// formula is held to its last bits, and the hand-off to every bit below.
const baseUlps = 4

// sameToUlps is whether two numbers stand within baseUlps of each other.
func sameToUlps(one, other float64) bool {
	for range baseUlps {
		if one == other {
			return true
		}
		one = math.Nextafter(one, other)
	}
	return one == other
}

// mottledCover is a mottled base under a mottled layer laid low, and the
// layer's mottle and range.
func mottledCover() (Cover, Mottle, Range) {
	layerMottle := Mottle{Span: 0.3, ReliefM: 0.05,
		Alternate: maths.RGB(0.3, 0.25, 0.1)}
	lowRange := NewRange(math.Inf(-1), 6, coveredBlend)
	all := NewRange(math.Inf(-1), math.Inf(1), coveredBlend)
	cover := NewCover(coveredRock, coveredSea).WithMottle(handMottle,
		maths.Vec{}).OverMottle(coveredSand, lowRange, all, layerMottle)
	return cover, layerMottle, lowRange
}

// mottledPoint is the test's point of a step, and its footprint.
func mottledPoint(step int) (maths.Vec, float64) {
	return maths.V(0.37*float64(step), coveredSea+float64(step%12),
		0.11*float64(step*step%97)), 0.001 * float64(step%7)
}

// A cover with no hand-off paints and raises every point as the base
// formula does, to its last bits: a mottled base under a mottled layer,
// at many points and footprints.
func TestNoHandOffIsTheBaseFormula(t *testing.T) {
	cover, layerMottle, lowRange := mottledCover()
	for step := range 200 {
		point, footprint := mottledPoint(step)
		want := baseColour(handMottle, coveredRock, point, footprint)
		weight := lowRange.Weight(point.Y - coveredSea)
		paint := baseColour(layerMottle, coveredSand, point, footprint)
		want = want.Scale(1 - weight).Add(paint.Scale(weight))
		got := cover.FacingWithin(point, maths.Vec{}, coveredLevel,
			footprint)
		if !sameToUlps(got.R, want.R) || !sameToUlps(got.G, want.G) ||
			!sameToUlps(got.B, want.B) {
			t.Fatalf("at %v: %v, the base formula %v", point, got, want)
		}
		slope := handMottle.slope(point, footprint)
		slope = slope.Scale(1 - weight).Add(
			layerMottle.slope(point, footprint).Scale(weight))
		if relief, _ := cover.FinishAt(point, footprint); !sameToUlps(
			relief.X, slope.X) || !sameToUlps(relief.Z, slope.Z) {
			t.Fatalf("at %v: relief %v, the base formula %v", point, relief,
				slope)
		}
	}
}

// A surface whose hand-off band lies wholly behind a point, where the
// mottle rises whole, paints and raises it to the bit as with no
// hand-off at all: the whole rise takes the same path.
func TestAWholeRiseIsNoHandOffToTheBit(t *testing.T) {
	cover, _, _ := mottledCover()
	handed := cover.WithHandOff(shoreRock, maths.V(0, coveredSea, 0),
		handFrom, handUntil).WithHandOff(shoreSand,
		maths.V(0, coveredSea, 0), handFrom, handUntil)
	for step := range 200 {
		point, footprint := mottledPoint(step)
		if point.Sub(maths.V(0, coveredSea, 0)).Len() < handUntil {
			continue
		}
		if handed.FacingWithin(point, maths.Vec{}, coveredLevel,
			footprint) != cover.FacingWithin(point, maths.Vec{}, coveredLevel,
			footprint) {
			t.Fatalf("at %v the whole rise paints otherwise", point)
		}
		one, _ := handed.FinishAt(point, footprint)
		other, _ := cover.FinishAt(point, footprint)
		if one != other {
			t.Fatalf("at %v the whole rise raises %v, not %v", point, one,
				other)
		}
	}
}
