package primates

import (
	"math"

	"github.com/janearc/slayer/bioforms/pigment"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

// markScatter is one scatter of marks over a region of the native adult
// chart, its seed the scene seed mixed with a word that names the kind of
// mark.
func markScatter(seed, word uint64, spacing, radius, density, feather float64,
	region pigment.Mask) (pigment.Mask, error) {
	return pigment.NewScatter(pigment.Scatter{
		Seed: noise.Mix(seed ^ word), Spacing: spacing, Radius: radius,
		Density: density, Feather: feather, Region: region,
	})
}

// SkinMarks is the paint of the details study: freckles that gather in
// clusters over the cheeks, nose and outboard forearms, darker ones among
// them, and blemishes on the cheeks and forehead. With scarRake it adds
// three scratches on the left cheek. The scene seed supplies each mark.
func SkinMarks(seed uint64, scarRake bool) (pigment.Paint, error) {
	region := freckleRegion{clusters: pigment.Mottle{
		Seed: noise.Mix(seed ^ 0x636c757374657273), Scale: .022, Strength: 1,
	}}
	freckles, err := markScatter(seed, 0x667265636b6c6573, .0025, .00100, .67, .72, region)
	if err != nil {
		return pigment.Paint{}, err
	}
	darker, err := markScatter(seed, 0x7374726f6e676572, .0052, .00150, .48, .57, region)
	if err != nil {
		return pigment.Paint{}, err
	}
	blemishes, err := markScatter(seed, 0x626c656d697368, .017, .0050, .46, .80,
		blemishRegion{})
	if err != nil {
		return pigment.Paint{}, err
	}
	layers := []pigment.Layer{
		{Style: pigment.Blemish, Mask: blemishes, Colour: maths.RGB(.43, .20, .17), Opacity: .31},
		{Style: pigment.Freckle, Mask: freckles, Colour: maths.RGB(.64, .52, .43), Opacity: .49},
		{Style: pigment.Freckle, Mask: darker, Colour: maths.RGB(.54, .41, .32), Opacity: .73},
	}
	if scarRake {
		mark, err := cheekScar(seed)
		if err != nil {
			return pigment.Paint{}, err
		}
		layers = append(layers, mark)
	}
	return pigment.NewPaint(layers)
}

// cheekScar is three scratches. Its centre and axes register them with the
// outward curve of the left cheek in the canonical adult chart.
func cheekScar(seed uint64) (pigment.Layer, error) {
	mask, err := pigment.NewScarRake(pigment.ScarRake{
		Centre: maths.V(.046, 1.529, .062),
		Across: maths.V(.70, -.40, -.55), Along: maths.V(.32, .91, -.25),
		Seed: noise.Mix(seed ^ 0x636865656b736361), Count: 3,
		Length: .035, Spacing: .0048, Radius: .0016, Depth: .015,
	})
	return pigment.Layer{Style: pigment.Scar, Mask: mask, Colour: maths.RGB(.56, .26, .22), Opacity: .78}, err
}

// freckleRegion places clustered marks across the cheeks, nose and
// outboard forearms in the native adult chart.
type freckleRegion struct{ clusters pigment.Mottle }

// Coverage combines the anatomical region and the seeded clustering field.
func (region freckleRegion) Coverage(rest maths.Vec, footprint float64) float64 {
	x, y, z := math.Abs(rest.X), rest.Y, rest.Z
	front := maths.Smooth(.032, .059, z)
	cheek := maths.Smooth(1.518, 1.535, y) * (1 - maths.Smooth(1.549, 1.571, y))
	bridge := (1 - maths.Smooth(.014, .036, x)) * maths.Smooth(1.530, 1.543, y) *
		(1 - maths.Smooth(1.562, 1.585, y))
	forearm := maths.Smooth(.241, .268, x) * maths.Smooth(.820, .861, y) *
		(1 - maths.Smooth(1.051, 1.109, y))
	coverage := max(front*max(cheek, bridge), .44*forearm)
	if coverage == 0 {
		return 0
	}
	return coverage * min(1, max(0, .60+.90*region.clusters.At(rest, footprint)))
}

// blemishRegion confines blemishes to the cheeks and forehead.
type blemishRegion struct{}

// Coverage gives blemish coverage at a point in the native adult chart.
func (blemishRegion) Coverage(rest maths.Vec, _ float64) float64 {
	x, y, z := math.Abs(rest.X), rest.Y, rest.Z
	cheek := maths.Smooth(.022, .043, x) * maths.Smooth(1.510, 1.529, y) *
		(1 - maths.Smooth(1.550, 1.580, y))
	forehead := maths.Smooth(1.583, 1.604, y) * (1 - maths.Smooth(1.625, 1.654, y))
	return maths.Smooth(.034, .064, z) * max(cheek, .65*forehead)
}
