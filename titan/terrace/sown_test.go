package terrace

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/janearc/slayer/manufacture/strew"
	strewmocks "github.com/janearc/slayer/manufacture/strew/mocks"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// the numbers the sowing and the walls are tested with
const (
	// sowStep is how far apart, metres, the places are that the test asks
	// whether a crop may stand at. Picked: off the survey's samples, finer
	// than a row.
	sowStep = 0.23
	// bareShare is the most of the places a crop may stand at that may be
	// further than a row from every row: the slivers narrower than a row
	// between the water, a wall and the margin, where no row fits. Picked:
	// one in two hundred. Rows stopped at their contour's ends left one in
	// eighty on the plane and one in eight over the dome; a first row cut
	// at each bend of its contour left 44 in a hundred on narrow treads.
	bareShare = 0.005
	// valleyRise is how far the valley's floor rises a metre east, and
	// valleyBowl how fast its sides rise with the square of the distance
	// from its middle line, so its contours bend round as a valley's do.
	// Picked, as the distillery's valley floor.
	valleyRise, valleyBowl = 0.3, 0.004
	// narrowRise, narrowStone and narrowCope are the narrow flight's rise,
	// stones and cope, metres: the distillery's hillside flights', treads
	// about three metres deep with room for one row between the cope of
	// the wall under each and its channel. Picked, as the set's.
	narrowRise, narrowStone, narrowCope = 0.9, 0.6, 0.9
	// taperPlaces is how many places the test's taper has, and taperHump
	// which of them alone holds a drop: between its wall's corners, which
	// stand at its first place and its last. Picked.
	taperPlaces, taperHump = 40, 5
	// wallEye is how high over the ground the strew's eye stands, metres.
	// Picked: a person's eye.
	wallEye = 1.6
)

// valley is a map of a valley's floor: rising east, and rising either side
// of its middle line, so each contour is a bow.
func valley() gridMap {
	return gridMap{height: func(x, z float64) float64 {
		return valleyRise*x + valleyBowl*(z-middle)*(z-middle)
	}}
}

// square is an outline square to the map, as a set's field often is,
// across the valley's bowed contours.
var square = [][2]float64{{8, 6}, {72, 6}, {72, 74}, {8, 74}}

// Every tread is sown to its ends and its far side: on a plane, over a
// dome's top, and across a valley's bowed contours, with deep treads and
// with treads that hold one row, no more than one in two hundred of the
// places a crop may stand at is further than a row from every row on its
// tread.
func TestEveryTreadIsSownToItsEdges(t *testing.T) {
	grounds := map[string]struct {
		ground  gridMap
		outline [][2]float64
	}{"plane": {plane(), slanted}, "dome": {dome(), overTop},
		"valley": {valley(), square}, "narrow": {valley(), square}}
	for name, each := range grounds {
		flight := testFlight(each.outline)
		flight.Water = testWater()
		if name == "narrow" {
			flight.Rise, flight.Stone, flight.Cope = narrowRise, narrowStone,
				narrowCope
		}
		laid, err := Lay(flight, each.ground, 0)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		bare, sowable := laid.unsown(testRows, sowStep)
		if sowable == 0 || float64(bare) > bareShare*float64(sowable) {
			t.Errorf("%s: %d of %d places a crop may stand at are more "+
				"than a row from every row", name, bare, sowable)
		}
	}
}

// A taper whose drop lies only between its wall's corners lays no wall,
// and every wall a flight gives can be stacked: a strew takes them all.
func TestATaperHoldingNoDropAtItsCornersLaysNoWall(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	taper := Taper{Riser: 0}
	for place := range taperPlaces {
		taper.Line = append(taper.Line, [2]float64{float64(place) *
			testStone / samplesPerStone, 0})
		taper.Drops = append(taper.Drops, 0)
	}
	taper.Drops[taperHump] = testRise
	laid.Tapers = append(laid.Tapers, taper)
	walls := laid.Walls()
	for _, wall := range walls {
		if !(wall.Height > 0) {
			t.Fatalf("the wall %q stands %g m high", wall.Name, wall.Height)
		}
	}
	_, err := strew.Lay(strew.Strew{Density: 1, Smallest: testStone,
		Largest: testCope, Power: 1, Flat: 1, SteepFrom: 0, SteepUntil: 1,
		Uphill: 1, Reach: 1, Colours: 1, Walls: walls},
		[]*mesh.Mesh{surveyMesh(t, level())}, levelGround(t),
		maths.V(0, wallEye, 0))
	if errors.Is(err, strew.ErrStrew) {
		t.Fatalf("the flight's walls were refused: %v", err)
	}
}

// levelGround is the generated mock of the ground a strew lies on: level
// at nought everywhere, and everywhere seen.
func levelGround(t *testing.T) *strewmocks.MockGround {
	t.Helper()
	ground := strewmocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(true).AnyTimes()
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			return maths.V(x, 0, z), maths.YAxis, true
		}).AnyTimes()
	return ground
}
