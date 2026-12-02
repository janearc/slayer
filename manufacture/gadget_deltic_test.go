package manufacture

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

func TestGadgetMechanismNapierDelticClosesAndKeepsItsPhasing(t *testing.T) {
	view, err := propulsionBook()["napier-deltic"].load()
	if err != nil {
		t.Fatal(err)
	}
	parts := make(map[string]mechanismPart, len(view.parts))
	for _, part := range view.parts {
		parts[part.path] = part
	}
	part := func(path string) mechanismPart {
		entry, ok := parts[path]
		if !ok {
			t.Fatalf("missing Deltic component %s", path)
		}
		return entry
	}

	banks := []struct{ name, exhaust, inlet string }{
		{"top-bank", "right", "left"},
		{"right-bank", "bottom", "right"},
		{"left-bank", "left", "bottom"},
	}
	const (
		cycle = 2 * time.Second
		tol   = 2e-8
	)
	var exhaustEvents []int
	for _, bank := range banks {
		for station := 1; station <= 6; station++ {
			stem := fmt.Sprintf("running-gear/slice-%d/%s/", station, bank.name)
			exhaustCrank := part(fmt.Sprintf("crankshafts/%s/throw-%d/journal", bank.exhaust, station))
			inletCrank := part(fmt.Sprintf("crankshafts/%s/throw-%d/journal", bank.inlet, station))
			liner := part(fmt.Sprintf("liners/%s/cylinder-%d/liner/chamber-wall", bank.name, station))
			axis := liner.motion.At(0)
			far := [2]float64{math.Inf(-1), math.Inf(-1)}
			var events [2]int
			for degrees := range 360 {
				at := cycle * time.Duration(degrees) / 360
				for end, key := range []string{"exhaust", "inlet"} {
					rod := part(stem + key + "-rod/wrist-eye").motion.At(at)
					pin := part(stem + key + "-piston/wrist-pin").motion.At(at)
					local := axis.In(pin.Origin)
					if rod.Origin.Sub(pin.Origin).Len() > tol || math.Hypot(local.X, local.Y) > tol {
						t.Fatalf("%s%s wrist connection or cylinder axis failed at %d degrees", stem, key, degrees)
					}
					reach := local.Z * (1 - 2*float64(end))
					if reach > far[end] {
						far[end], events[end] = reach, degrees
					}
				}
				forkA := part(stem + "exhaust-rod/fork-eye-1").motion.At(at)
				forkB := part(stem + "exhaust-rod/fork-eye-2").motion.At(at)
				blade := part(stem + "inlet-rod/central-blade-eye").motion.At(at)
				exhaust := exhaustCrank.motion.At(at)
				inlet := inletCrank.motion.At(at)
				midpoint := forkA.Origin.Add(forkB.Origin).Scale(.5)
				spacing := forkA.Origin.Sub(forkB.Origin)
				if midpoint.Sub(exhaust.Origin).Len() > tol || spacing.Cross(exhaust.Orientation.Z).Len() > tol ||
					math.Abs(spacing.Len()-.042) > tol || blade.Origin.Sub(inlet.Origin).Len() > tol {
					t.Fatalf("%s rod big ends left their journals at %d degrees", stem, degrees)
				}
				left := part(stem + "exhaust-piston/crown")
				right := part(stem + "inlet-piston/crown")
				gap := axis.In(right.motion.At(at).Origin).Z - axis.In(left.motion.At(at).Origin).Z -
					(left.solid.Length+right.solid.Length)/2
				if gap < .01 || left.solid.Radius >= liner.solid.Bore || right.solid.Radius >= liner.solid.Bore {
					t.Fatalf("%s invalid diametric or crown clearance at %d degrees, gap %g", stem, degrees, gap)
				}
			}
			if got := (events[1] - events[0] + 360) % 360; got != 20 {
				t.Fatalf("%s exhaust lead was %d degrees", stem, got)
			}
			exhaustEvents = append(exhaustEvents, events[0])
		}
	}
	sort.Ints(exhaustEvents)
	for index, at := range exhaustEvents {
		next := exhaustEvents[(index+1)%len(exhaustEvents)]
		if (next-at+360)%360 != 20 {
			t.Fatalf("Deltic exhaust events were %v", exhaustEvents)
		}
	}
	for _, row := range []string{"left", "right", "bottom"} {
		entry := part("crankshafts/" + row + "/throw-1/journal")
		// This quarter-turn distinguishes reversing the shaft from offsetting it.
		first := entry.motion.At(0).Orientation.X
		second := entry.motion.At(cycle / 4).Orientation.X
		hand := 1.0
		if row == "bottom" {
			hand = -1
		}
		if math.Abs(first.Cross(second).Z-hand) > tol {
			t.Fatalf("%s crank hand changed", row)
		}
	}
	assertDelticGearMeshes(t, part)
	first, err := view.MountsAndBounds(0, cycle)
	if err != nil || !first.BoundKnown {
		t.Fatalf("Deltic lost its conservative bound: %v", err)
	}
	second, err := view.MountsAndBounds(cycle/4, cycle)
	if err != nil || second.Mounts["generator-drive"].Origin != first.Mounts["generator-drive"].Origin ||
		second.Mounts["generator-drive"].Orientation == first.Mounts["generator-drive"].Orientation ||
		second.Mounts["traction-positive"] != first.Mounts["traction-positive"] {
		t.Fatalf("Deltic moving shaft or stationary terminals lost their mounts: %v", err)
	}
}

func assertDelticGearMeshes(t *testing.T, part func(string) mechanismPart) {
	t.Helper()
	for _, link := range []string{
		"output-shaft left-idler", "left-idler left-input",
		"output-shaft right-idler", "right-idler right-input",
		"output-shaft lower-output-idler", "lower-output-idler lower-input-idler",
		"lower-input-idler bottom-input",
	} {
		from, to, _ := strings.Cut(link, " ")
		a := part("phasing-case/" + from + "/gear")
		b := part("phasing-case/" + to + "/gear")
		for _, at := range []time.Duration{0, -173 * time.Millisecond, 491 * time.Millisecond, 2 * time.Second} {
			p, q := a.motion.At(at), b.motion.At(at)
			centres := q.Origin.Sub(p.Origin)
			if math.Abs(centres.Len()-a.solid.Radius-b.solid.Radius) > 2e-8 {
				t.Fatalf("pitch circles for %s do not meet", link)
			}
			between := math.Atan2(centres.Y, centres.X)
			angle := func(x maths.Subspace) float64 { return math.Atan2(x.Orientation.X.Y, x.Orientation.X.X) }
			teeth := float64(a.solid.Teeth)*(between-angle(p)) + float64(b.solid.Teeth)*(between+math.Pi-angle(q))
			if math.Abs(math.Remainder(teeth-math.Pi, 2*math.Pi)) > 2e-8 {
				t.Fatalf("pitch phase for %s was incompatible at %v", link, at)
			}
		}
	}
}
