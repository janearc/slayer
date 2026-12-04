package manufacture

import (
	"testing"

	"github.com/janearc/slayer/maths"
)

// basinKindNames are the kinds of the Tidal Basin that say their own box.
var basinKindNames = []string{"american-elm", "american-elm-autumn",
	"american-elm-bare", "basin-fine-turf", "basin-meadow", "brugmansia",
	"fallen-cherry-petals", "jacaranda", "japanese-wisteria",
	"jefferson-memorial", "mlk-memorial", "southern-indian-azalea",
	"star-magnolia", "washington-monument", "washington-monument-lit",
	"yoshino-blossom", "yoshino-cherry", "yoshino-cherry-autumn",
	"yoshino-cherry-bare"}

// basinSeeds is how many seeds each kind is made from to be measured.
const basinSeeds = 12

// TestBasinExtentsHoldWhatIsMade checks that each basin kind's declared
// box holds the thing it makes, from several seeds and at every detail
// the recipe draws.
func TestBasinExtentsHoldWhatIsMade(t *testing.T) {
	for _, name := range basinKindNames {
		row, err := kindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		for number := uint64(1); number <= basinSeeds; number++ {
			box, err := extentOf(row, sow(number))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			details := []string{""}
			if _, drawn := row.how.(madeAtDetail); drawn {
				details = []string{"quick", "demo", "hull"}
			}
			for _, detail := range details {
				made, err := basinMade(row.how, sow(number), detail)
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				actual := made.Bounds()
				if !holds(box, actual) {
					t.Errorf("%s seed %d %s: extent %+v does not hold %+v",
						name, number, detail, box, actual)
				}
			}
		}
	}
}

// TestBasinTreesKeepTheirExtentAcrossDetails checks that the boxes used
// by the catalogue are the boxes used by the planner, even when the
// hull drops branches or draws a different crown.
func TestBasinTreesKeepTheirExtentAcrossDetails(t *testing.T) {
	for _, name := range []string{"american-elm", "american-elm-autumn",
		"american-elm-bare", "yoshino-cherry", "yoshino-cherry-autumn",
		"yoshino-cherry-bare"} {
		t.Run(name, func(t *testing.T) {
			from := Sow(1)
			row, err := KindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			want, err := ExtentOf(row, from)
			if err != nil {
				t.Fatal(err)
			}
			for _, detail := range Complexities() {
				made, err := MakeWithComplexity(row, from, detail)
				if err != nil {
					t.Fatal(err)
				}
				if got, ok := made.FramingBounds(); !ok || got != want {
					t.Errorf("%s framing bounds = %+v, want %+v", detail, got, want)
				}
			}
		})
	}
}

// basinMade makes a recipe at a detail, or at its quick one where it
// has no detail to name.
func basinMade(how maker, from seed, detail string) (good, error) {
	if drawn, ok := how.(madeAtDetail); ok && detail != "" {
		return drawn.madeAt(from, detail)
	}
	return how.made(from)
}

// TestAnExtentThatIsTooSmallIsReported is the anti-test of the check: a
// box that leaves out part of what is made is not held to hold it.
func TestAnExtentThatIsTooSmallIsReported(t *testing.T) {
	made, err := yoshinoCherry{}.made(sow(1))
	if err != nil {
		t.Fatal(err)
	}
	small := maths.Box{Min: maths.V(-1, 0, -1), Max: maths.V(1, 1, 1)}
	if holds(small, made.Bounds()) {
		t.Error("a box a metre wide was said to hold a tree")
	}
	if !holds(made.Bounds(), made.Bounds()) {
		t.Error("a box did not hold itself")
	}
}
