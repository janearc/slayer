package grasses_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/janearc/slayer/manufacture/plants/grasses"
	"github.com/janearc/slayer/manufacture/plants/grasses/mocks"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// the numbers the sward tests are drawn with
const (
	// rootTolerance is how far from the ground a blade's root may be,
	// metres: a millimetre, as the brief asks.
	rootTolerance = 0.001
	// riseEast and riseSouth are how far the test's slope rises a metre
	// east and a metre south. Picked: steep, and leaning both ways.
	riseEast  = 0.6
	riseSouth = -0.35
	// testNear is the test sward's reach, metres. Picked: small, so the
	// tests are quick.
	testNear = 3
	// unthinnedShare is a share of the reach inside which no tuft is
	// thinned by its distance. Picked: under the sward's own 0.6.
	unthinnedShare = 0.55
	// halfway is the middle of a band, as a share of it.
	halfway = 0.5 // defined
	// waveHeight and waveLength are the curved ground's swell and the
	// length of one, metres. Picked so the ground bends as made ground
	// does across a tuft: a curvature of about 25 a metre leaves it 1.5 cm
	// off a tuft's tangent at 3.5 cm, near the 2 cm sink.
	waveHeight = 0.025
	waveLength = 0.2
	// footReach is the package's widest foot, metres, and footWays how
	// many ways round it the ground's fall is read. comparableFall is
	// the least fall the curved ground must show to be as bent as made
	// ground: half the 2 cm sink.
	footReach      = 0.035
	footWays       = 16 // picked
	comparableFall = 0.01
	// slopeStep is the step a curved ground's normal is read across,
	// metres. Picked: a rounding's worth over a millimetre.
	slopeStep = 1e-5
	// countSlack is how far a count drawn by chance may stray from what
	// is expected of it, as a share. Picked: past three deviations at
	// the counts the tests draw.
	countSlack = 0.1
	// innerShare is the share of the band's start a count is taken
	// within, so a slope's rise keeps every place inside the band.
	innerShare = 0.8
	// aMetre is a reach of one metre, and doubled twice a thing.
	aMetre  = 1 // defined
	doubled = 2 // defined
)

// testSward is a short dense turf with straw and tussocks, every number
// picked.
func testSward() grasses.Sward {
	return grasses.Sward{Height: 0.08, Spread: 0.4, Width: 0.003,
		Density: 3000, Bend: 0.5, Dry: 0.1, Tussocks: 0.05,
		TussockHeight: 0.25, Near: testNear, Seed: 7,
		Colours: []maths.Light{maths.RGB(0.1, 0.18, 0.04),
			maths.RGB(0.13, 0.21, 0.06)},
		Straw: maths.RGB(0.3, 0.27, 0.15)}
}

// planeHeight is the slope's height at a place: a plane through the
// origin rising both ways.
func planeHeight(x, z float64) float64 { return riseEast*x + riseSouth*z }

// waveHeightAt is a curved ground's height: the slope with a swell over
// it, bending every way.
func waveHeightAt(x, z float64) float64 {
	turn := 2 * math.Pi / waveLength
	return planeHeight(x, z) + waveHeight*math.Sin(turn*x)*math.Cos(turn*z)
}

// normalOf is a height field's unit normal at a place, turned up.
func normalOf(height func(x, z float64) float64, x, z float64) maths.Vec {
	east := (height(x+slopeStep, z) - height(x-slopeStep, z)) / (2 * slopeStep)
	south := (height(x, z+slopeStep) - height(x, z-slopeStep)) /
		(2 * slopeStep)
	return maths.V(-east, 1, -south).Unit()
}

// whole is the share of ground the sward's surface wholly holds.
func whole(maths.Vec) float64 { return 1 }

// everywhere is a camera that may see every place.
func everywhere(float64, float64) bool { return true }

// groundOf is the generated mock of a ground of a height field, its
// surface's share and the camera's sight as the functions say.
func groundOf(t *testing.T, height func(x, z float64) float64,
	share func(maths.Vec) float64,
	seen func(x, z float64) bool) *mocks.MockGround {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			return maths.V(x, height(x, z), z), normalOf(height, x, z), true
		}).AnyTimes()
	ground.EXPECT().Share(gomock.Any(), gomock.Any()).DoAndReturn(
		func(point, _ maths.Vec) float64 { return share(point) }).AnyTimes()
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).DoAndReturn(seen).
		AnyTimes()
	return ground
}

// slopeOf is the plain slope, its share as share says, seen everywhere.
func slopeOf(t *testing.T, share func(maths.Vec) float64) grasses.Ground {
	t.Helper()
	return groundOf(t, planeHeight, share, everywhere)
}

// eyeOver is an eye a little over the slope at the origin.
var eyeOver = maths.V(0, 1.2, 0)

// lay is a sward laid on a ground, or the test stops.
func lay(t *testing.T, sward grasses.Sward, ground grasses.Ground,
	eye maths.Vec) grasses.Laid {
	t.Helper()
	laid, err := grasses.Lay(sward, ground, eye)
	if err != nil {
		t.Fatal(err)
	}
	return laid
}

// Every blade's root is on the ground, within a millimetre, on a slope
// that rises steeply both ways; and some stand.
func TestEveryRootIsOnTheSlope(t *testing.T) {
	roots := lay(t, testSward(), slopeOf(t, whole), eyeOver).Roots()
	if len(roots) == 0 {
		t.Fatal("no blade stands")
	}
	normal := normalOf(planeHeight, 0, 0)
	for _, root := range roots {
		on := maths.V(root.X, planeHeight(root.X, root.Z), root.Z)
		if off := math.Abs(root.Sub(on).Dot(normal)); off > rootTolerance {
			t.Fatalf("a root %v stands %v m off the slope", root, off)
		}
	}
}

// On ground that swells and bends every way, as much across a tuft as
// made ground does, every placed blade's foot, read from the groups' own
// meshes where they stand, is under the ground: none stands in the air.
func TestEveryFootIsUnderCurvedGround(t *testing.T) {
	laid := lay(t, testSward(), groundOf(t, waveHeightAt, whole,
		everywhere), eyeOver)
	if fall := tangentFall(laid); fall < comparableFall {
		t.Fatalf("the ground falls at most %v m under a tuft's tangent "+
			"within its foot, want past %v", fall, comparableFall)
	}
	feet, nearest := 0, math.Inf(-1)
	for _, group := range laid.Groups {
		for _, member := range group.Members() {
			for _, corner := range member.Mesh.(*mesh.Mesh).Points() {
				if corner.Y >= 0 {
					continue
				}
				placed := member.Space.Out(corner)
				above := placed.Y - waveHeightAt(placed.X, placed.Z)
				if above > 0 {
					t.Fatalf("a foot at %v stands %v m in the air", placed,
						above)
				}
				feet, nearest = feet+1, max(nearest, above)
			}
		}
	}
	if feet == 0 {
		t.Fatal("no foot was read")
	}
	t.Logf("%d feet, the nearest %.4f m under the ground; the ground "+
		"falls %.4f m under a tuft's tangent", feet, nearest,
		tangentFall(laid))
}

// tangentFall is the most the curved ground falls under a laid tuft's
// tangent plane anywhere within a tuft's foot: how far a root there
// would stand in the air with no sink.
func tangentFall(laid grasses.Laid) float64 {
	most := 0.0
	for _, origin := range laid.Places() {
		normal := normalOf(waveHeightAt, origin.X, origin.Z)
		for way := range footWays {
			turn := 2 * math.Pi * float64(way) / footWays
			x := origin.X + footReach*math.Cos(turn)
			z := origin.Z + footReach*math.Sin(turn)
			along := maths.V(x-origin.X, 0, z-origin.Z)
			tangent := origin.Y - along.Dot(normal)/normal.Y
			most = max(most, tangent-waveHeightAt(x, z))
		}
	}
	return most
}

// The same sward, ground and eye lay the same blades in the same places,
// draw after draw.
func TestTheSameSeedLaysTheSameBlades(t *testing.T) {
	first := lay(t, testSward(), slopeOf(t, whole), eyeOver).Roots()
	again := lay(t, testSward(), slopeOf(t, whole), eyeOver).Roots()
	if !slices.Equal(first, again) {
		t.Errorf("two lays of one sward differ: %d and %d roots",
			len(first), len(again))
	}
}

// Anti: another seed lays other blades.
func TestAnotherSeedLaysOtherBlades(t *testing.T) {
	other := testSward()
	other.Seed++
	if slices.Equal(lay(t, testSward(), slopeOf(t, whole), eyeOver).Roots(),
		lay(t, other, slopeOf(t, whole), eyeOver).Roots()) {
		t.Error("two seeds lay the same blades")
	}
}

// A cell's tuft is the cell's and the seed's, not the eye's: two eyes a
// metre apart lay the same tuft in every cell both have unthinned.
func TestACellsTuftIsTheSameFromAnotherEye(t *testing.T) {
	moved := eyeOver.Add(maths.V(1, 0, 0))
	here := lay(t, testSward(), slopeOf(t, whole), eyeOver).Places()
	there := lay(t, testSward(), slopeOf(t, whole), moved).Places()
	unthinned := unthinnedShare * testNear
	shared := 0
	for _, place := range here {
		if place.Sub(eyeOver).Len() > unthinned ||
			place.Sub(moved).Len() > unthinned {
			continue
		}
		shared++
		if !slices.Contains(there, place) {
			t.Fatalf("a tuft at %v is not laid from the other eye", place)
		}
	}
	if shared == 0 {
		t.Fatal("no tuft is in reach of both eyes")
	}
}

// No tuft stands past the reach, and a longer reach lays more.
func TestTheReachIsHonoured(t *testing.T) {
	near := lay(t, testSward(), slopeOf(t, whole), eyeOver)
	for _, place := range near.Places() {
		if far := place.Sub(eyeOver).Len(); far > testNear {
			t.Fatalf("a tuft at %v stands %v m off, past %v", place, far,
				float64(testNear))
		}
	}
	longer := testSward()
	longer.Near *= 2
	if lay(t, longer, slopeOf(t, whole), eyeOver).Tufts() <= near.Tufts() {
		t.Error("a longer reach lays no more tufts")
	}
}

// Anti: no tuft stands where the sward's surface holds none of the
// ground: west of the origin here.
func TestNoTuftWhereTheShareIsNought(t *testing.T) {
	east := slopeOf(t, func(point maths.Vec) float64 {
		if point.X < 0 {
			return 0
		}
		return 1
	})
	places := lay(t, testSward(), east, eyeOver).Places()
	if len(places) == 0 {
		t.Fatal("no tuft stands on the east half")
	}
	for _, place := range places {
		if place.X < 0 {
			t.Fatalf("a tuft stands at %v, where the share is nought", place)
		}
	}
}

// Anti: no tuft stands where the camera may not see, south of the
// origin here, and the camera is asked.
func TestNoTuftWhereTheCameraDoesNotSee(t *testing.T) {
	north := groundOf(t, planeHeight, whole, func(_, z float64) bool {
		return z < 0
	})
	places := lay(t, testSward(), north, eyeOver).Places()
	if len(places) == 0 {
		t.Fatal("no tuft stands on the north half")
	}
	for _, place := range places {
		if place.Z >= 0 {
			t.Fatalf("a tuft stands at %v, where the camera does not see",
				place)
		}
	}
}

// Anti: on ground the surface holds none of, nothing stands and no group
// is made.
func TestNothingStandsWhereNoGroundIsTheSurface(t *testing.T) {
	laid := lay(t, testSward(), slopeOf(t, func(maths.Vec) float64 {
		return 0
	}), eyeOver)
	if laid.Tufts() != 0 || laid.Blades() != 0 {
		t.Errorf("%d tufts of %d blades stand", laid.Tufts(), laid.Blades())
	}
	for slot, group := range laid.Groups {
		if group != nil {
			t.Errorf("slot %d has a group", slot)
		}
	}
}

// Anti: where the ground says there is none, nothing stands, and the
// ground is never asked its share.
func TestNothingStandsWhereThereIsNoGround(t *testing.T) {
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(true).
		MinTimes(1)
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).
		Return(maths.Vec{}, maths.Vec{}, false).MinTimes(1)
	laid, err := grasses.Lay(testSward(), ground, eyeOver)
	if err != nil || laid.Tufts() != 0 {
		t.Errorf("%d tufts, err %v", laid.Tufts(), err)
	}
}

// Anti: where the camera sees nothing, the ground is never asked what is
// under a place: the cheap question comes first.
func TestUnseenPlacesAreNeverDroppedOn(t *testing.T) {
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(false).
		MinTimes(1)
	laid, err := grasses.Lay(testSward(), ground, eyeOver)
	if err != nil || laid.Tufts() != 0 {
		t.Errorf("%d tufts, err %v", laid.Tufts(), err)
	}
}

// The tufts share their meshes: a group holds far more faces than it
// stores, one for each slot that has a blade, the living colours then the
// straw.
func TestTuftsShareTheirMeshes(t *testing.T) {
	sward := testSward()
	laid := lay(t, sward, slopeOf(t, whole), eyeOver)
	if len(laid.Groups) != len(sward.Colours)+1 {
		t.Fatalf("%d groups for %d colours and the straw", len(laid.Groups),
			len(sward.Colours))
	}
	for slot, group := range laid.Groups {
		if group == nil {
			t.Fatalf("slot %d has no group", slot)
		}
		if group.StoredFaces()*2 > group.FaceCount() {
			t.Errorf("slot %d stores %d of its %d faces", slot,
				group.StoredFaces(), group.FaceCount())
		}
	}
}

// The tallest blade is the tussocks' height strayed up by the spread
// where the sward has tussocks taller than its height, and the sward's
// own height strayed up where it has none.
func TestTallestIsTheTallestBladeAllowed(t *testing.T) {
	sward := testSward()
	if got, want := sward.Tallest(),
		sward.TussockHeight*(1+sward.Spread); got != want {
		t.Errorf("with tussocks the tallest is %v, want %v", got, want)
	}
	sward.Tussocks = 0
	if got, want := sward.Tallest(),
		sward.Height*(1+sward.Spread); got != want {
		t.Errorf("with no tussocks the tallest is %v, want %v", got, want)
	}
	sward.Tussocks = 1
	for _, group := range lay(t, sward, slopeOf(t, whole),
		eyeOver).Groups {
		if group == nil {
			continue
		}
		for _, corner := range group.Member(0).Mesh.(*mesh.Mesh).Points() {
			if corner.Y > sward.Tallest() {
				t.Fatalf("a blade reaches %v up, past the tallest %v",
					corner.Y, sward.Tallest())
			}
		}
	}
}

// Anti: a sward that cannot be made is refused, and lays nothing; one
// past the most tufts among them.
func TestASwardThatCannotBeMadeIsRefused(t *testing.T) {
	for name, change := range map[string]func(*grasses.Sward){
		"no height":      func(sward *grasses.Sward) { sward.Height = 0 },
		"no width":       func(sward *grasses.Sward) { sward.Width = 0 },
		"no density":     func(sward *grasses.Sward) { sward.Density = 0 },
		"no reach":       func(sward *grasses.Sward) { sward.Near = 0 },
		"no colour":      func(sward *grasses.Sward) { sward.Colours = nil },
		"a whole spread": func(sward *grasses.Sward) { sward.Spread = 1 },
		"past the most tufts": func(sward *grasses.Sward) {
			sward.Near = math.Sqrt(doubled * grasses.MostTufts /
				grasses.Tufts(sward.Density, aMetre))
		},
	} {
		sward := testSward()
		change(&sward)
		laid, err := grasses.Lay(sward, slopeOf(t, whole), eyeOver)
		if !errors.Is(err, grasses.ErrSward) || laid.Tufts() != 0 {
			t.Errorf("%s: %d tufts, err %v", name, laid.Tufts(), err)
		}
	}
}

// The sward thins across the band Thinning says: whole inside it, as
// many tufts there as its cells, a square metre in its outer half holds
// fewer, and none past the reach, where the band ends.
func TestTheSwardThinsAcrossItsBand(t *testing.T) {
	sward := testSward()
	from, until := sward.Thinning()
	if !(from > 0 && from < until && until == sward.Near) {
		t.Fatalf("the band runs %v to %v of a reach of %v", from, until,
			sward.Near)
	}
	foot := maths.V(0, 0, 0)
	inner, outer := 0, 0
	for _, place := range lay(t, sward, slopeOf(t, whole),
		foot).Places() {
		level := math.Hypot(place.X, place.Z)
		if level < from*innerShare {
			inner++
		}
		if place.Sub(foot).Len() > (from+until)*halfway {
			outer++
		}
	}
	want := grasses.Tufts(sward.Density, from*innerShare)
	if math.Abs(float64(inner)-want) > countSlack*want {
		t.Errorf("%d tufts inside the band's start, want about %.0f", inner,
			want)
	}
	middle := (from + until) * halfway
	outerArea := math.Pi * (until*until - middle*middle)
	full := want / (math.Pi * from * innerShare * from * innerShare)
	if float64(outer)/outerArea >= full*halfway {
		t.Errorf("%d tufts in the band's outer half: no thinning", outer)
	}
}
