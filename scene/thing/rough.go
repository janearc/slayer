package thing

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// roughnessSource is where a rough surface's mirror comes from: the
// scattering theory of a surface of random heights, and the meter whose
// reading says how rough a surface is.
const roughnessSource = "H. Davies, The reflection of electromagnetic " +
	"waves from a rough surface, Proc. IEE 101, 209 (1954); H. E. Bennett " +
	"and J. O. Porteus, Relation between surface roughness and specular " +
	"reflectance at normal incidence, J. Opt. Soc. Am. 51, 123-129 " +
	"(1961), doi 10.1364/JOSA.51.000123; the gloss scale of ISO 2813"

// The gloss meter's numbers, each defined by ISO 2813 and none chosen.
const (
	// glossStandard is defined: the refractive index, at the sodium D
	// line, of the polished black glass that reads a hundred units.
	glossStandard = 1.567
	// glossCosine is defined: the medium geometry's 60 degrees from the
	// normal, as a cosine.
	glossCosine = 0.5
	// glossFull is defined: the units the black glass reads.
	glossFull = 100
	// roughPhase is defined: 4 pi, the phase two paths a height apart
	// differ by, over the height and the wavelength.
	roughPhase = 4 * math.Pi
)

// mirrorWavelength is the one wavelength roughness is worked out at. It
// is read from picks.yaml.
var mirrorWavelength = pick("mirror-wavelength")

// RoughnessSource is where Bumps' fade and GlossRoughness come from.
func RoughnessSource() string { return roughnessSource }

// smoothShare is what a surface's roughness leaves of its mirror at a look
// of cosine cos: Davies's exp(-(4 pi sigma cos / lambda)^2), one for a
// smooth surface, falling fast face on and slowly at a glancing look.
func (material *Material) smoothShare(cos float64) float64 {
	phase := roughPhase * material.Bumps * cos / mirrorWavelength
	return math.Exp(-phase * phase)
}

// GlossRoughness is the Bumps that make a surface of the index read
// the units a 60 degree gloss meter read on it: its mirror at 60 degrees
// the units' share of the black glass's. It refuses units at or below
// nought, and more than the surface's own index can mirror when smooth.
func GlossRoughness(units, index float64) (float64, error) {
	smooth := &Material{Gloss: thingUnity, Index: index}
	standard := maths.Fresnel(glossCosine, glossStandard)
	share := units / glossFull * standard / smooth.Mirrors(glossCosine)
	if !(share > thingNought) || share > thingUnity {
		return thingNought, fmt.Errorf(
			"thing: %v gloss units is no rough surface of index %v",
			units, smooth.Dense())
	}
	return mirrorWavelength / (roughPhase * glossCosine) *
		math.Sqrt(-math.Log(share)), nil
}
