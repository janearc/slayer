package manufacture

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/swatches"
	"github.com/janearc/slayer/scene/texture"
	"github.com/janearc/slayer/scene/thing"
)

// woodNear is how near two worked colours must agree: picked, far under
// what a screen shows.
const woodNear = 1e-12

// floorBoard is a board of the hall's floor, 0.2 m by 2.9 m by 22 mm.
var floorBoard = mechanismSolid{Kind: "box", Finish: "oiled-oak",
	Size: [3]float64{0.197, 2.897, 0.022}}

// TestWoodFinishesMatchTheirCitedColours saws each measured wood and
// finds its colour the Lab its paper printed, typed here from the paper,
// its rings averaging to that colour, and its source cited. Oiled oak is
// darker and warmer than unfinished, as the paper found. The anti-test:
// the old picked Oak swatch is not unfinished oak's measured colour.
func TestWoodFinishesMatchTheirCitedColours(t *testing.T) {
	cited := map[string][3]float64{
		"oak":         {63.3, 8.03, 23.42},
		"oiled-oak":   {50.56, 12.2, 25.97},
		"steamed-oak": {47.5, 9.4, 17.1},
	}
	worn := map[string]*thing.Material{}
	for name, lab := range cited {
		look := oaks[name].sawn(floorBoard)
		want := swatches.Light(swatches.Lab(lab[0], lab[1], lab[2]))
		rings := look.Texture.(texture.Wood).Average()
		if !lightNear(look.Colour, want) || !lightNear(rings, want) {
			t.Fatalf("%s wears %v, its rings %v, not its cited %v", name,
				look.Colour, rings, want)
		}
		if !strings.Contains(look.Source, "(20") {
			t.Fatalf("%s cites no paper: %q", name, look.Source)
		}
		worn[name] = look
	}
	bare, oiled := worn["oak"].Colour, worn["oiled-oak"].Colour
	deeper := oiled.Luminance() < bare.Luminance()
	if warmer := oiled.R/oiled.B > bare.R/bare.B; !deeper || !warmer {
		t.Fatalf("oiled oak %v is not deeper and warmer than bare %v",
			oiled, bare)
	}
	if lightNear(bare, swatches.Light(swatches.Oak)) {
		t.Fatal("unfinished oak is still the picked swatch")
	}
}

// lightNear is whether two lights agree in each colour.
func lightNear(a, b maths.Light) bool {
	return math.Abs(a.R-b.R) < woodNear && math.Abs(a.G-b.G) < woodNear &&
		math.Abs(a.B-b.B) < woodNear
}

// TestBoardsVaryWithinTheirSpreadBySeed draws three hundred oiled boards
// and finds each within its finish's spread, an even draw of the measured
// deviation, the deviation of all of them near it, and the same boards
// from the same seed. The hall's floor, made, is boards of many tones,
// the same twice. The anti-test: weathered oak, with no spread, is one.
func TestBoardsVaryWithinTheirSpreadBySeed(t *testing.T) {
	oiled := oaks["oiled-oak"]
	var sum, squares float64
	const count = 300
	for part := range count {
		board := oiled.board(sow(1), part)
		for channel, value := range board.lab {
			bound := uniformWidth*oiled.spread[channel] + woodNear
			if math.Abs(value-oiled.lab[channel]) > bound {
				t.Fatalf("board %d strays %v in %d, past %v", part,
					value-oiled.lab[channel], channel, bound)
			}
		}
		if again := oiled.board(sow(1), part); again != board {
			t.Fatalf("board %d is not the same from the same seed", part)
		}
		sum += board.lab[0]
		squares += board.lab[0] * board.lab[0]
	}
	deviation := math.Sqrt(squares/count - sum*sum/count/count)
	if math.Abs(deviation/oiled.spread[0]-1) > .25 {
		t.Fatalf("boards' lightness deviates %v, the paper's %v", deviation,
			oiled.spread[0])
	}
	if oiled.board(sow(1), 0).lab == oiled.board(sow(2), 0).lab {
		t.Fatal("a second seed drew the same board")
	}
	if tones := hallFloorTones(t); tones < 200 {
		t.Fatalf("the hall's floor has %d tones", tones)
	}
	grey := oaks["weathered-oak"]
	if grey.board(sow(1), 3).colour() != grey.board(sow(1), 4).colour() {
		t.Fatal("weathered oak, with no spread, drew two tones")
	}
}

// hallFloorTones makes the hall's oak twice from one seed and counts the
// floor's tones, failing if the two makings differ.
func hallFloorTones(t *testing.T) int {
	const file = "../testdata/stillhouse-hall/stillhouse-hall.yaml"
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
	first, err := view.madeAt(sow(1), "quick")
	second, again := view.madeAt(sow(1), "quick")
	if err != nil || again != nil {
		t.Fatal(err, again)
	}
	tones := map[maths.Light]bool{}
	for index, part := range view.parts {
		colour := first.native[index].Material.Colour
		if colour != second.native[index].Material.Colour {
			t.Fatalf("%s differs between two makings", part.path)
		}
		if strings.Contains(part.path, "/floor/") {
			tones[colour] = true
		}
	}
	return len(tones)
}

// TestOiledFloorMirrorsMoreAtAGlance finds an oiled board mirroring
// strongly at 85 degrees from its normal and hardly face on, and its
// mirror at 60 degrees the 2.85 gloss units the paper's meter read: that
// share of the black glass of index 1.567, ISO 2813's. The anti-test:
// unfinished oak, a share of Schlick's mirror, mirrors less at a glance
// and more face on.
func TestOiledFloorMirrorsMoreAtAGlance(t *testing.T) {
	oiled := oaks["oiled-oak"].board(sow(1), 0).sawn(floorBoard)
	glance, facing := math.Cos(85*maths.Degree), 1.0
	if !(oiled.Reflects(glance).R > .3 && oiled.Reflects(facing).R < 1e-3) {
		t.Fatalf("oiled oak mirrors %v at a glance and %v face on",
			oiled.Reflects(glance).R, oiled.Reflects(facing).R)
	}
	meter := oiled.Mirrors(.5) / maths.Fresnel(.5, 1.567) * 100
	if math.Abs(meter-2.85) > 1e-9 {
		t.Fatalf("oiled oak reads %v gloss units, not the paper's 2.85", meter)
	}
	bare := oaks["oak"].sawn(floorBoard)
	if !(bare.Reflects(glance).R < oiled.Reflects(glance).R &&
		bare.Reflects(facing).R > oiled.Reflects(facing).R) {
		t.Fatalf("bare oak mirrors %v at a glance and %v face on",
			bare.Reflects(glance).R, bare.Reflects(facing).R)
	}
}
