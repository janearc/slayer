package strew

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/janearc/slayer/manufacture"
	"github.com/janearc/slayer/manufacture/strew/mocks"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// the numbers the strew tests are drawn with
const (
	// gentleRise is how far the test's slope rises a metre east: under
	// the test strew's steep from. steepRise is past its until. Picked.
	gentleRise = 0.25
	steepRise  = 1.2
	// eyeHeight is how high over the ground the eye stands, metres.
	eyeHeight = 1.6 // picked: a person's eye
	// testShapes is how many shapes the test lays, and testAround how
	// finely each is cut. Picked: few and coarse, so the tests are quick.
	testShapes = 3
	testAround = 6
	// steepFactor is how many times the flat ground's stones the steep
	// ground must hold. Picked: well under the test strew's tenfold.
	steepFactor = 3
	// depthSlack is how far past its stated depth a stone may lie under
	// the ground, metres: a rounding.
	depthSlack = 1e-9
	// otherSeed is a seed the test strew does not use.
	otherSeed = 8
	// taperLength, taperHeight, taperStone and taperCope are the tapering
	// wall's length and height at its start, metres, and its stones' and
	// cope's lengths. Picked, as a terrace's riser.
	taperLength, taperHeight, taperStone, taperCope = 10, 2, 0.4, 0.6
	// taperTail is how many tails short of its end the tapering wall may
	// stop: its last stones are a step apart. Picked.
	taperTail = 3
)

// testStrew is a small strew on ground of any slope, every number picked.
func testStrew() Strew {
	return Strew{Density: 40, Smallest: 0.05, Largest: 0.8, Power: 2.5,
		Flat: 0.1, SteepFrom: 0.4, SteepUntil: 0.8, Uphill: 2, Reach: 20,
		SinkLeast: 0.1, SinkMost: 0.4, Colours: 2, Seed: 7}
}

// stoneShapes is the test's stones, made as a set's are.
func stoneShapes(t *testing.T) []*mesh.Mesh {
	t.Helper()
	made := make([]*mesh.Mesh, 0, testShapes)
	for kind := range testShapes {
		stone, err := manufacture.Stone(0.8, 0.7, 0.2, uint64(kind),
			testAround)
		if err != nil {
			t.Fatalf("stone %d: %v", kind, err)
		}
		made = append(made, stone)
	}
	return made
}

// plane is ground rising so far a metre east, everywhere seen.
func plane(t *testing.T, rise float64) *mocks.MockGround {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(true).AnyTimes()
	normal := maths.V(-rise, 1, 0).Unit()
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			return maths.V(x, rise*x, z), normal, true
		}).AnyTimes()
	return ground
}

// layOn lays a strew on a plane about an eye over its origin.
func layOn(t *testing.T, made Strew, rise float64) Laid {
	t.Helper()
	laid, err := Lay(made, stoneShapes(t), plane(t, rise),
		maths.V(0, eyeHeight, 0))
	if err != nil {
		t.Fatalf("lay: %v", err)
	}
	if laid.Count() == 0 {
		t.Fatal("the strew laid no stone")
	}
	return laid
}

// TestStrewIsTheSameBySeed: the same strew on the same ground about the
// same eye lays the same stones, and another seed lays others.
func TestStrewIsTheSameBySeed(t *testing.T) {
	first := layOn(t, testStrew(), gentleRise)
	again := layOn(t, testStrew(), gentleRise)
	if !slices.Equal(first.placed, again.placed) {
		t.Fatalf("one strew laid %d stones, then %d, not the same",
			first.Count(), again.Count())
	}
	other := testStrew()
	other.Seed = otherSeed
	if slices.Equal(first.placed, layOn(t, other, gentleRise).placed) {
		t.Fatal("another seed laid the same stones")
	}
}

// TestStrewHoldsItsCap: a strew lays no more stones than Stones, which is
// no more than MostStones, and a strew past it is refused.
func TestStrewHoldsItsCap(t *testing.T) {
	whole := testStrew()
	whole.Flat = 1
	whole.Walls = []Wall{{Line: [][2]float64{{-5, 1}, {5, 1}, {5, 6}},
		Height: 0.6, Stone: 0.3}}
	laid := layOn(t, whole, gentleRise)
	if float64(laid.Count()) > whole.Stones() ||
		whole.Stones() > MostStones {
		t.Fatalf("laid %d stones, bounded by %.0f, capped at %d",
			laid.Count(), whole.Stones(), MostStones)
	}
	over := whole
	over.Density = MostStones
	_, err := Lay(over, stoneShapes(t), plane(t, gentleRise), maths.Vec{})
	if !errors.Is(err, ErrStrew) {
		t.Fatalf("a strew of %.0f stones was not refused: %v",
			over.Stones(), err)
	}
}

// TestAClearingKeepsStrewnStonesOffAndAWallStands: no strewn stone is
// laid in a clearing, though stones lie all round it; a wall said through
// it stands there whole, as a terrace's wall stands in the ground a set
// keeps clear of stones among its corn.
func TestAClearingKeepsStrewnStonesOffAndAWallStands(t *testing.T) {
	clearing := [][2]float64{{-3, -3}, {4, -2}, {3, 3}, {-2, 4}}
	made := testStrew()
	made.Flat = 1
	made.Clear = [][][2]float64{clearing}
	made.Walls = []Wall{{Line: [][2]float64{{-8, 0}, {8, 0}}, Height: 0.6,
		Stone: 0.3}}
	laid := layOn(t, made, 0)
	strewn := laid.Count() - laid.Walled()
	walledInside := 0
	for at, spot := range laid.placed {
		place := spot.space.Origin
		if !inside(clearing, place.X, place.Z) {
			continue
		}
		if at < strewn {
			t.Fatalf("a strewn stone lies in the clearing at %v", place)
		}
		walledInside++
	}
	if walledInside == 0 {
		t.Fatal("the wall through the clearing laid no stone in it")
	}
}

// TestARefusedWallSaysWhichAndWhy: a wall of no height is refused by its
// name, saying how high it stands, and an unnamed one by its number; a
// strew past the most says how many stones it may lay and how many of
// them in walls.
func TestARefusedWallSaysWhichAndWhy(t *testing.T) {
	low := testStrew()
	low.Walls = []Wall{{Line: [][2]float64{{0, 0}, {1, 0}}, Height: 1,
		Stone: 0.3}, {Name: "the low wall", Line: [][2]float64{{0, 0},
		{1, 0}}, Stone: 0.3}}
	unnamed := low
	unnamed.Walls = []Wall{{Line: [][2]float64{{0, 0}}, Height: 1,
		Stone: 0.3}}
	over := testStrew()
	over.Density = MostStones
	for name, refused := range map[string]struct {
		made Strew
		says string
	}{"a low wall": {low, `the wall "the low wall" stands 0 m high`},
		"a lone corner": {unnamed, "wall 1 has 1 corners"},
		"too many":      {over, "0 of them in walls, past the most"}} {
		_, err := Lay(refused.made, stoneShapes(t), plane(t, 0), maths.Vec{})
		if !errors.Is(err, ErrStrew) ||
			!strings.Contains(err.Error(), refused.says) {
			t.Errorf("%s: refused as %v, not saying %q", name, err,
				refused.says)
		}
	}
}

// TestStrewRestsOnTheGround: every stone's foot lies under the ground by
// no more than the most sink's share of its height, measured straight
// down, and above it by nothing; and no stone sinks whole.
func TestStrewRestsOnTheGround(t *testing.T) {
	made := testStrew()
	laid := layOn(t, made, steepRise)
	heights := heightsOf(stoneShapes(t))
	normal := maths.V(-steepRise, 1, 0).Unit()
	for _, spot := range laid.placed {
		foot, tall := spot.space.Origin, heights[spot.shape]*spot.space.Scale
		under := steepRise*foot.X - foot.Y
		most := made.SinkMost * tall / normal.Y
		if under <= 0 || under > most+depthSlack || spot.depth >= tall {
			t.Fatalf("a stone %g m tall lies %g m under the ground, "+
				"sunk %g m along its normal; at most %g m", tall, under,
				spot.depth, most)
		}
	}
}

// TestATaperingWallFollowsItsHeights: a wall falling from its height to
// nothing along its line lays each stone's course under the height there,
// none where the wall is lower than its tail, and runs on to its tail.
func TestATaperingWallFollowsItsHeights(t *testing.T) {
	made := testStrew()
	made.Walls = []Wall{{Line: [][2]float64{{0, 0}, {taperLength, 0}},
		Height: taperHeight, Heights: []float64{taperHeight, 0},
		Stone: taperStone, Cope: taperCope}}
	laid := layOn(t, made, 0)
	if laid.Walled() == 0 {
		t.Fatal("the tapering wall laid no stone")
	}
	tail := tailShare * taperStone * courseShare
	farthest := 0.0
	for _, spot := range laid.placed[laid.Count()-laid.Walled():] {
		foot := spot.space.Origin
		there := taperHeight * (1 - foot.X/taperLength)
		lift := foot.Y + spot.depth
		if there < tail || lift >= there {
			t.Fatalf("a stone at %g m lifted %g m where the wall is %g m",
				foot.X, lift, there)
		}
		farthest = max(farthest, foot.X)
	}
	if reach := taperLength * (1 - taperTail*tail/taperHeight); farthest <
		reach {
		t.Fatalf("the wall ends at %g m, before %g m", farthest, reach)
	}
}

// TestStrewGathersOnSteepGround: steep ground holds many times the
// stones level ground does.
func TestStrewGathersOnSteepGround(t *testing.T) {
	flat := layOn(t, testStrew(), 0).Count()
	steep := layOn(t, testStrew(), steepRise).Count()
	if steep < steepFactor*flat {
		t.Fatalf("steep ground holds %d stones and level ground %d: "+
			"fewer than %d times", steep, flat, steepFactor)
	}
}

// TestStrewRefusesWhatCannotBeLaid: a strew with no density, a largest
// stone no longer than its smallest, no shapes, or a wall of one corner
// is refused.
func TestStrewRefusesWhatCannotBeLaid(t *testing.T) {
	shapes := stoneShapes(t)
	none := testStrew()
	none.Density = 0
	inverted := testStrew()
	inverted.Largest = inverted.Smallest
	lone := testStrew()
	lone.Walls = []Wall{{Line: [][2]float64{{0, 0}}, Height: 1, Stone: 0.3}}
	for name, refused := range map[string]struct {
		made   Strew
		shapes []*mesh.Mesh
	}{"no density": {none, shapes}, "inverted sizes": {inverted, shapes},
		"no shapes": {testStrew(), nil}, "a lone corner": {lone, shapes}} {
		_, err := Lay(refused.made, refused.shapes, plane(t, 0),
			maths.Vec{})
		if !errors.Is(err, ErrStrew) {
			t.Errorf("%s: not refused: %v", name, err)
		}
	}
}
