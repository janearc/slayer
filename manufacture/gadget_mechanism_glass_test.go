package manufacture

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/janearc/slayer/maths"
)

// stillhousePanes is how many panes the stillhouse's glass has: seven in
// its west wall and three in its south gable.
const stillhousePanes = 10

// floatGlassFaceOn is what Fresnel mirrors of light square to a face of
// glass of index 1.52: ((1.52 - 1) / (1.52 + 1)) squared.
const floatGlassFaceOn = 0.04258

// floatGlassClose is how near floatGlassFaceOn the finish must mirror:
// picked, the rounding of its last digit and some.
const floatGlassClose = 1e-4

// glancingDegrees is a glancing way to a face, in degrees from its
// normal: picked.
const glancingDegrees = 80

// TestWindowsWearFloatGlass makes the stillhouse's glass and finds every
// pane in float glass, cited: a pane that lets light through, of index
// 1.52 and with its medium, mirroring 0.043 face on and more glancing.
// The anti-test: the cast housing finish is no pane.
func TestWindowsWearFloatGlass(t *testing.T) {
	const file = "../testdata/distillery/stillhouse-glass.yaml"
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
	made, err := view.madeAt(sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	if len(made.native) != stillhousePanes {
		t.Fatalf("the stillhouse has %d panes, want %d", len(made.native),
			stillhousePanes)
	}
	for _, pane := range made.native {
		look := pane.Material
		if !look.Pane || look.Through != 1 || look.Index != floatGlassIndex ||
			!look.ClearMedium.Defined() || !strings.Contains(look.Source,
			"Rubin") {
			t.Fatalf("a pane wears %+v, not cited float glass", look)
		}
	}
	glass := made.native[0].Material
	square := glass.SplitsBetween(1, glass.Dense())
	glancing := glass.SplitsBetween(math.Cos(glancingDegrees*maths.Degree),
		glass.Dense())
	if math.Abs(square-floatGlassFaceOn) > floatGlassClose {
		t.Errorf("face on the glass mirrors %v, want %v", square,
			floatGlassFaceOn)
	}
	if !(glancing > square) {
		t.Errorf("glancing the glass mirrors %v, face on %v", glancing, square)
	}
	finishes := gadgetFinishes()
	if err := dressGlass(finishes); err != nil {
		t.Fatal(err)
	}
	if finishes[gadgetCasting].Pane {
		t.Error("the cast housing became a pane")
	}
}
