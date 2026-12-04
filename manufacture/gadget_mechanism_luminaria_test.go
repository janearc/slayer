package manufacture

import (
	"math"
	"strings"
	"testing"

	"github.com/janearc/celestial/bands"
	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/swatches"
)

// stairWithBags is a flight of ten treads, each 0.4 m deep and 0.15 m
// higher than the last, and over it a line of five small bags a metre
// apart along the treads' ends, each set at the flight's slope and told
// to settle on what is under it. Each bag is a group whose foot is its
// origin; its varying is said where a case puts it in.
const stairWithBags = `version: gadget-assembly/v1
name: bag-stair
title: "Bags settled on a stair"
sources: ["https://en.wikipedia.org/wiki/Luminaria"]
geometry-notes: "Picked: treads 0.4 m deep and 0.15 m high, bags a metre apart."
parts:
  - {id: tread, at: [0.2, -0.5, 0], repeat: {count: 10, step: [0.4, 0.15, 0]}, solid: {kind: box, finish: asphalt, size: [0.4, 1, 2.35]}}
  - id: bag
    at: [0.5, 0.3, 1.1]
    repeat: {count: 5, step: [0.8, 0.3, 0]}
    settle: {reach: 0.6}
    parts:
      - {id: sand, at: [0, 0.02, 0], solid: {kind: box, finish: sand, size: [0.15, 0.04, 0.09]}}
      - id: cuff
        at: [0, 0.2, 0.05]
        vary: {seed: 3, swing-deg: 20}
        parts:
          - {id: fold, at: [0, -0.025, 0], solid: {kind: box, finish: kraft-paper, size: [0.15, 0.05, 0.001]}}
`

// treadTop is the top of the tread a point along the stair stands over:
// the first's at nought, each 0.4 m on 0.15 m higher.
func treadTop(along float64) float64 {
	const deep, rise = .4, .15
	return math.Floor(along/deep) * rise
}

// stairView is a stair profile read and laid out whole, or the test's end.
func stairView(t *testing.T, profile string) mechanismView {
	t.Helper()
	spec, err := readMechanism([]byte(profile))
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, "assembled")
	if err != nil {
		t.Fatal(err)
	}
	return view
}

// partsNamed is where at rest the parts whose path ends in a name stand,
// and how they are turned, in the order laid out.
func partsNamed(view mechanismView, name string) []maths.Subspace {
	var found []maths.Subspace
	for _, part := range view.parts {
		if strings.HasSuffix(part.path, "/"+name) {
			found = append(found, part.motion.At(0))
		}
	}
	return found
}

// TestABagSettlesOnTheTreadUnderIt lays the line of bags over the stair
// and finds each bag's sand resting on the top of the tread under its
// foot, though the line runs at the flight's slope and not on its steps.
// The anti-test: the line lifted 2 m clear of the stair, past its reach,
// is refused, naming why.
func TestABagSettlesOnTheTreadUnderIt(t *testing.T) {
	const sandMiddle, tolerance = .02, 1e-9
	sands := partsNamed(stairView(t, stairWithBags), "sand")
	if len(sands) != 5 {
		t.Fatalf("%d bags of five", len(sands))
	}
	for index, sand := range sands {
		middle := sand.Out(maths.Vec{})
		want := treadTop(middle.X) + sandMiddle
		if math.Abs(middle.Y-want) > tolerance {
			t.Errorf("bag %d's sand stands at %.4f over a tread whose "+
				"top is %.4f", index+1, middle.Y-sandMiddle, want-sandMiddle)
		}
	}
	lifted := strings.Replace(stairWithBags, "at: [0.5, 0.3, 1.1]",
		"at: [0.5, 2.3, 1.1]", 1)
	spec, err := readMechanism([]byte(lifted))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mechanismSelection(spec, "assembled"); err == nil ||
		!strings.Contains(err.Error(), "nothing to settle on") {
		t.Errorf("a line with nothing under it settled: %v", err)
	}
}

// TestVariedBagsDifferAndAreTheSameEachTime varies the bags by a seed and
// finds every bag turned its own way, its foot where it was put, the
// same each time the profile is read; a cuff swung out at its foot and
// not in; and a variation past its bounds refused.
func TestVariedBagsDifferAndAreTheSameEachTime(t *testing.T) {
	varied := strings.Replace(stairWithBags, "settle: {reach: 0.6}",
		"settle: {reach: 0.6}\n    vary: {seed: 7, turn-deg: 8, "+
			"lean-deg: 3, size: 0.08}", 1)
	plain := partsNamed(stairView(t, stairWithBags), "sand")
	first := partsNamed(stairView(t, varied), "sand")
	again := partsNamed(stairView(t, varied), "sand")
	for index := range first {
		if first[index] != again[index] {
			t.Errorf("bag %d is varied otherwise when read again", index+1)
		}
		if first[index].Orientation == plain[index].Orientation {
			t.Errorf("bag %d is not turned by its variation", index+1)
		}
		for other := range index {
			if first[index].Orientation == first[other].Orientation {
				t.Errorf("bags %d and %d are turned alike", other+1, index+1)
			}
		}
	}
	for index, fold := range partsNamed(stairView(t, stairWithBags), "fold") {
		top, foot := fold.Out(maths.V(0, .025, 0)), fold.Out(maths.V(0,
			-.025, 0))
		if !(foot.Z > top.Z) {
			t.Errorf("cuff %d swings in at its foot: %v under %v", index+1,
				foot, top)
		}
	}
	spec, err := readMechanism([]byte(strings.Replace(varied,
		"lean-deg: 3", "lean-deg: 91", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mechanismSelection(spec, "assembled"); err == nil {
		t.Error("a lean of 91 degrees was taken")
	}
}

// candle is a flame of one candela at 1850 kelvin, a paraffin candle's,
// on a small bulb 1 cm across, under a joint-free still profile.
const candle = `version: gadget-assembly/v1
name: candle
title: "A candle flame"
sources: ["https://en.wikipedia.org/wiki/Candela"]
geometry-notes: "A flame 1 cm across, picked."
parts:
  - {id: flame, at: [0, 0.1, 0], rotate-deg: [-90, 0, 0], lamp: {kelvin: 1850, candela: 1}, solid: {kind: bulb, finish: wax, radius: 0.005, length: 0.025}}
`

// TestACandleOfOneCandelaIsOneCandela makes a flame of one candela and
// finds its light, weighed by the observer as the eye weighs it and
// against 555 nm, one candela; not in the kit's relative light; its flame
// glowing that light over its own size, before exposure, and reflecting
// nothing; and though thinner than a lamp of watts may be, not refused.
// The anti-tests: a lamp saying watts and candela, or neither, or too
// many candela, is refused.
func TestACandleOfOneCandelaIsOneCandela(t *testing.T) {
	const radius, tolerance = .005, 1e-9
	made := madeLamps(t, candle)
	if len(made.lights) != 1 {
		t.Fatalf("%d lights from one candle", len(made.lights))
	}
	shining := made.lights[0].made
	if _, _, relative := shining.Relative(); relative {
		t.Error("a lamp of candela is in the kit's relative light")
	}
	spectrum := shining.Bands()
	weighing := weighed(spectrum) / summedBands(spectrum)
	green := weighed(bands.Lines(map[float64]float64{candelaLine: 1}))
	got := lumensPerWatt * shining.Strength() * weighing / green
	if math.Abs(got-1) > tolerance {
		t.Errorf("the candle is %.9g candela, not one", got)
	}
	flame := made.native[0].Material
	glow := shining.Strength() * weighing / (math.Pi * radius * radius)
	// the kit's black body's colour is about a luminance of one, to its
	// own rounding; the flame is that colour times its worked glow
	want := swatches.Light(swatch.Planckian(1850)).Scale(glow)
	if !flame.Exposed || flame.Colour != (maths.Light{}) ||
		!nearColour(flame.Glow, want, 1e-9*glow) {
		t.Errorf("the flame glows %v, exposed %v, want %v", flame.Glow,
			flame.Exposed, want)
	}
	for _, wrong := range []string{"{kelvin: 1850}",
		"{kelvin: 1850, candela: 1, watts: 4}",
		"{kelvin: 1850, candela: 200000}"} {
		profile := strings.Replace(candle, "{kelvin: 1850, candela: 1}",
			wrong, 1)
		spec, err := readMechanism([]byte(profile))
		if err == nil {
			_, err = mechanismSelection(spec, "assembled")
		}
		if err == nil {
			t.Errorf("a lamp of %q was taken", wrong)
		}
	}
}

// TestKraftPaperPassesLightAndGlowsNot finds the kraft paper finish a
// sheet that lets some of each colour through, reflecting and passing no
// more than all of it between them, opaque to the eye, and glowing by
// nothing of its own.
func TestKraftPaperPassesLightAndGlowsNot(t *testing.T) {
	finishes := looks{}
	dressPaper(finishes)
	paper := finishes[mechanismKraftPaper]
	if !paper.Sheeted() || paper.Through != 0 {
		t.Fatalf("kraft paper is a sheet %v, lets the eye through %v",
			paper.Sheeted(), paper.Through)
	}
	if paper.Glow != (maths.Light{}) || paper.Exposed {
		t.Errorf("kraft paper glows %v", paper.Glow)
	}
	for _, both := range [][2]float64{
		{paper.Colour.R, paper.Sheet.R}, {paper.Colour.G, paper.Sheet.G},
		{paper.Colour.B, paper.Sheet.B},
	} {
		if !(both[1] > 0) || both[0]+both[1] > 1 {
			t.Errorf("kraft paper reflects %v and lets %v", paper.Colour,
				paper.Sheet)
		}
	}
}

// nearColour is whether two colours agree in each channel within a
// tolerance.
func nearColour(got, want maths.Light, tolerance float64) bool {
	return math.Abs(got.R-want.R) <= tolerance &&
		math.Abs(got.G-want.G) <= tolerance &&
		math.Abs(got.B-want.B) <= tolerance
}
