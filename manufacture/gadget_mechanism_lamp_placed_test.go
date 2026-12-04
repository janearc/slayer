package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/janearc/slayer/film"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/swatches"
	"github.com/janearc/slayer/scene/thing"
	"github.com/janearc/slayer/trace"
)

// lampHead is a profile's head with no parts yet: what the placings
// below add their bulbs to.
const lampHead = `version: gadget-assembly/v1
name: lamp-placings
title: "Bulbs placed every way"
sources: ["https://en.wikipedia.org/wiki/Edison_screw"]
geometry-notes: "Bulbs turned, scaled and repeated, picked."
parts:
`

// lampNeckUp is a bulb hung neck up, as the study hangs them.
const lampNeckUp = "  - {id: bulb, at: [0.3, 2, 0.1], " +
	"rotate-deg: [-90, 0, 0], lamp: {kelvin: 2200, watts: 40}, " +
	lampBulb + "}\n"

// lampRow is a group turned and scaled, holding a repeat of bulbs that
// each turn a little more than the last, neck up.
const lampRow = `  - id: row
    at: [-1, 2, 0.5]
    rotate-deg: [20, 30, 0]
    scale: 2
    parts:
      - id: bulb
        at: [0, -0.2, 0]
        rotate-deg: [-90, 0, 0]
        repeat: {count: 4, step: [0.4, 0, 0.1], turn-deg: 15}
        lamp: {kelvin: 2200, watts: 40}
        ` + lampBulb + "\n"

// lampHeading is a scene's placement of an assembly turned on its heading,
// moved and scaled.
var lampHeading = maths.NewSubspace(maths.V(3, .5, -2),
	maths.Rotation(maths.YAxis, 40*maths.Degree), 1.5)

// lampPlacings are bulbs placed each way a lamp part can be: neck up, scaled,
// turned by the assembly's heading, and repeated in a turned, scaled group;
// with how much each stands larger than its own size.
var lampPlacings = []struct {
	name, parts string
	at          maths.Subspace
	stretch     float64
}{
	{"neck up", lampNeckUp, maths.NewSubspace(maths.Vec{}, maths.Identity,
		1), 1},
	{"scaled", strings.Replace(lampNeckUp, "lamp:", "scale: 1.5, lamp:", 1),
		maths.NewSubspace(maths.Vec{}, maths.Identity, 1), 1.5},
	{"heading", lampNeckUp, lampHeading, 1.5},
	{"repeated", lampRow, lampHeading, 3},
}

// glassCorners is the corners of each lamp's glass, in the order of the
// lamps, where the assembly's parts stand at rest and it stands at a place.
func glassCorners(t *testing.T, made good, at maths.Subspace) [][]maths.Vec {
	t.Helper()
	var glasses [][]maths.Vec
	for _, one := range made.native {
		if one.Material.Glow == (maths.Light{}) {
			continue
		}
		glass, ok := one.Shape.(*mesh.Mesh)
		if !ok {
			t.Fatalf("a lamp's glass is a %T", one.Shape)
		}
		rest, points := one.Motion.At(0), glass.Points()
		corners := make([]maths.Vec, 0, len(points))
		for _, corner := range points {
			corners = append(corners, at.Out(rest.Out(corner)))
		}
		glasses = append(glasses, corners)
	}
	return glasses
}

// centredIn is why a light is not at the middle of a bulb's globe of a
// radius, by the corners of its glass, or nothing. Every corner of the
// globe's round is the radius from its middle, and no corner is nearer.
func centredIn(light maths.Vec, corners []maths.Vec, radius float64) error {
	nearest, round := math.Inf(1), 0
	for _, corner := range corners {
		distance := corner.Sub(light).Len()
		nearest = min(nearest, distance)
		if math.Abs(distance-radius) <= lampTolerance*radius {
			round++
		}
	}
	if math.Abs(nearest-radius) > lampTolerance*radius ||
		round < bulbArc*bulbAround {
		return fmt.Errorf("nearest corner %v, want %v; %d corners on the "+
			"globe, want at least %d", nearest, radius, round,
			bulbArc*bulbAround)
	}
	return nil
}

// TestALampShinesFromItsGlobesMiddleHoweverPlaced places bulbs neck up,
// scaled, turned by the assembly's heading and repeated in a turned and
// scaled group, and finds every light at the middle of its own globe, as
// the corners of the glass itself say, and starting as far out as it is
// stretched. Its anti-test is a light that ignored the bulb's own turn.
func TestALampShinesFromItsGlobesMiddleHoweverPlaced(t *testing.T) {
	const radius, length = .032, .14
	reach := math.Sqrt(2*radius*radius + (length-radius)*(length-radius))
	for _, placing := range lampPlacings {
		made := madeLamps(t, lampHead+placing.parts)
		lights, err := PlaceLights(made.Descriptions(), placing.at)
		glasses := glassCorners(t, made, placing.at)
		if err != nil || len(lights) == 0 || len(lights) != len(glasses) {
			t.Fatalf("%s: %d lights, %d glasses, %v", placing.name,
				len(lights), len(glasses), err)
		}
		for index, light := range lights {
			if err := centredIn(light.At(), glasses[index],
				radius*placing.stretch); err != nil {
				t.Errorf("%s, light %d: %v", placing.name, index, err)
			}
			if beyond := light.Beyond().InMetres(); math.Abs(
				beyond-reach*placing.stretch) > lampTolerance {
				t.Errorf("%s, light %d starts %v out, want %v",
					placing.name, index, beyond, reach*placing.stretch)
			}
		}
	}
	made := madeLamps(t, lampHead+lampNeckUp)
	unturned := maths.V(.3, 2, .1+radius)
	if centredIn(unturned, glassCorners(t, made, maths.NewSubspace(
		maths.Vec{}, maths.Identity, 1))[0], radius) == nil {
		t.Error("a light that ignored the bulb's turn was taken as centred")
	}
}

// lampWorld is an assembly standing where it was made, with its lamps lit
// as black bodies of their luminance at a metre, and no sky.
func lampWorld(t *testing.T, made good) *thing.World {
	t.Helper()
	world := thing.NewWorld()
	still := maths.NewSubspace(maths.Vec{}, maths.Identity, 1)
	things, err := made.things(still)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range things {
		world.Add(one)
	}
	for _, one := range made.lights {
		kelvin, luminance, _ := one.made.Relative()
		world.Lamp(lampPoint{at: one.at, beyond: one.beyond.InMetres(),
			strength: swatches.Light(swatch.Planckian(kelvin)).Scale(
				luminance)})
	}
	return world
}

// lampPoint is a lamp lit here without emit, which the manufactory never
// calls: a strength of light at a metre from a place, falling by the
// inverse square, and none of it within beyond of the place.
type lampPoint struct {
	at       maths.Vec
	beyond   float64
	strength maths.Light
}

// Light is what reaches a point from the lamp: the way to the lamp, how
// far the light has come past beyond, and the light.
func (lamp lampPoint) Light(at, _ maths.Vec) (maths.Vec, float64,
	maths.Light) {
	toward := lamp.at.Sub(at)
	distance := toward.Len()
	if distance < lamp.beyond {
		return maths.Vec{}, 0, maths.Light{}
	}
	return toward.Scale(1 / distance), distance - lamp.beyond,
		lamp.strength.Scale(1 / (distance * distance))
}

// lampSeen is the light the middle of a small, narrow picture of a world
// gets, seen from one place toward another.
func lampSeen(t *testing.T, world *thing.World,
	from, to maths.Vec) maths.Light {
	t.Helper()
	const side = 9
	eye := maths.Subspace{Origin: from, Orientation: maths.LookAt(from, to)}
	drawn, err := trace.Render(world, eye, film.Pinhole{Wide: maths.Degree},
		0, side, side)
	if err != nil {
		t.Fatal(err)
	}
	return drawn.Pix[side/2*side+side/2].Light()
}

// TestOneBulbGlowsAsOneOfFive draws one bulb alone and the first of a row
// of five alike, seen from the side the row runs to, and finds its glass
// the same in both: the glow its own lamp gives it. Its anti-test is the
// beam above, which the lamps do light, brighter over five than over one.
func TestOneBulbGlowsAsOneOfFive(t *testing.T) {
	const shared = 1e-4
	repeat := "repeat: {count: 4, step: [0.5, 0, 0]}, "
	one := lampWorld(t, madeLamps(t,
		strings.Replace(lampAssembly, repeat, "", 1)))
	row := madeLamps(t, strings.Replace(lampAssembly, "count: 4",
		"count: 5", 1))
	five := lampWorld(t, row)
	globe, side := maths.V(.25, 1.8, .032), maths.V(1, 1.8, -1)
	single, among := lampSeen(t, one, side, globe),
		lampSeen(t, five, side, globe)
	if single.Luminance() <= 0 || math.Abs(among.Luminance()/
		single.Luminance()-1) > shared {
		t.Errorf("the glass reads %v alone and %v among five", single, among)
	}
	glow := row.native[1].Material.Glow.Luminance()
	if math.Abs(single.Luminance()/glow-1) > .1 {
		t.Errorf("the glass reads %v, its glow is %v", single.Luminance(),
			glow)
	}
	under, below := maths.V(.25, 1.95, 0), maths.V(.25, 1, -1)
	beamOne, beamFive := lampSeen(t, one, below, under),
		lampSeen(t, five, below, under)
	if !(beamFive.Luminance() > beamOne.Luminance()*(1+shared)) {
		t.Errorf("the beam reads %v over one bulb and %v over five",
			beamOne.Luminance(), beamFive.Luminance())
	}
	t.Logf("glass %v alone, %v among five, glow %v; beam %v, %v",
		single.Luminance(), among.Luminance(), glow, beamOne.Luminance(),
		beamFive.Luminance())
}
