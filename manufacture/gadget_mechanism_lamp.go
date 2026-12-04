package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/swatches"
	"github.com/janearc/slayer/scene/thing"
)

// A part of an assembly may carry a lamp: a black body at a heat, shining
// every way from the part's middle. The part then wears glass that glows
// with the lamp's light, in place of its finish. A lamp stands still: one
// on a joint, or under one, is refused, as is one on a part too thin.
//
// A lamp's watts are its strength in the kit's relative light, not a
// power: lampLuminance of luminance at a metre a watt, never scaled by a
// picture's exposure, so that the glass and the light keep one ratio.
//
// A lamp may give its strength in candela instead, a luminous intensity
// as a candle's is measured: then it is a light of watts a steradian,
// scaled by the picture's exposure as the sun is, and its part is a
// flame as bright as that light spread over it (lamp_candela.go).

// mechanismLamp is a lamp a part carries: the heat of its black body, in
// kelvin, and its strength, in watts of the kit's relative light or in
// candela, one of the two.
type mechanismLamp struct {
	Kelvin  float64 `yaml:"kelvin"`
	Watts   float64 `yaml:"watts,omitempty"`
	Candela float64 `yaml:"candela,omitempty"`
}

// lampGlassKey is a lamp and how near its glass is to it, in metres:
// what one glass is made for, and shared by every part that has them.
type lampGlassKey struct {
	lamp mechanismLamp
	near float64
}

const (
	// lampColdest is the coolest a lamp may burn, in kelvin: a candle's
	// flame is about 1900, and nothing much below 1000 gives light.
	lampColdest = 1000
	// lampHottest is the hottest a lamp may burn, in kelvin: the blue of
	// a clear north sky is about 10000.
	lampHottest = 10000
	// lampMostWatts is the most watts a lamp may say: a large
	// floodlight's number. The watts are relative light, so this bounds
	// a number, not a power: luminance 500 at a metre.
	lampMostWatts = 5000
	// lampLuminance is the luminance at a metre, in the kit's relative
	// light, that each watt of a lamp gives: picked, so that a forty watt
	// bulb is a luminance of four, as the warm lamps of the retail rooms
	// are. It is not scaled by exposure.
	lampLuminance = .1
	// glassHaze is the share of the light falling on a clear lamp's glass
	// from inside that the glass sends on as a glow of its own: picked
	// and not yet tuned. A forty watt bulb 64 mm across then glows 2.5.
	glassHaze = .002
	// lampThinnest is the least a lamp's solid may measure across its
	// narrowest side, in metres, as it stands in the assembly: a small
	// festoon bulb's 2 cm. The glow goes as one over that squared, so a
	// cord a few millimetres thick would glow a hundred times a bulb.
	lampThinnest = .02
	// lampGloss is how much a lamp's glass shines: picked, as glass.
	lampGloss = .6
)

// lampGlass is the colour of a lamp's glass to light from outside it:
// none. Clear glass passes or mirrors what falls on it and scatters next
// to nothing, so its brightness is its own lamp's glow and what its gloss
// mirrors, and a bulb glows alike alone or among others.
var lampGlass = maths.Grey(0)

// errMovingLamp is why a lamp on a moving part is refused: its light is
// placed once, where the part stands at rest.
var errMovingLamp = errors.New("a lamp cannot move: it is on a joint " +
	"or under one")

// checkLamp is why a part's lamp cannot be: none to shine from, or a heat
// or a power out of range. A part with no lamp is fine.
func (node mechanismNode) checkLamp() error {
	if node.Lamp == nil {
		return nil
	}
	if node.Solid == nil {
		return errors.New("a lamp needs a solid to shine from")
	}
	return node.Lamp.validate()
}

// checkPlaced is why a part's lamp cannot stand where its chain of frames
// puts it: the part moves, or its solid stands too thin there. A part
// with no lamp is fine. checkLamp has already found the lamp a solid.
func (node mechanismNode) checkPlaced(moves bool,
	chain []mechanismFrame) error {
	if node.Lamp == nil {
		return nil
	}
	if moves {
		return errMovingLamp
	}
	if node.Lamp.Candela > 0 {
		// a flame glows its own light over its own size, so a thin one
		// is no brighter than its candela make it
		return nil
	}
	return node.Solid.checkThin(restStretch(mechanismMotion(chain)))
}

// checkThin is why a lamp cannot be on a solid standing stretch times its
// own size: it is narrower than lampThinnest, or nothing.
func (solid mechanismSolid) checkThin(stretch float64) error {
	_, near, _ := solid.heart()
	if across := 2 * near * stretch; !(across >= lampThinnest) {
		return fmt.Errorf("a lamp's solid must be at least %g m across "+
			"at its narrowest, and this is %.4g m", lampThinnest, across)
	}
	return nil
}

// restStretch is how much a part's place at rest scales its own lengths.
func restStretch(motion thing.Motion) float64 {
	rest := motion.At(0)
	return rest.Out(maths.XAxis).Sub(rest.Out(maths.Vec{})).Len()
}

// validate is why a lamp's heat or strength is out of range, or nothing.
func (lamp mechanismLamp) validate() error {
	if !(lamp.Kelvin >= lampColdest && lamp.Kelvin <= lampHottest) {
		return fmt.Errorf("a lamp's kelvin must be from %d to %d",
			lampColdest, lampHottest)
	}
	if lamp.Candela != 0 || lamp.Watts == 0 {
		return lamp.validCandela()
	}
	if !(lamp.Watts > 0 && lamp.Watts <= lampMostWatts) {
		return fmt.Errorf("a lamp's watts must be above 0 and at most %d",
			lampMostWatts)
	}
	return nil
}

// luminance is the lamp's luminance at a metre in the kit's relative light.
func (lamp mechanismLamp) luminance() float64 {
	return lamp.Watts * lampLuminance
}

// light is the lamp's light: a black body of its heat, shining every way,
// its strength given in the kit's relative light, as a set's lamp is, so
// that its glass, whose glow is in that light too, keeps to it at any
// exposure.
func (lamp mechanismLamp) light() (light, error) {
	if lamp.Candela > 0 {
		return lamp.candleLight()
	}
	return newRelativeLight(measure.Kelvin(lamp.Kelvin), lamp.luminance())
}

// glass is what a lamp's glass looks like, near metres from the lamp. The
// lamp's light falls on it as its luminance over near squared; the glass
// sends glassHaze of that on, spread as a matte surface spreads it, over
// pi. So a stronger lamp glows brighter and a hotter one whiter.
func (lamp mechanismLamp) glass(near float64) *thing.Material {
	glow := glassHaze * lamp.luminance() / (math.Pi * near * near)
	return &thing.Material{
		Name:   fmt.Sprintf("lamp glass %.0fK %gW", lamp.Kelvin, lamp.Watts),
		Colour: lampGlass, Gloss: lampGloss,
		Glow: swatches.Light(swatch.Planckian(lamp.Kelvin)).Scale(glow)}
}

// heart is where in a solid, in its own space, a lamp it carries shines
// from, how near its surface comes to there, and how far it reaches: a
// bulb's from the middle of its globe, every other solid's from the
// middle of the box it fills.
func (solid mechanismSolid) heart() (middle maths.Vec, near, far float64) {
	box := mechanismPart{solid: solid}.swept()
	half := box.Max.Sub(box.Min).Scale(midway)
	middle = box.Min.Add(half)
	near = min(half.X, half.Y, half.Z)
	if solid.Kind == "bulb" {
		middle, near = maths.V(0, 0, solid.Radius), solid.Radius
	}
	for _, corner := range mechanismBoxCorners(box) {
		far = max(far, corner.Sub(middle).Len())
	}
	return middle, near, far
}

// lighting is a good carrying the lamp a part carries, and the glass the
// part wears for it. The light stands at the part's middle where the part
// stands at rest, and starts past the part's own surface, so the glass
// does not shade it. Glasses are kept, one a lamp and size.
func (part mechanismPart) lighting(made good,
	glasses map[lampGlassKey]*thing.Material) (good, *thing.Material, error) {
	shining, err := part.lamp.light()
	if err != nil {
		return good{}, nil, err
	}
	middle, near, far := part.solid.heart()
	rest, stretch := part.motion.At(0), restStretch(part.motion)
	key := lampGlassKey{lamp: *part.lamp, near: near * stretch}
	if glasses[key] == nil {
		if glasses[key], err = part.lamp.worn(key.near); err != nil {
			return good{}, nil, err
		}
	}
	made = made.lit(shining, rest.Out(middle), maths.Up,
		measure.Metres(far*stretch))
	return made, glasses[key], nil
}

const (
	// bulbNeck is a bulb's neck across, as a share of its globe across: an
	// Edison screw's 26 mm under an A19's 60 mm globe. Recalled.
	bulbNeck = .44
	// bulbShoulder is how far past its waist, toward the neck, a bulb's
	// globe stays round before it draws in, in radians: picked by eye.
	bulbShoulder = math.Pi / 4
	// bulbArc is how many rows the round of the globe is cut into: picked.
	bulbArc = 16
	// bulbDraw is how many rows the drawn-out neck is cut into: picked.
	bulbDraw = 8
	// bulbAround is the fewest sides a bulb is cut into: picked.
	bulbAround = 24
	// bulbShortest is the shortest a bulb may be, in its radii: a globe
	// and the start of a neck.
	bulbShortest = 2
	// bulbLongest is the longest a bulb may be, in its radii: a long
	// tubular lamp's.
	bulbLongest = 6
)

// validBulb is whether a bulb's radius and length make one: a globe with
// a neck, and nothing a bulb does not take.
func (solid mechanismSolid) validBulb() bool {
	sized := func(v float64) bool { return v >= .00001 && v <= 1000 }
	return sized(solid.Radius) && sized(solid.Length) &&
		solid.Length >= bulbShortest*solid.Radius &&
		solid.Length <= bulbLongest*solid.Radius &&
		solid.Size == [3]float64{} && solid.Bore == 0 &&
		solid.Taper == 0 && solid.SweepDeg == 0
}

// bulb is a glass globe drawn out toward its neck, an Edison bulb's shape:
// round from its tip past its waist to its shoulder, then narrowing
// smoothly to a neck. Its axis is local Z, as for the other round
// mechanism solids: the tip at nought, the neck at its length.
func (solid mechanismSolid) bulb(fine cut) surface {
	radius, length := solid.Radius, solid.Length
	profile := make([][2]float64, 0, bulbArc+bulbDraw+2)
	sweep := math.Pi/2 + bulbShoulder
	for row := range bulbArc + 1 {
		sin, cos := math.Sincos(-math.Pi/2 + sweep*float64(row)/bulbArc)
		profile = append(profile, [2]float64{radius * cos, radius + radius*sin})
	}
	profile[0][0] = 0
	shoulder, neck := profile[bulbArc], bulbNeck*radius
	for row := 1; row <= bulbDraw; row++ {
		share := float64(row) / bulbDraw
		ease := midway - midway*math.Cos(math.Pi*share)
		profile = append(profile, [2]float64{
			shoulder[0] + (neck-shoulder[0])*ease,
			shoulder[1] + (length-shoulder[1])*share})
	}
	profile = append(profile, [2]float64{0, length})
	fine.around = max(fine.around, bulbAround)
	skin := (roundProfile{turnedProfile{points: profile}}).skin(fine)
	upright := maths.Rotation(maths.XAxis, math.Pi/2)
	return outwardMechanismSkin(
		skin.placed(maths.NewSubspace(maths.Vec{}, upright, 1)))
}
