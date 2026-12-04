package terrace

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/janearc/slayer/manufacture/plants/cereals"
	"github.com/janearc/slayer/manufacture/plants/cereals/mocks"
	"github.com/janearc/slayer/manufacture/strew"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// the numbers the flights are tested with
const (
	// samples and spacing are the test maps' samples each way and metres
	// apart: eighty metres square. Picked.
	samples = 41
	spacing = 2.0
	// riseEast and riseSouth are how far the plane rises a metre east and
	// a metre south: a slope of 0.36, as a field's hillside. Picked.
	riseEast, riseSouth = 0.3, 0.2
	// peak, middle and fall are the dome's top, metres, the place it
	// stands over, and how fast it falls away with the square of the
	// distance: a convex hill falling 16 m to the map's edge. Picked.
	peak, middle, fall = 30.0, 40.0, 0.01
	// testRise, testBatter, testStone and testCope are the test flight's
	// rise, batter, stone and cope: a metre and a half, one in five, and
	// stones of 0.4 and 0.6 m. Picked, as a hillside's.
	testRise, testBatter, testStone, testCope = 1.5, 0.2, 0.4, 0.6
	// testGrade is the test flight's grade, one in two, so its margin is
	// the rise over it, three metres. Picked.
	testGrade = 0.5
	// narrowShare is the share of the least margin a flight that says too
	// narrow a margin says. Picked: under one.
	narrowShare = 0.5
	// stepTolerance is the most the made ground may step where it meets
	// the natural ground at the outline, metres: a millimetre. Picked: far
	// under a stone, far over the probes' own reach across the outline.
	stepTolerance = 1e-3
	// reachAcross is how far either side of a line the test probes the
	// ground to measure a step across it, metres. Picked: a hundredth of a
	// millimetre, so the ground's own slope adds under the tolerance.
	reachAcross = 1e-5
	// outlineStep is how far apart, metres, the places along the outline
	// are that the test measures a step at. Picked: off the survey's
	// samples, finer than a stone.
	outlineStep = 0.37
	// madeTolerance is how near the drawn margin stands to the made ground
	// the flight says, metres. Picked: the rounding of a ray's crossing.
	madeTolerance = 1e-7
	// testRows and testPlaces are the test field's rows and places apart:
	// maize's thirty inches and a plant every fifth of a metre. Picked.
	testRows, testPlaces = 0.76, 0.2
	// testNear and testFar are the test field's levels' reaches, metres.
	// Picked: small, so the plants are cheap.
	testNear, testFar = 1, 2
	// levelTolerance is how near a tread's corner stands to its level,
	// metres, and contourTolerance how near a riser's corner stands to its
	// contour. Picked: the rounding of the arithmetic.
	levelTolerance   = 1e-9
	contourTolerance = 1e-9
	// balanceShare is how far a tread's cut may stray from its fill, as a
	// share of the larger. Picked: the rounding of the sums.
	balanceShare = 1e-9
	// rayTop is how high over the floor a test's rays begin, metres.
	// Picked: over any test map.
	rayTop = 100
	// probeStep is how far apart, metres, the places are that the test
	// asks the ground's height at. Picked: off the survey's samples.
	probeStep = 1.7
	// clearOfOutline is how far from the outline, metres, a probed place
	// must be to be taken as inside or outside it. Picked: over the
	// rounding of a crossing, under any probe step.
	clearOfOutline = 1e-6
)

// gridMap is a map of heights made from a function of a place.
type gridMap struct {
	height func(x, z float64) float64
}

// Size is the map's samples across and down and how far apart they are.
func (made gridMap) Size() (int, int, float64) {
	return samples, samples, spacing
}

// At is the height of a sample.
func (made gridMap) At(column, row int) float64 {
	return made.height(float64(column)*spacing, float64(row)*spacing)
}

// plane is a map of ground rising evenly east and south.
func plane() gridMap {
	return gridMap{height: func(x, z float64) float64 {
		return riseEast*x + riseSouth*z
	}}
}

// dome is a map of a convex hill: a flight over its top climbs to it and
// its contours close round it.
func dome() gridMap {
	return gridMap{height: func(x, z float64) float64 {
		return peak - fall*((x-middle)*(x-middle)+(z-middle)*(z-middle))
	}}
}

// level is a map of level ground.
func level() gridMap {
	return gridMap{height: func(float64, float64) float64 { return peak }}
}

// testFlight is the test's flight over an outline.
func testFlight(outline [][2]float64) Flight {
	return Flight{Outline: outline, Rise: testRise, Batter: testBatter,
		Stone: testStone, Cope: testCope, Grade: testGrade}
}

// slanted is a convex outline of four corners, none square to the map.
var slanted = [][2]float64{{10, 10}, {70, 14}, {66, 70}, {12, 64}}

// overTop is an outline round the dome's top.
var overTop = [][2]float64{{20, 22}, {62, 20}, {58, 60}, {24, 58}}

// maps are the grounds each test lays its flight on, and the flight's
// outline on each.
var maps = map[string]struct {
	ground  gridMap
	outline [][2]float64
}{
	"plane": {plane(), slanted},
	"dome":  {dome(), overTop},
}

// laidOn is a flight laid on a map, or the test stops.
func laidOn(t *testing.T, ground gridMap, outline [][2]float64) Laid {
	t.Helper()
	laid, err := Lay(testFlight(outline), ground, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.Treads) < 2 {
		t.Fatalf("the flight has %d treads: nothing to test", len(laid.Treads))
	}
	return laid
}

// surveyMesh is a map's own triangles, as the terrain's mesh lays them.
func surveyMesh(t *testing.T, ground gridMap) *mesh.Mesh {
	t.Helper()
	var points []maths.Vec
	for row := range samples {
		for column := range samples {
			points = append(points, maths.V(float64(column)*spacing,
				ground.At(column, row), float64(row)*spacing))
		}
	}
	var faces [][3]int
	for row := range samples - 1 {
		for column := range samples - 1 {
			near := row*samples + column
			far := near + samples
			faces = append(faces, [3]int{near, far + 1, near + 1},
				[3]int{near, far, far + 1})
		}
	}
	made, err := mesh.New(points, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// heightOn is the height of a mesh straight under a place, and whether
// any of it is there.
func heightOn(surface *mesh.Mesh, x, z float64) (float64, bool) {
	ray := maths.NewRay(maths.V(x, rayTop, z), maths.V(0, -1, 0))
	along, met := surface.Hit(ray, 0, 2*rayTop)
	return rayTop - along, met
}

// topOf is the height of the highest of some meshes straight under a
// place, or the test stops where none is there.
func topOf(t *testing.T, x, z float64, surfaces ...*mesh.Mesh) float64 {
	t.Helper()
	top, found := math.Inf(-1), false
	for _, surface := range surfaces {
		if height, met := heightOn(surface, x, z); met {
			top, found = max(top, height), true
		}
	}
	if !found {
		t.Fatalf("no ground at (%g, %g)", x, z)
	}
	return top
}

// madeGround is a flight's drawn ground cut from the survey's own mesh and
// its treads, or the test stops.
func madeGround(t *testing.T, laid Laid, ground gridMap) (cut,
	soil *mesh.Mesh) {
	t.Helper()
	cut, err := laid.Cut(surveyMesh(t, ground))
	if err != nil {
		t.Fatal(err)
	}
	if soil, _, err = laid.Topsoil(nil); err != nil {
		t.Fatal(err)
	}
	return cut, soil
}

// Every tread is level: each corner of each of its faces stands past the
// margin, at the level of the tread whose ground it lies on, and the level
// the flight says there is the same.
func TestEachTreadIsLevel(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		soil, _, err := laid.Topsoil(nil)
		if err != nil {
			t.Fatal(err)
		}
		points := soil.Points()
		for _, face := range soil.Faces() {
			one, two, three := points[face[0]], points[face[1]],
				points[face[2]]
			x := (one.X + two.X + three.X) * third
			z := (one.Z + two.Z + three.Z) * third
			want, inside := laid.Level(x, z)
			for _, point := range []maths.Vec{one, two, three} {
				if !inside || math.Abs(point.Y-want) > levelTolerance {
					t.Fatalf("%s: a tread's corner %v stands off its "+
						"level %g", name, point, want)
				}
				if laid.depth(point.X, point.Z) <
					laid.Margin()-levelTolerance {
					t.Fatalf("%s: a tread's corner %v is in the margin",
						name, point)
				}
			}
		}
	}
}

// Each tread is set where what is cut from over it fills what is under
// it, and something is moved on each.
func TestCutAndFillBalance(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		for index, tread := range laid.Treads {
			larger := max(tread.Cut, tread.Fill)
			if !(larger > 0) ||
				math.Abs(tread.Cut-tread.Fill) > balanceShare*larger {
				t.Errorf("%s: tread %d cuts %g and fills %g cubic metres",
					name, index, tread.Cut, tread.Fill)
			}
		}
	}
}

// Each riser runs along the contour between its two treads, as high as
// the drop between them, and a wall stands on each of its runs as high as
// the drop, its foot on the lower tread.
func TestWallsStandAtTheRiserEdges(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		for index, riser := range laid.Risers {
			drop := laid.Treads[index+1].Level - laid.Treads[index].Level
			if riser.Drop() != drop || !(drop > 0) {
				t.Errorf("%s: riser %d drops %g, the treads %g", name,
					index, riser.Drop(), drop)
			}
			for _, line := range riser.Lines {
				for _, point := range line {
					off := laid.surveyed(point[0], point[1]) -
						laid.contour(index+1)
					if math.Abs(off) > contourTolerance {
						t.Fatalf("%s: riser %d's corner %v is %g m off "+
							"its contour", name, index, point, off)
					}
				}
			}
		}
		checkWalls(t, name, laid)
	}
}

// checkWalls checks a flight's walls: one to each run of each riser, as
// high as its drop, and its foot on the lower tread, as far down the hill
// from the contour as the wall's lean and half a stone; then one to each
// step of each return.
func checkWalls(t *testing.T, name string, laid Laid) {
	t.Helper()
	walls := laid.Walls()
	at := 0
	for index, riser := range laid.Risers {
		out := testBatter*riser.Drop() + half*testStone
		for range riser.Lines {
			wall := walls[at]
			at++
			if wall.Height != riser.Drop() || wall.Batter != testBatter ||
				wall.Cope != testCope || wall.Stone != testStone {
				t.Fatalf("%s: riser %d's wall is %+v", name, index, wall)
			}
			for _, foot := range wall.Line {
				tread, inside := laid.TreadUnder(foot[0], foot[1])
				far := distanceTo(foot, riser.Lines)
				if name == "plane" && math.Abs(far-out) > levelTolerance {
					t.Fatalf("%s: riser %d's wall stands %g m from it, "+
						"not %g", name, index, far, out)
				}
				if inside && tread != index {
					t.Fatalf("%s: riser %d's wall stands on tread %d",
						name, index, tread)
				}
			}
		}
	}
	if at+len(laid.Tapers) != len(walls) {
		t.Fatalf("%s: %d walls for %d runs and %d tapers", name, len(walls),
			at, len(laid.Tapers))
	}
}

// The ground outside the outline is the ground it was; in the margin the
// drawn ground is graded as the flight says; past it the drawn ground is
// gone and only the treads hold it, each at its level.
func TestNothingOutsideTheOutlineChanges(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		drawn := surveyMesh(t, each.ground)
		cut, soil := madeGround(t, laid, each.ground)
		for x := probeStep; x < float64(samples-1)*spacing; x += probeStep {
			for z := probeStep; z < float64(samples-1)*spacing; z += probeStep {
				checkProbe(t, name, laid, [3]*mesh.Mesh{drawn, cut, soil},
					x, z)
			}
		}
	}
}

// checkProbe checks the ground at one place, of the drawn ground before
// and after the flight was cut into it and the treads: outside the outline
// as it was, in the margin graded, and past it on the treads alone at the
// level there. A place on the outline, on the margin's inner edge or on a
// contour, where two grounds meet, is not asked.
func checkProbe(t *testing.T, name string, laid Laid,
	grounds [3]*mesh.Mesh, x, z float64) {
	t.Helper()
	depth, margin := laid.depth(x, z), laid.Margin()
	height := laid.surveyed(x, z)
	contour := laid.contour(int(math.Round((height - laid.Base) /
		laid.Rise)))
	if math.Abs(depth) < clearOfOutline ||
		math.Abs(depth-margin) < clearOfOutline ||
		math.Abs(height-contour) < clearOfOutline {
		return
	}
	was, _ := heightOn(grounds[0], x, z)
	now, onCut := heightOn(grounds[1], x, z)
	tread, onTread := heightOn(grounds[2], x, z)
	made, inside := laid.Made(x, z)
	switch {
	case !inside && (!onCut || math.Abs(now-was) > levelTolerance):
		t.Fatalf("%s: outside at (%g, %g) the ground moved from %g to %g",
			name, x, z, was, now)
	case onTread == (depth < margin):
		t.Fatalf("%s: at (%g, %g), %g m in, a tread is %v", name, x, z,
			depth, onTread)
	case inside && depth < margin &&
		(!onCut || math.Abs(now-made) > madeTolerance):
		t.Fatalf("%s: in the margin at (%g, %g) the ground is at %g, not "+
			"%g", name, x, z, now, made)
	case depth >= margin &&
		(onCut || math.Abs(tread-made) > levelTolerance):
		t.Fatalf("%s: past the margin at (%g, %g) the tread is at %g, not "+
			"%g", name, x, z, tread, made)
	}
}

// The cut ground is one surface wound one way: each flight cut into each
// map's own mesh, its faces wound either way round, is a mesh, every face
// beside another running their shared edge the other way.
func TestTheCutGroundIsWoundOneWay(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		drawn := surveyMesh(t, each.ground)
		var turned [][3]int
		for _, face := range drawn.Faces() {
			turned = append(turned, [3]int{face[0], face[2], face[1]})
		}
		over, err := mesh.New(drawn.Points(), turned, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		for way, ground := range map[string]*mesh.Mesh{"up": drawn,
			"down": over} {
			if _, err := laid.Cut(ground); err != nil {
				t.Errorf("%s, wound %s: %v", name, way, err)
			}
		}
	}
}

// Along the whole outline, the made ground just inside it stands where
// the natural ground just outside it does: nothing steps there, wall or
// no wall.
func TestNoStepAlongTheOutline(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		cut, soil := madeGround(t, laid, each.ground)
		for at, from := range each.outline {
			to := each.outline[(at+1)%len(each.outline)]
			length := math.Hypot(to[0]-from[0], to[1]-from[1])
			way := laid.sides[at].inward
			for along := outlineStep; along < length; along += outlineStep {
				x := from[0] + (to[0]-from[0])*along/length
				z := from[1] + (to[1]-from[1])*along/length
				in := topOf(t, x+way[0]*reachAcross, z+way[1]*reachAcross,
					cut, soil)
				out := topOf(t, x-way[0]*reachAcross, z-way[1]*reachAcross,
					cut, soil)
				if math.Abs(in-out) > stepTolerance {
					t.Fatalf("%s: at (%g, %g) the made ground steps %g m "+
						"from the natural", name, x, z, in-out)
				}
			}
		}
	}
}

// Each taper holds the drop it says at each place along it, measured in
// the made ground across its line; its drop is nothing at the outline and
// its riser's whole drop at the margin's inner edge; and its wall stands
// as high as its drop at each place.
func TestTapersHoldTheirDrops(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		if len(laid.Tapers) == 0 {
			t.Fatalf("%s: the flight has no tapers", name)
		}
		cut, soil := madeGround(t, laid, each.ground)
		walls := laid.Walls()
		first, reached := len(walls)-len(laid.Tapers), false
		for index, taper := range laid.Tapers {
			checkDrops(t, name, index, taper, cut, soil)
			checkEnds(t, name, index, laid, taper)
			checkTaperWall(t, name, index, walls[first+index], taper)
			for _, end := range [][2]float64{taper.Line[0],
				taper.Line[len(taper.Line)-1]} {
				reached = reached ||
					laid.depth(end[0], end[1]) < clearOfOutline
			}
		}
		if !reached {
			t.Fatalf("%s: no taper reaches the outline", name)
		}
	}
}

// checkTaperWall checks a taper's wall: its corners are some of the
// taper's places, its first and last among them, each run between them
// long enough for a strew to lay a stone on, and its height at each is the
// drop there.
func checkTaperWall(t *testing.T, name string, index int, wall strew.Wall,
	taper Taper) {
	t.Helper()
	corners := cornersOf(len(taper.Line))
	if corners[0] != 0 || corners[len(corners)-1] != len(taper.Line)-1 ||
		len(wall.Heights) != len(corners) {
		t.Fatalf("%s: taper %d's wall has corners %v", name, index, corners)
	}
	for at, place := range corners {
		if wall.Heights[at] != taper.Drops[place] {
			t.Fatalf("%s: taper %d's wall is %g m at place %d, holding %g",
				name, index, wall.Heights[at], place, taper.Drops[place])
		}
		if at > 0 && len(corners) > 2 &&
			place-corners[at-1] < samplesPerStone*stonesPerRun/2 {
			t.Fatalf("%s: taper %d's wall has a run of %d places", name,
				index, place-corners[at-1])
		}
	}
}

// checkDrops checks a taper's drops against the made ground: just right
// of its line, the higher ground, less just left of it. Its first and last
// places, where it meets the outline and the riser, are not asked.
func checkDrops(t *testing.T, name string, index int, taper Taper, cut,
	soil *mesh.Mesh) {
	t.Helper()
	for at := 1; at+1 < len(taper.Line); at++ {
		place := taper.Line[at]
		way := rightOf(taper.Line[at-1], taper.Line[at+1])
		right := topOf(t, place[0]+way[0]*reachAcross,
			place[1]+way[1]*reachAcross, cut, soil)
		left := topOf(t, place[0]-way[0]*reachAcross,
			place[1]-way[1]*reachAcross, cut, soil)
		if math.Abs(right-left-taper.Drops[at]) > stepTolerance {
			t.Fatalf("%s: taper %d at %v holds %g m, the ground drops %g",
				name, index, place, taper.Drops[at], right-left)
		}
	}
}

// checkEnds checks a taper's drops fall toward the outline: none holds
// more than both treads can ease apart at its depth, so where it reaches
// the outline it holds nothing; and the place deepest in the margin, where
// it is at the margin's inner edge, holds its riser's whole drop. A riser
// may cross the margin without reaching the outline, where it turns back.
func checkEnds(t *testing.T, name string, index int, laid Laid,
	taper Taper) {
	t.Helper()
	deep := 0
	for at, place := range taper.Line {
		depth := laid.depth(place[0], place[1])
		if taper.Drops[at] > 2*testGrade*depth+stepTolerance {
			t.Fatalf("%s: taper %d holds %g m %g m in", name, index,
				taper.Drops[at], depth)
		}
		if depth > laid.depth(taper.Line[deep][0], taper.Line[deep][1]) {
			deep = at
		}
	}
	inner, whole := taper.Line[deep], laid.Risers[taper.Riser].Drop()
	if laid.depth(inner[0], inner[1]) >= laid.Margin()-clearOfOutline &&
		math.Abs(taper.Drops[deep]-whole) > stepTolerance {
		t.Fatalf("%s: taper %d holds %g m at the margin's edge, its riser "+
			"%g", name, index, taper.Drops[deep], whole)
	}
}

// A field over a flight, sown along its rows, stands no plant on a wall
// or the margin: every plant is on a tread past the margin, at its level,
// and further from the riser over it than that riser's wall stands out.
func TestAFieldPlantsNoRowOnAWall(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	field := testField(t, laid.Rows(testRows))
	planted, err := cereals.Lay(field, treadGround(t, laid),
		maths.V(0, rayTop, 0))
	if err != nil {
		t.Fatal(err)
	}
	if planted.Plants() == 0 {
		t.Fatal("no plant stands on the terraces")
	}
	for _, place := range planted.Places() {
		at := [2]float64{place.X, place.Z}
		tread, inside := laid.TreadUnder(place.X, place.Z)
		level, _ := laid.Level(place.X, place.Z)
		if !inside || math.Abs(place.Y-level) > levelTolerance {
			t.Fatalf("a plant at %v stands off the treads", place)
		}
		if tread < len(laid.Risers) && distanceTo(at,
			laid.Risers[tread].Lines) < laid.Footprint(laid.Risers[tread]) {
			t.Fatalf("a plant at %v stands on the wall of riser %d",
				place, tread)
		}
		if laid.depth(at[0], at[1]) < laid.Margin() {
			t.Fatalf("a plant at %v stands on the margin", place)
		}
	}
}

// testField is a field of the carried maize, ripe, over the slanted
// outline, sown along lines.
func testField(t *testing.T, lines [][][2]float64) cereals.Field {
	t.Helper()
	book, err := cereals.Read(cereals.BookName, cereals.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	profile, found := book.Get("zea-mays")
	if !found {
		t.Fatal("the carried book has no maize")
	}
	return cereals.Field{Profile: profile,
		Growth: profile.On(time.September, 23), Corners: slanted,
		Along: [2]float64{1, 0}, Rows: testRows, Spacing: testPlaces,
		Near: testNear, Far: testFar, Seed: 1, Lines: lines}
}

// treadGround is the generated mock of the ground a field stands on: the
// flight's treads, and nothing outside them.
func treadGround(t *testing.T, laid Laid) cereals.Ground {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			height, inside := laid.Level(x, z)
			return maths.V(x, height, z), maths.YAxis, inside
		}).AnyTimes()
	return ground
}

// The same flight on the same ground lays the same treads, risers,
// returns, walls, rows, ground and topsoil every time.
func TestTerracesAreDeterministic(t *testing.T) {
	for name, each := range maps {
		one := laidOn(t, each.ground, each.outline)
		other := laidOn(t, each.ground, each.outline)
		first, firstSoil := madeGround(t, one, each.ground)
		second, secondSoil := madeGround(t, other, each.ground)
		if !reflect.DeepEqual(one.Treads, other.Treads) ||
			!reflect.DeepEqual(one.Risers, other.Risers) ||
			!reflect.DeepEqual(one.Tapers, other.Tapers) ||
			!reflect.DeepEqual(one.Walls(), other.Walls()) ||
			!reflect.DeepEqual(one.Rows(testRows), other.Rows(testRows)) ||
			!reflect.DeepEqual(first.Points(), second.Points()) ||
			!reflect.DeepEqual(first.Faces(), second.Faces()) ||
			!reflect.DeepEqual(firstSoil.Points(), secondSoil.Points()) {
			t.Errorf("%s: the same flight was laid two ways", name)
		}
	}
}

// A flight that cannot be laid is refused, each for its own reason: an
// outline that is not convex, no grade, a margin too narrow to take a
// rise, a tread on level ground, an outline off the map, and a tilled
// outline that is not convex.
func TestAFlightThatCannotBeLaidIsRefused(t *testing.T) {
	bowTie := [][2]float64{{10, 10}, {70, 70}, {70, 10}, {10, 70}}
	if _, err := Lay(testFlight(bowTie), plane(), 0); !errors.Is(err,
		ErrFlight) {
		t.Errorf("a bow tie outline: %v", err)
	}
	ungraded, narrow := testFlight(slanted), testFlight(slanted)
	ungraded.Grade = 0
	narrow.Margin = narrowShare * testRise / testGrade
	if _, err := Lay(ungraded, plane(), 0); !errors.Is(err, ErrFlight) {
		t.Errorf("a flight of no grade: %v", err)
	}
	if _, err := Lay(narrow, plane(), 0); !errors.Is(err, ErrMargin) {
		t.Errorf("a margin of %g m: %v", narrow.Margin, err)
	}
	flat := Flight{Outline: slanted, Tread: testRise, Stone: testStone,
		Grade: testGrade}
	if _, err := Lay(flat, level(), 0); !errors.Is(err, ErrFlat) {
		t.Errorf("a tread on level ground: %v", err)
	}
	away := [][2]float64{{-90, -90}, {-50, -90}, {-50, -50}}
	if _, err := Lay(testFlight(away), plane(), 0); !errors.Is(err,
		ErrOffMap) {
		t.Errorf("an outline off the map: %v", err)
	}
	laid := laidOn(t, plane(), slanted)
	if _, _, err := laid.Topsoil([][][2]float64{bowTie}); !errors.Is(err,
		ErrTilled) {
		t.Errorf("a bow tie tilled: %v", err)
	}
}

// An outline is convex only where every corner turns one way, once round:
// not a bow tie, not a star whose corners all turn one way twice round,
// and not one with a corner turned back.
func TestConvexOutlines(t *testing.T) {
	star := [][2]float64{{0, 10}, {6, -8}, {-9, 3}, {9, 3}, {-6, -8}}
	dented := [][2]float64{{0, 0}, {10, 0}, {5, 2}, {10, 10}, {0, 10}}
	bowTie := [][2]float64{{0, 0}, {10, 10}, {10, 0}, {0, 10}}
	for name, outline := range map[string][][2]float64{"star": star,
		"dented": dented, "bow tie": bowTie} {
		if Convex(outline) {
			t.Errorf("a %s is taken as convex", name)
		}
	}
	if !Convex(slanted) || !Convex(overTop) {
		t.Error("the test's outlines are not taken as convex")
	}
}
