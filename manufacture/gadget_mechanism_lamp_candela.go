package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/celestial/bands"
	"github.com/janearc/celestial/measure"
	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/observer"
	"github.com/janearc/slayer/scene/swatches"
	"github.com/janearc/slayer/scene/thing"
)

// A candle is measured in candela: a candela is one 683rd of a watt a
// steradian of light at 540 THz, about 555 nm (the SI's definition).
// The kit weighs light by the 1931 observer (package observer), as the
// eye does, so a lamp of so many candela is the watts a steradian of
// its black body's light that the observer weighs as heavy as that many
// 683rds of a watt a steradian at 555 nm.
//
// That is its strength, which a picture scales by its exposure as it
// scales the sun.

const (
	// lumensPerWatt is how many lumens a watt of light at 540 THz is: 683,
	// by the SI's definition of the candela.
	lumensPerWatt = 683
	// candelaLine is the wavelength, in nanometres, of the light the
	// candela is defined by: 540 THz, 555 nm in air (recalled, 555.016).
	candelaLine = 555
	// lampMostCandela is the most candela a lamp may say: picked, about a
	// car's headlamp at the middle of its beam, far past any candle.
	lampMostCandela = 100_000
)

// errOneStrength is why a lamp that says both its watts and its candela,
// or neither, is refused.
var errOneStrength = fmt.Errorf("a lamp gives its strength in watts or "+
	"in candela, one of the two; candela above 0 and at most %d",
	lampMostCandela)

// validCandela is why a lamp's candela cannot be: it says watts too, or
// none, or a number out of range.
func (lamp mechanismLamp) validCandela() error {
	if lamp.Watts != 0 || !(lamp.Candela > 0 &&
		lamp.Candela <= lampMostCandela) {
		return errOneStrength
	}
	return nil
}

// weighed is a light's luminance to the kit's observer.
func weighed(light bands.Light) float64 {
	return maths.RGB(srgb.Light(observer.Swatch(light))).Luminance()
}

// summedBands is all the power of a light, band by band.
func summedBands(light bands.Light) float64 {
	first, last := light.Span()
	sum := 0.0
	for band := first; band <= last; band++ {
		sum += light.Power(band)
	}
	return sum
}

// candleStrength is the lamp's strength, in watts a steradian summed over
// the bands of its black body's light, from its candela.
func (lamp mechanismLamp) candleStrength() (float64, error) {
	spectrum := bands.Split(swatch.Blackbody(lamp.Kelvin))
	line := bands.Lines(map[float64]float64{candelaLine: 1})
	each, green := weighed(spectrum)/summedBands(spectrum), weighed(line)
	if !(each > 0) || !(green > 0) {
		return 0, errLight
	}
	return lamp.Candela * green / (lumensPerWatt * each), nil
}

// candleLight is the lamp of so many candela: its black body's light, its
// strength in watts a steradian every way round.
func (lamp mechanismLamp) candleLight() (light, error) {
	strength, err := lamp.candleStrength()
	if err != nil {
		return light{}, err
	}
	colour, err := newThermal(measure.Kelvin(lamp.Kelvin))
	if err != nil {
		return light{}, err
	}
	return newLight(colour, measure.Watts(strength*fullSphere), everyway{})
}

// fullSphere is the solid angle every way round, in steradians.
const fullSphere = 4 * math.Pi

// worn is what a lamp's part wears near metres from the lamp: a flame
// for a lamp of candela, glass for a lamp of watts.
func (lamp mechanismLamp) worn(near float64) (*thing.Material, error) {
	if lamp.Candela > 0 {
		return lamp.flame(near)
	}
	return lamp.glass(near), nil
}

// flame is what a flame of a lamp of candela looks like, near metres
// across its narrowest half: as bright as a ball of that radius that sent
// all the lamp's light, its intensity over pi near squared, in the kit's
// light before exposure, which staging puts it at (thing.Material.Exposed).
// It reflects nothing: a flame is light, not a surface.
func (lamp mechanismLamp) flame(near float64) (*thing.Material, error) {
	strength, err := lamp.candleStrength()
	if err != nil {
		return nil, err
	}
	spectrum := bands.Split(swatch.Blackbody(lamp.Kelvin))
	intensity := strength * weighed(spectrum) / summedBands(spectrum)
	glow := intensity / (math.Pi * near * near)
	return &thing.Material{
		Name:    fmt.Sprintf("flame %.0fK %gcd", lamp.Kelvin, lamp.Candela),
		Colour:  lampGlass,
		Exposed: true,
		Glow:    swatches.Light(swatch.Planckian(lamp.Kelvin)).Scale(glow)}, nil
}
