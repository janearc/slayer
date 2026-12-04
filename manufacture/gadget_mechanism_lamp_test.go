package manufacture

import (
	"math"
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

// lampAssembly is a beam with four bulbs hung under it from one repeat
// line, each a lamp of forty watts at 2200 kelvin. It has a drive so that
// the refusals below can put a lamp on a joint.
const lampAssembly = `version: gadget-assembly/v1
name: lamp-beam
title: "Bulbs under a beam"
sources: ["https://en.wikipedia.org/wiki/Edison_screw"]
geometry-notes: "A beam and four bulbs, picked."
drives:
  wind: {hz: 1}
parts:
  - {id: beam, at: [1, 2, 0], solid: {kind: box, finish: board, size: [2.2, 0.1, 0.1]}}
  - {id: bulb, at: [0.25, 1.8, 0], repeat: {count: 4, step: [0.5, 0, 0]}, lamp: {kelvin: 2200, watts: 40}, solid: {kind: bulb, finish: brass, radius: 0.032, length: 0.14}}
`

// lampTolerance is how near two lengths in metres, or two luminances, must
// be to be the same here.
const lampTolerance = 1e-9

// madeLamps is a profile read, chosen whole and made quick, or the test's
// end.
func madeLamps(t *testing.T, profile string) good {
	t.Helper()
	spec, err := readMechanism([]byte(profile))
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, "assembled")
	if err != nil {
		t.Fatal(err)
	}
	made, err := view.madeAt(sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestAssemblyLampsHangOneLightABulb reads a still profile with a repeated
// lamp and finds one light a bulb, at the middle of each bulb's globe,
// of the lamp's heat and luminance, starting past the bulb's own glass;
// and every bulb wearing one shared glowing glass while the beam does not.
func TestAssemblyLampsHangOneLightABulb(t *testing.T) {
	made := madeLamps(t, lampAssembly)
	const radius, length, step = .032, .14, .5
	if len(made.lights) != 4 {
		t.Fatalf("%d lights from four bulbs", len(made.lights))
	}
	reach := math.Sqrt(2*radius*radius + (length-radius)*(length-radius))
	for index, one := range made.lights {
		want := maths.V(.25+step*float64(index), 1.8, radius)
		if one.at.Sub(want).Len() > lampTolerance {
			t.Errorf("light %d at %v, want %v", index, one.at, want)
		}
		if math.Abs(one.beyond.InMetres()-reach) > lampTolerance {
			t.Errorf("light %d starts %v out, want %v", index,
				one.beyond.InMetres(), reach)
		}
		kelvin, luminance, relative := one.made.Relative()
		if kelvin != 2200 || math.Abs(luminance-4) > lampTolerance ||
			!relative {
			t.Errorf("light %d is %v K at %v, relative %v", index, kelvin,
				luminance, relative)
		}
	}
	placed, err := PlaceLights(made.Descriptions(),
		maths.NewSubspace(maths.V(10, 0, 0), maths.Identity, 1))
	if err != nil || len(placed) != 4 || placed[0].At().X != 10.25 {
		t.Fatalf("lights did not reach staging: %v %v", placed, err)
	}
	beam, first := made.native[0].Material, made.native[1].Material
	if beam.Glow != (maths.Light{}) || first.Glow == (maths.Light{}) ||
		first.Colour != lampGlass {
		t.Fatalf("beam glows %v; bulb glows %v in %v", beam.Glow,
			first.Glow, first.Colour)
	}
	for _, bulb := range made.native[2:] {
		if bulb.Material != first {
			t.Fatal("bulbs of one lamp and size wear different glass")
		}
	}
}

// TestAssemblyLampRefusals refuses a lamp on a joint, under one, on a part
// with no solid, of a heat or power out of range, or with a field a lamp
// does not have; and takes one at each edge of its ranges.
func TestAssemblyLampRefusals(t *testing.T) {
	const lamp = "lamp: {kelvin: 2200, watts: 40}"
	for _, no := range []struct{ old, new, reason string }{
		{"{id: bulb,", "{id: bulb, joint: {kind: spin, drive: wind},",
			"cannot move"},
		{"  - {id: bulb,", "  - id: arm\n    joint: {kind: spin, drive: " +
			"wind}\n    parts:\n    - {id: bulb,", "cannot move"},
		{"  - {id: bulb,", "  - id: socket\n    " + lamp + "\n    parts:\n" +
			"    - {id: bulb,", "needs a solid"},
		{"kelvin: 2200", "kelvin: 999", "kelvin must be"},
		{"kelvin: 2200", "kelvin: 10001", "kelvin must be"},
		{"kelvin: 2200", "kelvin: .nan", "kelvin must be"},
		{"watts: 40", "watts: 0", "one of the two"},
		{"watts: 40", "watts: -5", "watts must be"},
		{"watts: 40", "watts: 5001", "watts must be"},
		{", watts: 40", "", "one of the two"},
		{"watts: 40", "watts: 40, candela: 1", "one of the two"},
		{"watts: 40", "candela: 100001", "one of the two"},
		{"watts: 40}", "watts: 40, lumens: 400}", "field lumens not found"},
	} {
		changed := strings.Replace(lampAssembly, no.old, no.new, 1)
		if changed == lampAssembly {
			t.Fatal("invalid test case", no.old)
		}
		_, err := ReadGadgetAssembly("lamp.yaml", []byte(changed), "")
		if err == nil || !strings.Contains(err.Error(), no.reason) {
			t.Errorf("%s: want %q, got %v", no.new, no.reason, err)
		}
	}
	for _, edge := range []string{"kelvin: 1000, watts: 5000",
		"kelvin: 10000, watts: 0.001", "kelvin: 2200, candela: 100000"} {
		changed := strings.Replace(lampAssembly, "kelvin: 2200, watts: 40",
			edge, 1)
		if _, err := ReadGadgetAssembly("lamp.yaml", []byte(changed),
			""); err != nil {
			t.Errorf("%s refused: %v", edge, err)
		}
	}
}

// lampBulb is the bulb solid lampAssembly's lamps are on.
const lampBulb = "solid: {kind: bulb, finish: brass, radius: 0.032, " +
	"length: 0.14}"

// TestAThinLampIsRefusedByName refuses, at read time and naming the part,
// a lamp on a cord, on a bulb under 2 cm across, and on a bulb scaled
// below that; and takes a bulb just over it, and a box 3 cm thin.
func TestAThinLampIsRefusedByName(t *testing.T) {
	for _, thin := range []struct{ old, new string }{
		{lampBulb, "solid: {kind: cylinder, finish: dark, radius: 0.003, " +
			"length: 0.2}"},
		{"radius: 0.032, length: 0.14", "radius: 0.0099, length: 0.04"},
		{"lamp: {", "scale: 0.3, lamp: {"},
	} {
		changed := strings.Replace(lampAssembly, thin.old, thin.new, 1)
		_, err := ReadGadgetAssembly("lamp.yaml", []byte(changed), "")
		if err == nil || !strings.Contains(err.Error(), "bulb-1:") ||
			!strings.Contains(err.Error(), "at its narrowest") {
			t.Errorf("%s: want bulb-1 refused as thin, got %v", thin.new, err)
		}
	}
	for _, wide := range []string{
		"solid: {kind: bulb, finish: brass, radius: 0.0101, length: 0.04}",
		"solid: {kind: box, finish: board, size: [0.1, 0.03, 0.1]}",
	} {
		changed := strings.Replace(lampAssembly, lampBulb, wide, 1)
		if _, err := ReadGadgetAssembly("lamp.yaml", []byte(changed),
			""); err != nil {
			t.Errorf("%s refused: %v", wide, err)
		}
	}
}

// TestABoxLampShinesFromItsMiddle finds a box's lamp at the middle of the
// box, its glass as near as half the box's thinnest side and its light
// starting at the box's corners; and the box's glass glowing as the
// derivation says for that nearness.
func TestABoxLampShinesFromItsMiddle(t *testing.T) {
	const thick = .1
	box := mechanismSolid{Kind: "box", Finish: "board",
		Size: [3]float64{.2, thick, .4}}
	middle, near, far := box.heart()
	corner := math.Sqrt(.1*.1 + .05*.05 + .2*.2)
	if middle.Len() > lampTolerance || math.Abs(near-thick/2) >
		lampTolerance || math.Abs(far-corner) > lampTolerance {
		t.Fatalf("box lamp at %v, near %v, far %v", middle, near, far)
	}
	made := madeLamps(t, strings.Replace(lampAssembly, lampBulb,
		"solid: {kind: box, finish: board, size: [0.2, 0.1, 0.4]}", 1))
	for index, one := range made.lights {
		want := maths.V(.25+.5*float64(index), 1.8, 0)
		if one.at.Sub(want).Len() > lampTolerance ||
			math.Abs(one.beyond.InMetres()-corner) > lampTolerance {
			t.Errorf("light %d at %v from %v, want %v from %v", index,
				one.at, one.beyond.InMetres(), want, corner)
		}
	}
	glow := made.native[1].Material.Glow.Luminance()
	if want := glassHaze * 4 / (math.Pi * near * near); math.Abs(
		glow/want-1) > .02 {
		t.Errorf("box glass glows %v, want about %v", glow, want)
	}
}

// TestLampGlassGlowsWhiterHotterAndBrighterStronger checks the glass's
// glow: a hotter lamp's is bluer against its red, a stronger lamp's
// brighter in proportion, and a forty watt lamp's in a 64 mm globe is its
// derived luminance, glassHaze of four over pi times the radius squared.
func TestLampGlassGlowsWhiterHotterAndBrighterStronger(t *testing.T) {
	const near = .032
	warm := mechanismLamp{Kelvin: 2200, Watts: 40}.glass(near)
	hot := mechanismLamp{Kelvin: 4000, Watts: 40}.glass(near)
	strong := mechanismLamp{Kelvin: 2200, Watts: 60}.glass(near)
	if hot.Glow.B/hot.Glow.R <= warm.Glow.B/warm.Glow.R ||
		hot.Glow.G/hot.Glow.R <= warm.Glow.G/warm.Glow.R {
		t.Errorf("4000 K glows %v, no whiter than 2200 K's %v", hot.Glow,
			warm.Glow)
	}
	ratio := strong.Glow.Luminance() / warm.Glow.Luminance()
	if math.Abs(ratio-1.5) > lampTolerance {
		t.Errorf("sixty watts glow %v times forty's, want 1.5", ratio)
	}
	want := glassHaze * 4 / (math.Pi * near * near)
	if got := warm.Glow.Luminance(); math.Abs(got/want-1) > .02 {
		t.Errorf("forty watts glow %v, want about %v", got, want)
	}
	if warm.Colour != lampGlass {
		t.Errorf("glass is %v, want pale glass", warm.Colour)
	}
}

// TestBulbKeepsToItsBounds cuts a bulb the size of an ST64 and finds its
// every corner inside the box it says it sweeps, touching that box at its
// tip, neck and waist, and closed; and refuses a bulb too short, too long
// or with a bore.
func TestBulbKeepsToItsBounds(t *testing.T) {
	const radius, length, slack = .032, .14, 1e-9
	solid := mechanismSolid{Kind: "bulb", Finish: "brass", Radius: radius,
		Length: length}
	if err := solid.validate(); err != nil {
		t.Fatal(err)
	}
	box := mechanismPart{solid: solid}.swept()
	skin := solid.skin(cut{around: 24})
	low, high := maths.V(1, 1, 1), maths.V(-1, -1, -1)
	for _, corners := range skin {
		for _, corner := range corners {
			if !insideMechanismBound(box, corner) {
				t.Fatalf("corner %v outside %v", corner, box)
			}
			low = maths.V(min(low.X, corner.X), min(low.Y, corner.Y),
				min(low.Z, corner.Z))
			high = maths.V(max(high.X, corner.X), max(high.Y, corner.Y),
				max(high.Z, corner.Z))
		}
	}
	if math.Abs(low.Z) > slack || math.Abs(high.Z-length) > slack ||
		high.X < .99*radius || low.X > -.99*radius {
		t.Errorf("bulb spans %v to %v in %v", low, high, box)
	}
	ball := 4 * math.Pi * radius * radius * radius / 3
	if volume := geometry.Volume(skin); volume < .9*ball {
		t.Errorf("bulb holds %v, less than its globe's %v", volume, ball)
	}
	for _, wrong := range []mechanismSolid{
		{Kind: "bulb", Finish: "brass", Radius: radius, Length: 1.9 * radius},
		{Kind: "bulb", Finish: "brass", Radius: radius, Length: 7 * radius},
		{Kind: "bulb", Finish: "brass", Radius: radius, Length: length,
			Bore: .01},
	} {
		if err := wrong.validate(); err == nil {
			t.Errorf("accepted %+v", wrong)
		}
	}
}
