package terrace

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/janearc/slayer/manufacture/plants/cereals"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// the numbers the water is tested with
const (
	// testWidth, testDepth, testFlow and testSpout are the test channels'
	// width, depth and flow, and the spouts' reach past the wall, metres.
	// Picked: the study's.
	testWidth, testDepth, testFlow, testSpout = 0.3, 0.15, 0.08, 0.2
	// testFall is the test channels' fall, rise over run. Picked: the
	// study's, one in two hundred.
	testFall = 0.005
	// bedTolerance is how near, metres, the drawn bed and water stand to
	// where the run says. Picked: a millimetre, over the bend of a face of
	// four corners laid as two triangles, far under a bed's fall.
	bedTolerance = 1e-3
	// insideShare is the share of half a channel's width within which a
	// place is surely in its cut, at a bend too. Picked: a half, under the
	// cosine of half a right angle.
	insideShare = 0.5
	// tooWide is a channel wider than the test's treads, metres. Picked.
	tooWide = 5
)

// testHead is the test's head, past the slanted outline's highest corner,
// and testOutfall its outfall, past its lowest.
var testHead, testOutfall = [2]float64{70, 75}, [2]float64{5, 5}

// testWater is the test flight's water.
func testWater() *Water {
	return &Water{Head: testHead, Outfall: testOutfall, Width: testWidth,
		Depth: testDepth, Flow: testFlow, Fall: testFall, Spout: testSpout}
}

// wateredOn is the test flight carrying the test's water laid on the
// plane over the slanted outline, or the test stops.
func wateredOn(t *testing.T) Laid {
	t.Helper()
	flight := testFlight(slanted)
	flight.Water = testWater()
	laid, err := Lay(flight, plane(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.Runs) < triangleCorners {
		t.Fatalf("the water has %d runs: nothing to test", len(laid.Runs))
	}
	return laid
}

// watery is a flight's water as surfaces, or the test stops.
func watery(t *testing.T, laid Laid) (lining, water *mesh.Mesh) {
	t.Helper()
	lining, water, err := laid.Watered()
	if err != nil {
		t.Fatal(err)
	}
	return lining, water
}

// Each run's lining, its water and the jet from its spout are each one
// surface wound one way: no two of their faces run an edge the same way.
func TestEachRunsWaterIsWoundOneWay(t *testing.T) {
	laid := wateredOn(t)
	for index, run := range laid.Runs {
		var lining, water, jet builder
		laid.lined(&lining, run)
		laid.flowed(&water, run)
		if run.Spouted {
			laid.jet(&jet, run, laid.Runs[index+1])
		}
		for name, made := range map[string]builder{"lining": lining,
			"water": water, "jet": jet} {
			if _, err := made.mesh(false); err != nil {
				t.Errorf("run %d's %s on tread %d, line %v: %v", index,
					name, run.Tread, run.Line, err)
			}
		}
	}
}

// Every run's bed is its depth under its tread's level where it begins
// and falls along its line at the water's fall and no other, as the run
// says and as its lining is drawn; its water stands its flow over it.
func TestChannelBedsFallAtTheirGradient(t *testing.T) {
	laid := wateredOn(t)
	lining, water := watery(t, laid)
	for index, run := range laid.Runs {
		want := laid.Treads[run.Tread].Level - testDepth
		if math.Abs(run.Beds[0]-want) > levelTolerance {
			t.Fatalf("run %d begins at %g, not %g", index, run.Beds[0], want)
		}
		for at := 1; at < len(run.Line); at++ {
			fell := run.Beds[at-1] - run.Beds[at]
			along := between(run.Line[at-1], run.Line[at])
			if !(fell > 0) || math.Abs(fell-testFall*along) > levelTolerance {
				t.Fatalf("run %d falls %g m along %g m", index, fell, along)
			}
			checkDrawnBed(t, index, run, at, lining, water)
		}
	}
}

// checkDrawnBed checks the drawn bed and water half way along a part of
// a run's line stand where the run says.
func checkDrawnBed(t *testing.T, index int, run Run, at int, lining,
	water *mesh.Mesh) {
	t.Helper()
	from, to := run.Line[at-1], run.Line[at]
	x, z := half*(from[0]+to[0]), half*(from[1]+to[1])
	bed := half * (run.Beds[at-1] + run.Beds[at])
	drawn, met := heightOn(lining, x, z)
	if !met || math.Abs(drawn-bed) > bedTolerance {
		t.Fatalf("run %d's bed at (%g, %g) is drawn at %g, not %g", index,
			x, z, drawn, bed)
	}
	surface, met := heightOn(water, x, z)
	if !met || math.Abs(surface-bed-testFlow) > bedTolerance {
		t.Fatalf("run %d's water at (%g, %g) is at %g over a bed at %g",
			index, x, z, surface, bed)
	}
}

// The runs join head to foot as one path: one a tread, each a tread lower
// than the last; the first over the top channel begun from the head's
// side, the last off the lowest tread; every other dropping through a
// spout at its channel's downstream end, past its wall, onto the next
// run's first end below it, each channel running back the other way.
func TestTheWaterRunsHeadToFootAsOnePath(t *testing.T) {
	laid := wateredOn(t)
	runs := laid.Runs
	last := runs[len(runs)-1]
	if runs[0].Channel != 0 || last.Channel == 0 || last.Spouted {
		t.Fatalf("the water runs from %+v to %+v", runs[0], last)
	}
	top := runs[1]
	if between(top.Line[0], testHead) >
		between(top.Line[top.Channel-1], testHead) {
		t.Fatal("the top channel begins at its end away from the head")
	}
	for index, run := range runs[:len(runs)-1] {
		next := runs[index+1]
		if !run.Spouted || next.Tread != run.Tread-1 ||
			!(next.Beds[0] < run.Beds[len(run.Beds)-1]) {
			t.Fatalf("run %d does not drop into run %d", index, index+1)
		}
		checkSpout(t, laid, index, run)
		if index > 0 && direction(run).Dot(direction(next)) >= 0 {
			t.Fatalf("runs %d and %d run the same way", index, index+1)
		}
	}
}

// checkSpout checks a run's spout: through the riser under its tread,
// nearer its channel's downstream end than its upstream, and its lip past
// the wall's top by the spout's reach.
func checkSpout(t *testing.T, laid Laid, index int, run Run) {
	t.Helper()
	through := run.Line[len(run.Line)-2]
	lip := run.Line[len(run.Line)-1]
	riser := laid.Risers[run.Tread-1].Lines
	if distanceTo(through, riser) > contourTolerance {
		t.Fatalf("run %d's spout at %v is off its riser", index, through)
	}
	if run.Channel > 0 && between(through, run.Line[run.Channel-1]) >
		between(through, run.Line[0]) {
		t.Fatalf("run %d drops at its channel's upstream end", index)
	}
	if out := distanceTo(lip, riser); math.Abs(out-laid.face()-
		testSpout) > contourTolerance {
		t.Fatalf("run %d's lip is %g m out from its riser", index, out)
	}
}

// direction is the way a run's channel runs, from its first end to its
// last, level.
func direction(run Run) maths.Vec {
	first, end := run.Line[0], run.Line[run.Channel-1]
	return maths.V(end[0]-first[0], 0, end[1]-first[1])
}

// A field over a watered flight, sown along its rows, stands no plant in
// a channel: every one is further from every run than half its width.
func TestNoCornStandsInAChannel(t *testing.T) {
	laid := wateredOn(t)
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
		for index, run := range laid.Runs {
			if distanceTo(at, [][][2]float64{run.Line}) < half*testWidth {
				t.Fatalf("a plant at %v stands in run %d", place, index)
			}
		}
	}
}

// Water moves no earth the flight balances: its treads, risers, tapers
// and walls are the dry flight's, and its treads stand where the dry
// flight's do, but in its channels, where none is.
func TestWaterKeepsTheTreadsLevelAndBalanced(t *testing.T) {
	wet := wateredOn(t)
	dry := laidOn(t, plane(), slanted)
	if !reflect.DeepEqual(wet.Treads, dry.Treads) ||
		!reflect.DeepEqual(wet.Risers, dry.Risers) ||
		!reflect.DeepEqual(wet.Tapers, dry.Tapers) ||
		!reflect.DeepEqual(wet.Walls(), dry.Walls()) {
		t.Fatal("the water moved the flight's earth or walls")
	}
	_, wetSoil := madeGround(t, wet, plane())
	_, drySoil := madeGround(t, dry, plane())
	for x := probeStep; x < float64(samples-1)*spacing; x += probeStep {
		for z := probeStep; z < float64(samples-1)*spacing; z += probeStep {
			checkCut(t, wet, [2]*mesh.Mesh{drySoil, wetSoil}, x, z)
		}
	}
}

// checkCut checks a tread at one place with its channels cut and without:
// clear of every run the same, and well inside a run on its tread gone. A
// place on a contour, where two treads meet edge to edge and a ray may
// land on either, is not asked, as checkProbe does not ask it.
func checkCut(t *testing.T, laid Laid, soils [2]*mesh.Mesh, x, z float64) {
	t.Helper()
	height := laid.surveyed(x, z)
	contour := laid.contour(int(math.Round((height - laid.Base) /
		laid.Rise)))
	if math.Abs(height-contour) < clearOfOutline {
		return
	}
	nearest, inRun := math.Inf(1), false
	tread, _ := laid.TreadUnder(x, z)
	for _, run := range laid.Runs {
		far := distanceTo([2]float64{x, z}, [][][2]float64{run.Line})
		nearest = min(nearest, far)
		inRun = inRun || (run.Tread == tread &&
			far < insideShare*half*testWidth)
	}
	was, before := heightOn(soils[0], x, z)
	now, after := heightOn(soils[1], x, z)
	switch {
	case nearest > half*testWidth+clearOfOutline &&
		(before != after || math.Abs(now-was) > levelTolerance):
		t.Fatalf("clear of the water at (%g, %g) the tread moved", x, z)
	case inRun && after:
		t.Fatalf("in a channel at (%g, %g) a tread stands at %g", x, z, now)
	}
}

// Nothing outside the flight changes for its water: the drawn ground is
// cut as the dry flight's is, and every run and every corner of its
// linings and water is inside the outline.
func TestWaterChangesNothingOutsideTheFlight(t *testing.T) {
	wet := wateredOn(t)
	dry := laidOn(t, plane(), slanted)
	wetCut, _ := madeGround(t, wet, plane())
	dryCut, _ := madeGround(t, dry, plane())
	if !reflect.DeepEqual(wetCut.Points(), dryCut.Points()) ||
		!reflect.DeepEqual(wetCut.Faces(), dryCut.Faces()) {
		t.Fatal("the water changed the drawn ground")
	}
	lining, water := watery(t, wet)
	for _, surface := range []*mesh.Mesh{lining, water} {
		for _, point := range surface.Points() {
			if !wet.Holds(point.X, point.Z) {
				t.Fatalf("the water's corner %v is outside the flight", point)
			}
		}
	}
	for index, run := range wet.Runs {
		for _, point := range run.Line {
			if !wet.Holds(point[0], point[1]) {
				t.Fatalf("run %d's corner %v is outside the flight", index,
					point)
			}
		}
	}
}

// The same watered flight on the same ground lays the same runs, rows,
// linings and water every time.
func TestWaterIsDeterministic(t *testing.T) {
	one, other := wateredOn(t), wateredOn(t)
	oneLining, oneWater := watery(t, one)
	otherLining, otherWater := watery(t, other)
	if !reflect.DeepEqual(one.Runs, other.Runs) ||
		!reflect.DeepEqual(one.Rows(testRows), other.Rows(testRows)) ||
		!reflect.DeepEqual(oneLining.Points(), otherLining.Points()) ||
		!reflect.DeepEqual(oneLining.Faces(), otherLining.Faces()) ||
		!reflect.DeepEqual(oneWater.Points(), otherWater.Points()) ||
		!reflect.DeepEqual(oneWater.Faces(), otherWater.Faces()) {
		t.Error("the same water was laid two ways")
	}
}

// A channel under a short one runs from where the water lands back the
// way opposite the one above, though the other way along it is longer;
// only where the water lands at its very end does it run the other way,
// as nothing is left of it back the way.
func TestAChannelRunsBackUnderAShortOne(t *testing.T) {
	east := [2]float64{1, 0}
	landed := [2]float64{50, 5}
	longer := [][2]float64{{30, 5}, {120, 5}}
	back := backFrom(longer, landed, east, testWidth)
	if back[0] != landed || back[len(back)-1] != longer[0] {
		t.Errorf("under a short channel east, the channel runs %v", back)
	}
	atEnd := [][2]float64{landed, {120, 5}}
	on := backFrom(atEnd, landed, east, testWidth)
	if on[0] != landed || on[len(on)-1] != atEnd[1] {
		t.Errorf("landed at its west end, the channel runs %v", on)
	}
}

// Water that cannot run is refused: no width, a flow as deep as its
// channel, no fall, a spout reaching back into its wall, and a channel
// wider than a tread.
func TestWaterThatCannotRunIsRefused(t *testing.T) {
	refusals := map[string]struct {
		change func(*Water)
		want   error
	}{
		"no width": {func(water *Water) { water.Width = 0 }, ErrFlight},
		"too full": {func(water *Water) { water.Flow = testDepth },
			ErrFlight},
		"no fall": {func(water *Water) { water.Fall = 0 }, ErrFlight},
		"back spout": {func(water *Water) { water.Spout = -testSpout },
			ErrFlight},
		"too wide": {func(water *Water) { water.Width = tooWide }, ErrDry},
	}
	for name, each := range refusals {
		flight := testFlight(slanted)
		flight.Water = testWater()
		each.change(flight.Water)
		if _, err := Lay(flight, plane(), 0); !errors.Is(err, each.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
