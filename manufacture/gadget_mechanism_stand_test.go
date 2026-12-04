package manufacture

import (
	"fmt"
	"os"
	"testing"

	"github.com/janearc/slayer/maths"
)

// TestTurnedSolidsStandUpWhenTurnedUp turns a tall thin profile, its
// height along its own z as every round solid's is, in a group turned
// -90 degrees about x, rotate-deg [-90, 0, 0], and finds it taller than
// wide in the assembly, whose y is up: as the arbor's posts, 2.6 m of
// size y, stand. The anti-test: unturned, it lies along z.
func TestTurnedSolidsStandUpWhenTurnedUp(t *testing.T) {
	const upright = `version: gadget-assembly/v1
name: upright
title: "a tall thin turned solid"
sources: ["https://en.wikipedia.org/wiki/Turning"]
geometry-notes: "picked"
parts:
  - id: group
    rotate-deg: [%s]
    parts:
      - id: post
        solid:
          kind: turned
          finish: steel
          profile: [[0, 0], [0.1, 0], [0.1, 3], [0, 3]]
`
	stood := standingBox(t, upright, "-90, 0, 0")
	if !(stood.Max.Y-stood.Min.Y > 2.9 && stood.Max.X-stood.Min.X < 0.3 &&
		stood.Max.Z-stood.Min.Z < 0.3 && stood.Min.Y > -0.01) {
		t.Errorf("turned up, the post fills %v, not 3 m up from the floor",
			stood)
	}
	lying := standingBox(t, upright, "0, 0, 0")
	if !(lying.Max.Z-lying.Min.Z > 2.9 && lying.Max.Y-lying.Min.Y < 0.3) {
		t.Errorf("unturned, the post fills %v, not 3 m along z", lying)
	}
}

// TestStillsStandAsStillsDo reads both stills and finds, in the
// assembly, whose y is up and z south: the pot on its firing ring, the
// neck above the pot, the lyne arm's top above the neck's, the condenser
// standing taller than it is wide, east of the pot, and the manway door
// on the pot's south side.
func TestStillsStandAsStillsDo(t *testing.T) {
	for _, file := range []string{"../testdata/distillery/wash-still.yaml",
		"../testdata/distillery/spirit-still.yaml"} {
		boxes := stillBoxes(t, file)
		pot, neck, arm := boxes["still/pot"], boxes["still/neck"],
			boxes["still/lyne-arm"]
		shell, door := boxes["still/condenser/shell"],
			boxes["still/manway/door"]
		if !(pot.Min.Y > 0 && pot.Max.Y-pot.Min.Y > 2 &&
			neck.Min.Y > pot.Max.Y-0.1 && arm.Max.Y > neck.Max.Y &&
			shell.Max.Y-shell.Min.Y > 3*(shell.Max.X-shell.Min.X) &&
			shell.Min.X > pot.Max.X && door.Min.Z > 0.8 &&
			door.Min.Y > pot.Min.Y) {
			t.Errorf("%s: pot %v, neck %v, lyne arm %v, condenser %v, "+
				"door %v", file, pot, neck, arm, shell, door)
		}
	}
}

// standingBox is the box an assembly of text, its group turned by angles,
// fills.
func standingBox(t *testing.T, text, angles string) maths.Box {
	t.Helper()
	raw := []byte(fmt.Sprintf(text, angles))
	row, err := ReadGadgetAssembly("upright.yaml", raw, "")
	if err != nil {
		t.Fatal(err)
	}
	view, _, err := gadgetAssemblyView(row)
	if err != nil {
		t.Fatal(err)
	}
	return view.bounds
}

// stillBoxes is the box each part of a still fills in its assembly, by
// path.
func stillBoxes(t *testing.T, file string) map[string]maths.Box {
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
	boxes := map[string]maths.Box{}
	for _, part := range view.parts {
		boxes[part.path] = part.swept()
	}
	return boxes
}
