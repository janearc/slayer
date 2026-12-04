package cover

import (
	"errors"
	"math"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/janearc/slayer/manufacture/plants/cover/mocks"
	"github.com/janearc/slayer/manufacture/plants/grasses"
	"github.com/janearc/slayer/maths"
)

// the numbers the cover tests are drawn with
const (
	// side is how wide the test's square outline is, metres, and its
	// density how many cells to a square metre. Picked: small and quick.
	side, testDensity = 40, 2
	// eyeHeight is how high over the ground the eye stands, metres.
	eyeHeight = 1.6 // picked: a person's eye
	// steepGround is a slope past the test kind's none; cliffFace past the
	// test edge's steep, and cliffTop the gentle fall above it. Picked.
	steepGround, cliffFace, cliffTop = 2, 5, 0.1
	// cliffHeight is how far the test's cliff drops, metres. Picked.
	cliffHeight = 10
	// wetReach is how far the test's wet line wets the ground. Picked.
	wetReach = 5
	// testSpacing, testAcross and testCount are the test hedge's spacing
	// and the test clump's reach and count. Picked.
	testSpacing, testAcross, testCount = 1, 3, 12
	// fewest is the fewest plants a part of the test outline that suits a
	// kind must hold, to show the kind grows there. Picked.
	fewest = 50
	// thinner is the most a dry kind's plants on wet ground may be, as a
	// share of them on dry. Picked: the test's heath keeps half on
	// average within the wet line's reach.
	thinner = 0.75
	// otherSeed is a seed the test cover does not use.
	otherSeed = 8
	// rounding is how far past a bound a place may lie, metres.
	rounding = 1e-9
)

// testKind is a kind that grows on any gentle, dry or wet ground, at a
// cliff's edge or not, every number picked.
func testKind() Kind {
	return Kind{Name: "grass", Share: 1, Least: 0.3, Most: 0.6,
		SteepUntil: 0.5, SteepNone: 1.5, Dry: 1, Wet: 1, AtEdge: 1}
}

// testCover is a small cover of one kind over a square, every number
// picked.
func testCover() Cover {
	return Cover{Outline: [][2]float64{{-side / 2, -side / 2},
		{side / 2, -side / 2}, {side / 2, side / 2}, {-side / 2, side / 2}},
		Density: testDensity, Kinds: []Kind{testKind()},
		Wet:  Wet{Around: 4, Depth: 0.5},
		Edge: Edge{Downhill: 8, Steep: 3}, Near: 10, Seed: 7}
}

// testLooks is a clump of grass for each kind, near and far, and one for
// each stand, made as a set's are.
func testLooks(t *testing.T, cover Cover) Looks {
	t.Helper()
	clump := grasses.Clump{Blades: 12, Width: 0.01, Foot: 0.2, Lean: 0.2,
		Bend: 0.4, Colours: 1, Dry: 0.3, Seed: 1}
	meshes, err := clump.Skins(0, 1)
	if err != nil {
		t.Fatalf("the test clump: %v", err)
	}
	look := []Look{Whole(meshes, testColours(1), 1, clump.Foot)}
	looks := Looks{}
	for range cover.Kinds {
		looks.Near = append(looks.Near, look)
		looks.Far = append(looks.Far, look)
	}
	for range cover.Stands {
		looks.Stands = append(looks.Stands, look)
	}
	return looks
}

// testColours is the test clump's colours, a green and a straw, each
// times a brightness. Picked.
func testColours(brightness float64) []maths.Light {
	return []maths.Light{maths.RGB(0.1, 0.3, 0.05).Scale(brightness),
		maths.RGB(0.5, 0.4, 0.2).Scale(brightness)}
}

// groundOf is ground whose height and normal a function says, all of it
// the cover's surface and all of it seen.
func groundOf(t *testing.T,
	height func(x, z float64) (float64, maths.Vec)) *mocks.MockGround {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			y, normal := height(x, z)
			return maths.V(x, y, z), normal, true
		}).AnyTimes()
	ground.EXPECT().Share(gomock.Any(), gomock.Any()).Return(1.0).
		AnyTimes()
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(true).AnyTimes()
	return ground
}

// flat is level ground at nought.
func flat(float64, float64) (float64, maths.Vec) { return 0, maths.YAxis }

// rising is ground rising a slope a metre toward greater x, and its
// normal.
func rising(slope, x float64) (float64, maths.Vec) {
	return slope * x, maths.V(-slope, 1, 0).Unit()
}

// laid lays a cover on ground about an eye over its middle, failing the
// test where it cannot.
func laid(t *testing.T, cover Cover, ground Ground) []Plant {
	t.Helper()
	made, err := Lay(cover, testLooks(t, cover), ground,
		maths.V(0, eyeHeight, 0))
	if err != nil {
		t.Fatalf("Lay: %v", err)
	}
	return made.Plants()
}

// count is how many plants of a kind stand where a test says.
func count(plants []Plant, kind int, where func(maths.Vec) bool) int {
	total := 0
	for _, plant := range plants {
		if plant.Kind == kind && where(plant.At) {
			total++
		}
	}
	return total
}

// TestCoverKeepsItsClearings lays a cover and a hedge across a clearing in
// its middle: plants stand about it, none in it.
func TestCoverKeepsItsClearings(t *testing.T) {
	cover := testCover()
	clearing := [][2]float64{{-5, -5}, {5, -5}, {5, 5}, {-5, 5}}
	cover.Clear = [][][2]float64{clearing}
	cover.Stands = []Stand{{Name: "hedge", Line: [][2]float64{{-15, 0},
		{15, 0}}, Spacing: testSpacing}}
	plants := laid(t, cover, groundOf(t, flat))
	in := func(at maths.Vec) bool { return inside(clearing, at.X, at.Z) }
	for _, plant := range plants {
		if in(plant.At) {
			t.Fatalf("a plant of kind %d, stand %d stands in the clearing "+
				"at %v", plant.Kind, plant.Stand, plant.At)
		}
	}
	if count(plants, 0, func(maths.Vec) bool { return true }) < fewest {
		t.Fatalf("%d plants stand about the clearing, fewer than %d",
			len(plants), fewest)
	}
}

// TestCoverFollowsSlope lays a kind over ground level in its west half and
// past the kind's steepest in its east: it grows in the west, none east.
func TestCoverFollowsSlope(t *testing.T) {
	ground := groundOf(t, func(x, _ float64) (float64, maths.Vec) {
		if x < 0 {
			return flat(x, 0)
		}
		return rising(steepGround, x)
	})
	plants := laid(t, testCover(), ground)
	east := count(plants, 0, func(at maths.Vec) bool { return at.X > 0 })
	west := count(plants, 0, func(at maths.Vec) bool { return at.X < 0 })
	if east != 0 || west < fewest {
		t.Fatalf("%d plants on the steep east half, %d on the level west; "+
			"want none and %d or more", east, west, fewest)
	}
}

// TestCoverFollowsWet lays a kind of wet ground and one of dry beside a
// wet line on level ground: the wet one stands only within the line's
// reach, the dry one mostly beyond it.
func TestCoverFollowsWet(t *testing.T) {
	cover := testCover()
	rush, heath := testKind(), testKind()
	rush.Name, rush.Dry, rush.Wet, rush.Share = "rush", 0, 1, half
	heath.Name, heath.Dry, heath.Wet, heath.Share = "heath", 1, 0, half
	cover.Kinds = []Kind{rush, heath}
	cover.Wet.Lines = []WetLine{{Line: [][2]float64{{-side, 0}, {side, 0}},
		Reach: wetReach}}
	plants := laid(t, cover, groundOf(t, flat))
	near := func(at maths.Vec) bool { return math.Abs(at.Z) < wetReach }
	far := func(at maths.Vec) bool { return !near(at) }
	if count(plants, 0, far) != 0 || count(plants, 0, near) < fewest {
		t.Fatalf("%d rushes past the wet line's reach, %d within it; want "+
			"none and %d or more", count(plants, 0, far),
			count(plants, 0, near), fewest)
	}
	wetDensity := float64(count(plants, 1, near)) / (2 * wetReach)
	dryDensity := float64(count(plants, 1, far)) / (side - 2*wetReach)
	if wetDensity >= thinner*dryDensity {
		t.Fatalf("heath stands %g a metre of the strip within the wet "+
			"line's reach, %g beyond it; want under %g of it", wetDensity,
			dryDensity, thinner)
	}
}

// TestCoverFollowsCliffEdge lays a kind that keeps none at a cliff's edge
// on ground falling gently east to a cliff: none within the first step of
// the edge's reach above the face, and it grows beyond the reach.
func TestCoverFollowsCliffEdge(t *testing.T) {
	cover := testCover()
	cover.Kinds[0].AtEdge = 0
	ground := groundOf(t, func(x, _ float64) (float64, maths.Vec) {
		switch {
		case x < 0:
			return rising(-cliffTop, x)
		case x < cliffHeight/cliffFace:
			return rising(-cliffFace, x)
		}
		return -cliffHeight, maths.YAxis
	})
	plants := laid(t, cover, ground)
	step := cover.Edge.Downhill / edgeSteps
	brink := count(plants, 0, func(at maths.Vec) bool {
		return at.X < 0 && at.X > -step
	})
	back := count(plants, 0, func(at maths.Vec) bool {
		return at.X < -cover.Edge.Downhill
	})
	if brink != 0 || back < fewest {
		t.Fatalf("%d plants within %g m of the cliff's edge, %d beyond its "+
			"reach; want none and %d or more", brink, step, back, fewest)
	}
}

// TestStandsOnlyWhereSaid lays a cover of no kinds with a hedge and a
// clump: every plant stands on the hedge's line or in the clump, all of
// them.
func TestStandsOnlyWhereSaid(t *testing.T) {
	cover := testCover()
	cover.Kinds = nil
	line := [][2]float64{{-15, -10}, {15, -10}, {15, 10}}
	cover.Stands = []Stand{
		{Name: "hedge", Line: line, Spacing: testSpacing},
		{Name: "clump", At: [2]float64{-10, 10}, Across: testAcross,
			Count: testCount}}
	plants := laid(t, cover, groundOf(t, flat))
	stray := hedgeStray * testSpacing * math.Sqrt2
	for _, plant := range plants {
		if plant.Kind != noKind {
			t.Fatalf("a plant of kind %d stands in a cover of none",
				plant.Kind)
		}
		off := distanceTo(line, plant.At.X, plant.At.Z)
		if plant.Stand == 1 {
			off = math.Hypot(plant.At.X+10, plant.At.Z-10)
		}
		bound := []float64{stray, testAcross}[plant.Stand]
		if off > bound+rounding {
			t.Fatalf("a plant of kind %d, stand %d stands %g m from where "+
				"its stand says, past %g", plant.Kind, plant.Stand, off, bound)
		}
	}
	want := cover.Stands[0].plants() + testCount
	if len(plants) != want {
		t.Fatalf("%d plants stand, not the stands' %d", len(plants), want)
	}
}

// TestCoverUnderItsCap lays a cover and finds it lays no more than its
// bound, which is under the most.
func TestCoverUnderItsCap(t *testing.T) {
	cover := testCover()
	plants := laid(t, cover, groundOf(t, flat))
	if float64(len(plants)) > cover.Plants() ||
		cover.Plants() > MostPlants {
		t.Fatalf("%d plants laid, bound %.0f, most %d", len(plants),
			cover.Plants(), MostPlants)
	}
}

// TestCoverPastItsCapRefused asks a cover dense enough to pass the most:
// it is refused, saying how many it may lay.
func TestCoverPastItsCapRefused(t *testing.T) {
	cover := testCover()
	cover.Density = 2 * MostPlants / (side * side)
	_, err := Lay(cover, testLooks(t, cover), groundOf(t, flat),
		maths.V(0, eyeHeight, 0))
	if !errors.Is(err, ErrCover) {
		t.Fatalf("a cover of %g cells a square metre: %v, not ErrCover",
			cover.Density, err)
	}
}

// TestHedgeOfOneCornerRefused asks a hedge of one corner: refused.
func TestHedgeOfOneCornerRefused(t *testing.T) {
	cover := testCover()
	cover.Stands = []Stand{{Name: "hedge", Line: [][2]float64{{0, 0}},
		Spacing: testSpacing}}
	_, err := Lay(cover, testLooks(t, cover), groundOf(t, flat),
		maths.V(0, eyeHeight, 0))
	if !errors.Is(err, ErrCover) {
		t.Fatalf("a hedge of one corner: %v, not ErrCover", err)
	}
}

// TestCoverIsDeterministic lays one cover twice and finds the same plants,
// and another seed's different ones.
func TestCoverIsDeterministic(t *testing.T) {
	cover := testCover()
	first := laid(t, cover, groundOf(t, flat))
	second := laid(t, cover, groundOf(t, flat))
	cover.Seed = otherSeed
	other := laid(t, cover, groundOf(t, flat))
	if !slices.Equal(first, second) || slices.Equal(first, other) {
		t.Fatalf("one cover laid %d then %d plants, the same: %t; another "+
			"seed's are the same: %t", len(first), len(second),
			slices.Equal(first, second), slices.Equal(first, other))
	}
}
