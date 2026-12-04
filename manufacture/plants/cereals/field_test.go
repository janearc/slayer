package cereals_test

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/janearc/slayer/manufacture/plants/cereals"
	"github.com/janearc/slayer/manufacture/plants/cereals/mocks"
	"github.com/janearc/slayer/maths"
)

// the numbers the field tests are laid with
const (
	// riseEast and riseSouth are how far the test's slope rises a metre
	// east and a metre south. Picked: steeper than any field, both ways.
	riseEast  = 0.4
	riseSouth = -0.25
	// fieldWide and fieldDeep are the test field's sides, metres, and
	// testRows and testSpacing its rows and places apart: maize's thirty
	// inches and a plant every fifth of a metre. Picked.
	fieldWide   = 12
	fieldDeep   = 8
	testRows    = 0.76
	testSpacing = 0.2
	// testNear and testFar are the test field's levels' reaches, metres.
	// Picked: small, so every level stands on the small field.
	testNear = 3
	testFar  = 8
	// testSeed is the test field's seed, and otherSeed another. Picked.
	testSeed  = 5
	otherSeed = 6
	// groundTolerance is how near a place must be to the ground, metres.
	groundTolerance = 1e-9 // picked: a rounding
	// countSlack is how far the plants counted may stray from those
	// expected, as a share. Picked: past what the edges and the draws
	// lose or gain on the test field.
	countSlack = 0.12
	// wideField and fineRows are a field too big for the cap and rows too
	// close for it, metres. Picked.
	wideField = 100
	fineRows  = 0.1
	fineSpace = 0.02
	// walkWide and walkDeep are the walked field's sides, metres,
	// walkPlaces how many places its rows walk a metre apart, eleven by
	// five, and walkArea the ground it holds. Defined.
	walkWide, walkDeep = 10, 4
	walkPlaces         = 55
	walkArea           = 40
)

// eyeAtCorner is an eye at a person's height over the field's first
// corner.
var eyeAtCorner = maths.V(0, 1.6, 0)

// planeHeight is the slope's height at a place.
func planeHeight(x, z float64) float64 { return riseEast*x + riseSouth*z }

// slope is the generated mock of the sloping ground, found everywhere.
func slope(t *testing.T) cereals.Ground {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			return maths.V(x, planeHeight(x, z), z),
				maths.V(-riseEast, 1, -riseSouth).Unit(), true
		}).AnyTimes()
	return ground
}

// testField is a field of the carried maize on a day, its rows running
// east across a rectangle from the origin.
func testField(t *testing.T, month time.Month, day int) cereals.Field {
	t.Helper()
	profile := carried(t)
	return cereals.Field{Profile: profile, Growth: profile.On(month, day),
		Corners: [][2]float64{{0, 0}, {fieldWide, 0}, {fieldWide, fieldDeep},
			{0, fieldDeep}}, Along: [2]float64{1, 0}, Rows: testRows,
		Spacing: testSpacing, Near: testNear, Far: testFar, Seed: testSeed}
}

// lay is a field laid on a ground, or the test stops.
func lay(t *testing.T, field cereals.Field,
	ground cereals.Ground) cereals.Laid {
	t.Helper()
	laid, err := cereals.Lay(field, ground, eyeAtCorner)
	if err != nil {
		t.Fatal(err)
	}
	return laid
}

// the days the tests lay a field on, a stage each
var stageDays = map[string]struct {
	month time.Month
	day   int
}{
	cereals.Seedling: {time.May, 25}, cereals.Green: {time.July, 10},
	cereals.Tasselled: {time.July, 30}, cereals.Ripe: {time.September, 23},
	cereals.Stubble: {time.December, 10},
}

// Every plant of every stage stands on the slope, its place on the ground
// and every point of its stalk's foot under it, though the ground rises
// steeply both ways.
func TestEveryFootStandsInTheSlope(t *testing.T) {
	for stage, day := range stageDays {
		laid := lay(t, testField(t, day.month, day.day), slope(t))
		if laid.Plants() == 0 || len(laid.Feet()) == 0 {
			t.Fatalf("%s: no plants stand", stage)
		}
		for _, place := range laid.Places() {
			if math.Abs(place.Y-planeHeight(place.X, place.Z)) >
				groundTolerance {
				t.Fatalf("%s: a plant stands at %v, off the ground", stage,
					place)
			}
		}
		for _, foot := range laid.Feet() {
			if foot.Y >= planeHeight(foot.X, foot.Z) {
				t.Fatalf("%s: a foot at %v stands over the ground at %v",
					stage, foot, planeHeight(foot.X, foot.Z))
			}
		}
	}
}

// The same field on the same ground lays the same plants in the same
// places; another seed lays others.
func TestTheSameFieldLaysTheSame(t *testing.T) {
	field := testField(t, time.July, 30)
	one, again := lay(t, field, slope(t)), lay(t, field, slope(t))
	if !reflect.DeepEqual(one.Places(), again.Places()) ||
		!reflect.DeepEqual(one.Feet(), again.Feet()) ||
		one.Levels() != again.Levels() {
		t.Error("the same field laid twice stands differently")
	}
	field.Seed = otherSeed
	if other := lay(t, field, slope(t)); reflect.DeepEqual(one.Places(),
		other.Places()) {
		t.Error("another seed lays the same places")
	}
}

// A field's plants stand as many as its rows, its spacing and the share
// that came up say, every one inside its outline, a triangle's as well as
// a rectangle's.
func TestPlantsStandInTheirRowsInsideTheOutline(t *testing.T) {
	field := testField(t, time.July, 10)
	laid := lay(t, field, slope(t))
	want := cereals.Area(field.Corners) / (testRows * testSpacing) *
		field.Profile.Stand.Kept
	if got := float64(laid.Plants()); math.Abs(got-want) > want*countSlack {
		t.Errorf("%v plants stand, want about %v", got, want)
	}
	field.Corners = [][2]float64{{0, 0}, {fieldWide, 0}, {0, fieldDeep}}
	for _, place := range lay(t, field, slope(t)).Places() {
		if place.X < 0 || place.Z < 0 ||
			place.X/fieldWide+place.Z/fieldDeep > 1 {
			t.Fatalf("a plant stands at %v, outside the triangle", place)
		}
	}
}

// A field's plants are drawn at each level by their distance from the
// eye: some at demo near it, some at quick, and the rest at hull.
func TestPlantsAreDrawnByTheirDistance(t *testing.T) {
	laid := lay(t, testField(t, time.July, 30), slope(t))
	levels, total := laid.Levels(), 0
	for level, count := range levels {
		if count == 0 {
			t.Errorf("no plant is drawn at %s", cereals.LevelNames[level])
		}
		total += count
	}
	if total != laid.Plants() {
		t.Errorf("%v plants by level, %d in all", levels, laid.Plants())
	}
	field := testField(t, time.July, 30)
	field.Near, field.Far = fieldWide*fieldDeep, fieldWide*fieldDeep
	if all := lay(t, field, slope(t)).Levels(); all[cereals.Demo] !=
		laid.Plants() {
		t.Errorf("with every plant near, %v by level", all)
	}
}

// Anti: a bare field stands nothing and asks the ground nothing: its
// ground is a mock told to expect no question.
func TestABareFieldStandsNothing(t *testing.T) {
	ground := mocks.NewMockGround(gomock.NewController(t))
	laid := lay(t, testField(t, time.May, 5), ground)
	if laid.Plants() != 0 || len(laid.Feet()) != 0 {
		t.Errorf("a bare field stands %d plants", laid.Plants())
	}
	for slot, group := range laid.Groups {
		if group != nil {
			t.Errorf("a bare field has a group of %s",
				cereals.SlotNames[slot])
		}
	}
}

// Anti: where there is no ground there is no plant.
func TestNoGroundStandsNoPlant(t *testing.T) {
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).
		Return(maths.Vec{}, maths.Vec{}, false).AnyTimes()
	if laid := lay(t, testField(t, time.July, 10), ground); laid.Plants() != 0 {
		t.Errorf("%d plants stand on no ground", laid.Plants())
	}
}

// The places a field's rows walk are its rows across the box its outline
// fills times its places along it, and an outline's area is the ground it
// holds.
func TestPlacesCountsTheWalk(t *testing.T) {
	box := [][2]float64{{0, 0}, {walkWide, 0}, {walkWide, walkDeep},
		{0, walkDeep}}
	if places := cereals.Places(box, [2]float64{1, 0}, 1, 1); places !=
		walkPlaces {
		t.Errorf("a box walks %v places, want %v", places, walkPlaces)
	}
	if area := cereals.Area(box); area != walkArea {
		t.Errorf("a box holds %v square metres, want %v", area, walkArea)
	}
}

// Anti: a field past the cap, of too few corners, with no way for its
// rows, rows no distance apart, or a far nearer than its near is refused,
// and asks the ground nothing.
func TestAFieldThatCannotBeLaidIsRefused(t *testing.T) {
	for name, spoil := range map[string]func(*cereals.Field){
		"past the cap": func(field *cereals.Field) {
			field.Corners = [][2]float64{{0, 0}, {wideField, 0},
				{wideField, wideField}, {0, wideField}}
			field.Rows, field.Spacing = fineRows, fineSpace
		},
		"two corners": func(field *cereals.Field) {
			field.Corners = field.Corners[:2]
		},
		"no way":      func(field *cereals.Field) { field.Along = [2]float64{} },
		"no rows":     func(field *cereals.Field) { field.Rows = 0 },
		"no spacing":  func(field *cereals.Field) { field.Spacing = math.NaN() },
		"far is near": func(field *cereals.Field) { field.Far = 1 },
	} {
		field := testField(t, time.July, 10)
		spoil(&field)
		ground := mocks.NewMockGround(gomock.NewController(t))
		if _, err := cereals.Lay(field, ground, eyeAtCorner); !errors.Is(err,
			cereals.ErrField) {
			t.Errorf("%s: error %v, want ErrField", name, err)
		}
	}
	past := cereals.Places([][2]float64{{0, 0}, {wideField, 0},
		{wideField, wideField}}, [2]float64{1, 0}, fineRows, fineSpace)
	if past <= cereals.MostPlants {
		t.Errorf("the field past the cap walks %v places", past)
	}
}
