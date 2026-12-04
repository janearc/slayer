package manufacture

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/janearc/slayer/maths"
)

// The stillhouse hall: the distillery's oak floor, walls, roof and catwalk
// as one gadget assembly, with a mount for each of its four stills, and
// the wash and spirit stills that stand at them, copies of the sets'.
const (
	// hallFile is the hall's assembly.
	hallFile = "../testdata/distillery/hall/stillhouse-hall.yaml"
	// hallWash is the wash still of the hall's two pairs.
	hallWash = "../testdata/distillery/hall/wash-still.yaml"
	// hallSpirit is the spirit still of the hall's two pairs.
	hallSpirit = "../testdata/distillery/hall/spirit-still.yaml"
)

// hallCharge is what each of the hall's pots is made to hold, in cubic
// metres: 5,000 litres, the brief's order of size.
const hallCharge = 5.0

// hallSlack is how far off its charge a pot may hold, as a share of it:
// 5 percent, the brief's.
const hallSlack = 0.05

// hallLitres is how many litres a cubic metre holds.
const hallLitres = 1000

// hallTouch is how far, in metres, two boxes may run into each other and
// only touch: a millimetre.
const hallTouch = 0.001

// hallFloor is the path of every board of the hall's floor, which the
// stills stand on rather than clash with.
const hallFloor = "hall/floor/"

// hallRoom is the room a still must stand inside, in the hall assembly's
// frame (x east, y up, z south, from the middle of the floor): inside the
// west wall's window frames (0.1 m into the room), the east and north
// walls' cladding and the south gable's frames, and under the tie beams.
// Its bottom is 0.1 m under the floor, as a pipe's box reaches its radius
// past its end; the firing rings are found on the boards apart.
var hallRoom = maths.NewBox(maths.V(-4.1, -0.1, -8.6),
	maths.V(4.17, 9.375, 8.6))

// hallStill is one still standing in the hall: its mount's name and the
// box each of its parts fills, by path, in the hall assembly's frame.
type hallStill struct {
	name  string
	boxes map[string]maths.Box
}

// TestHallPotsHoldFiveThousandLitres turns the pot of the hall's wash
// still and of its spirit still, as the quick view cuts them, and finds
// each holding 5,000 litres to within 5 percent.
func TestHallPotsHoldFiveThousandLitres(t *testing.T) {
	for _, file := range []string{hallWash, hallSpirit} {
		holds := stillPotHolds(t, file)
		t.Logf("%s: the pot holds %.0f litres", file, holds*hallLitres)
		if !hallHolds(holds) {
			t.Errorf("%s: the pot holds %.0f litres, not 5,000", file,
				holds*hallLitres)
		}
	}
}

// TestHallStillsStandClear stands a still at each of the hall's four
// mounts, two wash stills and two spirit stills, and finds each on the
// floor's boards, inside the room, clear of every wall, window frame,
// beam, the catwalk and its stair, and clear of the others.
func TestHallStillsStandClear(t *testing.T) {
	stills := hallStills(t)
	kinds := map[string]int{}
	for _, still := range stills {
		kind, _, _ := strings.Cut(still.name, "-")
		kinds[kind]++
	}
	if kinds["wash"] != 2 || kinds["spirit"] != 2 || len(stills) != 4 {
		t.Fatalf("the hall's mounts stand %v", kinds)
	}
	top := hallFloorTop(t)
	for _, still := range stills {
		ring := still.boxes["still/firing-ring"]
		if math.Abs(ring.Min.Y-top) > hallTouch {
			t.Errorf("%s stands at %.3f m, the boards' top %.3f m",
				still.name, ring.Min.Y, top)
		}
	}
	for _, clash := range hallClashes(hallStanding(t), stills) {
		t.Error(clash)
	}
}

// TestHallChargeRefusesTheOldStills finds the stills of 2 December, of
// 12,300 and 5,840 litres, outside the hall's charge.
func TestHallChargeRefusesTheOldStills(t *testing.T) {
	for _, file := range []string{"../testdata/distillery/wash-still.yaml",
		"../testdata/distillery/spirit-still.yaml"} {
		if holds := stillPotHolds(t, file); hallHolds(holds) {
			t.Errorf("%s: %.0f litres was taken", file, holds*hallLitres)
		}
	}
}

// TestHallClashesAreFound moves a still 1.5 m west into the wall, stands
// two in one place, and moves one onto the catwalk's posts, and finds the
// clash each time, with what it runs into.
func TestHallClashesAreFound(t *testing.T) {
	first := hallStills(t)[0]
	moved := func(name string, by maths.Vec) hallStill {
		return hallStill{name: name, boxes: hallMoved(first.boxes, by)}
	}
	west := moved("west", maths.V(-1.5, 0, 0))
	twice := moved("twice", maths.Vec{})
	east := moved("east", maths.V(5.6, 0, 0))
	type wrong struct {
		stills []hallStill
		hits   string
	}
	hall := hallStanding(t)
	for name, trial := range map[string]wrong{
		"into the west wall": {[]hallStill{west}, "hall/west-wall/"},
		"in one place":       {[]hallStill{first, twice}, "twice/"},
		"on the catwalk":     {[]hallStill{east}, "hall/catwalk/"},
	} {
		clashes := strings.Join(hallClashes(hall, trial.stills), "\n")
		if !strings.Contains(clashes, trial.hits) {
			t.Errorf("a still %s was taken: %q", name, clashes)
		}
	}
}

// hallHolds is whether a pot holding a volume, in cubic metres, holds the
// hall's charge.
func hallHolds(volume float64) bool {
	return math.Abs(volume-hallCharge) <= hallSlack*hallCharge
}

// hallStills is a still at each of the hall's mounts, the one its mount's
// name begins with, its boxes moved to the mount; in the mounts' order.
func hallStills(t *testing.T) []hallStill {
	t.Helper()
	files := map[string]string{"wash": hallWash, "spirit": hallSpirit}
	var stills []hallStill
	for name, at := range hallMounts(t, hallFile) {
		kind, _, _ := strings.Cut(name, "-")
		file, known := files[kind]
		if !known {
			t.Fatalf("the hall's mount %s names no still", name)
		}
		stills = append(stills, hallStill{name: name,
			boxes: hallMoved(stillBoxes(t, file), at)})
	}
	slices.SortFunc(stills, func(a, b hallStill) int {
		return strings.Compare(a.name, b.name)
	})
	return stills
}

// hallMounts is where each of an assembly's named mounts stands, in the
// assembly's frame: every mount but the one each assembly has.
func hallMounts(t *testing.T, file string) map[string]maths.Vec {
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
	mounts := map[string]maths.Vec{}
	for name, motion := range view.mounts {
		if name != "mount" {
			mounts[name] = motion.At(0).Origin
		}
	}
	return mounts
}

// hallMoved is boxes moved by an offset.
func hallMoved(boxes map[string]maths.Box, by maths.Vec) map[string]maths.Box {
	moved := make(map[string]maths.Box, len(boxes))
	for path, box := range boxes {
		moved[path] = maths.NewBox(box.Min.Add(by), box.Max.Add(by))
	}
	return moved
}

// hallFloorTop is the height of the top of the hall's floor boards.
func hallFloorTop(t *testing.T) float64 {
	t.Helper()
	top := math.Inf(-1)
	for path, box := range stillBoxes(t, hallFile) {
		if strings.HasPrefix(path, hallFloor) {
			top = max(top, box.Max.Y)
		}
	}
	return top
}

// hallStanding is the box of each of the hall's parts a still may not run
// into: all but the floor's boards.
func hallStanding(t *testing.T) map[string]maths.Box {
	t.Helper()
	standing := map[string]maths.Box{}
	for path, box := range stillBoxes(t, hallFile) {
		if !strings.HasPrefix(path, hallFloor) {
			standing[path] = box
		}
	}
	return standing
}

// hallClashes is each part of a still outside the room, running into a
// part of the hall, or running into a part of another still.
func hallClashes(hall map[string]maths.Box, stills []hallStill) []string {
	var clashes []string
	for index, still := range stills {
		for path, box := range still.boxes {
			part := still.name + "/" + path
			if !hallInside(box) {
				clashes = append(clashes, fmt.Sprintf(
					"%s fills %v, outside the room", part, box))
			}
			clashes = append(clashes, hallHits(part, box, "", hall)...)
			for _, other := range stills[index+1:] {
				clashes = append(clashes, hallHits(part, box,
					other.name+"/", other.boxes)...)
			}
		}
	}
	return clashes
}

// hallHits is each of some boxes, named under a prefix, that a part's box
// runs into.
func hallHits(part string, box maths.Box, prefix string,
	others map[string]maths.Box) []string {
	var hits []string
	for path, other := range others {
		if hallOverlap(box, other) {
			hits = append(hits, fmt.Sprintf("%s runs into %s%s", part,
				prefix, path))
		}
	}
	return hits
}

// hallInside is whether a box lies inside the hall's room.
func hallInside(box maths.Box) bool {
	return box.Min.X >= hallRoom.Min.X && box.Max.X <= hallRoom.Max.X &&
		box.Min.Y >= hallRoom.Min.Y && box.Max.Y <= hallRoom.Max.Y &&
		box.Min.Z >= hallRoom.Min.Z && box.Max.Z <= hallRoom.Max.Z
}

// hallOverlap is whether two boxes run into each other by more than a
// touch along every axis.
func hallOverlap(a, b maths.Box) bool {
	return a.Min.X < b.Max.X-hallTouch && b.Min.X < a.Max.X-hallTouch &&
		a.Min.Y < b.Max.Y-hallTouch && b.Min.Y < a.Max.Y-hallTouch &&
		a.Min.Z < b.Max.Z-hallTouch && b.Min.Z < a.Max.Z-hallTouch
}
