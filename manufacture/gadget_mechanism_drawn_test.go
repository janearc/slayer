package manufacture

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

// drawnSides is how many sides round the tests cut a drawn solid into: the
// quick view's.
const drawnSides = 48

// drawnShortfall is how much less a 48-sided turned solid holds than the
// round one it stands for: one less the share of a circle a 48-gon in it
// fills, (48/2) sin(2 pi/48) / pi, about 0.29 percent; with room for
// rounding.
const drawnShortfall = .004

// TestTurnedSolidHoldsItsProfile turns a cylinder's profile and finds the
// solid closed, faced out, holding what the cylinder holds, and filling
// the box of its widest radius from its lowest point to its highest, its
// axis z.
func TestTurnedSolidHoldsItsProfile(t *testing.T) {
	solid := mechanismSolid{Kind: "turned", Finish: "copper",
		Profile: [][2]float64{{0, -1}, {0.5, -1}, {0.5, 3}, {0, 3}}}
	if err := solid.validate(); err != nil {
		t.Fatal(err)
	}
	held := geometry.Volume(solid.skin(cut{around: drawnSides}))
	round := math.Pi * 0.5 * 0.5 * 4
	if !(held > round*(1-drawnShortfall) && held < round) {
		t.Errorf("the turned cylinder holds %g, not under %g by %g", held,
			round, drawnShortfall)
	}
	box := mechanismPart{solid: solid}.swept()
	want := maths.NewBox(maths.V(-0.5, -0.5, -1), maths.V(0.5, 0.5, 3))
	if box != want {
		t.Errorf("the turned cylinder fills %v, not %v", box, want)
	}
}

// TestTubeFollowsItsPath sweeps a straight tube and finds it holds what a
// cylinder of its radius and length holds; and bends one round a corner
// and finds it closed, faced out, through every point of its path, and
// inside the box it says it fills.
func TestTubeFollowsItsPath(t *testing.T) {
	straight := mechanismSolid{Kind: "tube", Finish: "copper", Radius: 0.1,
		Path: [][3]float64{{0, 0, 0}, {0, 0, 1}, {0, 0, 2}}}
	held := geometry.Volume(straight.skin(cut{around: drawnSides}))
	round := math.Pi * 0.1 * 0.1 * 2
	if !(held > round*(1-drawnShortfall) && held < round) {
		t.Errorf("the straight tube holds %g, not under %g by %g", held,
			round, drawnShortfall)
	}
	bent := mechanismSolid{Kind: "tube", Finish: "copper", Radius: 0.1,
		Path: [][3]float64{{0, 0, 0}, {0, 0, 1}, {0.5, 0, 1.5}, {1.5, 0, 1.5}}}
	if err := bent.validate(); err != nil {
		t.Fatal(err)
	}
	skin := bent.skin(cut{around: drawnSides})
	if geometry.Volume(skin) <= 0 {
		t.Error("the bent tube is not faced out")
	}
	centres := bent.tubeCentres()
	for index, point := range bent.Path {
		if centres[index*tubeSpanSteps] != mechanismVec(point) {
			t.Errorf("the bent tube misses its point %v", point)
		}
	}
	box := mechanismPart{solid: bent}.swept()
	for _, one := range skin {
		for _, corner := range one {
			if !drawnInside(box, corner) {
				t.Fatalf("the bent tube reaches %v, outside %v", corner, box)
			}
		}
	}
}

// TestStillPotsHoldTheirCharge reads the distillery's two stills and turns
// each pot's profile: the wash still's holds from five to twenty thousand
// litres, and the spirit still's less than the wash still's.
func TestStillPotsHoldTheirCharge(t *testing.T) {
	wash := stillPotHolds(t, "../testdata/distillery/wash-still.yaml")
	spirit := stillPotHolds(t, "../testdata/distillery/spirit-still.yaml")
	t.Logf("the wash still's pot holds %.2f cubic metres, the spirit "+
		"still's %.2f", wash, spirit)
	if !(wash >= 5 && wash <= 20) {
		t.Errorf("the wash still's pot holds %.2f cubic metres", wash)
	}
	if !(spirit > 0 && spirit < wash) {
		t.Errorf("the spirit still's pot holds %.2f cubic metres, the "+
			"wash still's %.2f", spirit, wash)
	}
}

// TestDrawnSolidsRefuseWhatTheyCannotBe finds a profile or a path refused
// on a kind that takes none, and turned solids and tubes refused with too
// few points, a radius below nought, a point twice over, no radius, or a
// size their kind does not take.
func TestDrawnSolidsRefuseWhatTheyCannotBe(t *testing.T) {
	square := [][2]float64{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	line := [][3]float64{{0, 0, 0}, {0, 0, 1}}
	outside := [][2]float64{{0, 0}, {-1, 0}, {-1, 1}}
	axis := [][2]float64{{0, 0}, {0, 1}, {0, 2}}
	tall := [][2]float64{{0, 0}, {1, 0}, {1, 2000}}
	twice := [][3]float64{{0, 0, 0}, {0, 0, 0}}
	far := [][3]float64{{0, 0, 0}, {0, 0, 2000}}
	for name, solid := range map[string]mechanismSolid{
		"profile on a box": {Kind: "box", Size: [3]float64{1, 1, 1},
			Profile: square},
		"path on a cylinder": {Kind: "cylinder", Radius: 1, Length: 1,
			Path: line},
		"two points":     {Kind: "turned", Profile: square[:2]},
		"inside out":     {Kind: "turned", Profile: outside},
		"on the axis":    {Kind: "turned", Profile: axis},
		"turned radius":  {Kind: "turned", Radius: 1, Profile: square},
		"one point":      {Kind: "tube", Radius: 0.1, Path: line[:1]},
		"no radius":      {Kind: "tube", Path: line},
		"twice over":     {Kind: "tube", Radius: 0.1, Path: twice},
		"tube length":    {Kind: "tube", Radius: 0.1, Length: 1, Path: line},
		"far point":      {Kind: "tube", Radius: 0.1, Path: far},
		"far profile":    {Kind: "turned", Profile: tall},
		"bent nowhere":   {Kind: "tube", Radius: 0.1},
		"turned nothing": {Kind: "turned"},
	} {
		solid.Finish = "copper"
		if solid.validate() == nil {
			t.Errorf("a solid with %s was taken", name)
		}
	}
}

// drawnInside is whether a point is inside a box or on its faces.
func drawnInside(box maths.Box, point maths.Vec) bool {
	return point.X >= box.Min.X && point.X <= box.Max.X &&
		point.Y >= box.Min.Y && point.Y <= box.Max.Y &&
		point.Z >= box.Min.Z && point.Z <= box.Max.Z
}

// stillPotHolds is how many cubic metres the pot of the still a gadget
// assembly file holds, its profile turned as the quick view cuts it.
func stillPotHolds(t *testing.T, file string) float64 {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	row, err := ReadGadgetAssembly(file, raw, "")
	if err != nil {
		t.Fatal(err)
	}
	view, _, err := gadgetAssemblyView(row)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range view.parts {
		if strings.HasSuffix(part.path, "/pot") {
			return geometry.Volume(part.solid.skin(cut{around: drawnSides}))
		}
	}
	t.Fatalf("%s has no pot", file)
	return 0
}
