package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// floatGlassSource is where the float glass finish's numbers come from.
// They were recalled, not read, when it was written: nothing could be
// fetched. The papers and the data sheet are where to check them.
const floatGlassSource = "soda-lime float glass: its index about 1.52 " +
	"across the visible, as M. Rubin measured it, Optical properties of " +
	"soda lime silica glasses, Solar Energy Materials 12, 275-288 (1985); " +
	"a clear 4 mm pane passing about 0.90 of daylight and mirroring about " +
	"0.08, as Pilkington's data sheet for Optifloat Clear gives it; its " +
	"extinction split over the colours picked to the green of a pane's " +
	"edge, iron's Fe2+ band in the near infrared taking red most and its " +
	"Fe3+ band near 380 nm taking blue; recalled, not read"

// floatGlassIndex is soda-lime float glass's refractive index in the
// visible, about 1.52 (Rubin, 1985): face on, Fresnel mirrors 0.043 of
// the light at each face, more as the light comes in more glancing.
const floatGlassIndex = 1.52

// floatGlassExtinction is what a metre of clear float glass takes of red,
// green and blue light. A 4 mm pane passes 0.90 of daylight, 0.92 past
// its faces, so 0.978 inside: 5.5 a metre to the eye, these weighed as
// the eye weighs them; the split by colour picked, green taken least.
var floatGlassExtinction = maths.RGB(8, 4.5, 6)

// assemblyMetre is how many metres an assembly's unit is: an assembly
// is written in metres, and the sets that stand one take a metre to a
// world unit.
const assemblyMetre = 1

// dressGlass puts the float glass finish among an assembly's finishes: a
// pane of clear dielectric of float glass's index and extinction, every
// face mirroring by Fresnel, which lets a lamp's light straight through
// it; or says why it cannot be made.
func dressGlass(finishes looks) error {
	medium, err := thing.NewClearMedium("float glass", floatGlassExtinction,
		assemblyMetre)
	if err != nil {
		return err
	}
	finishes[mechanismFloatGlass] = &thing.Material{Name: "float glass",
		Source: floatGlassSource, Gloss: 1, Index: floatGlassIndex,
		Through: 1, Pane: true, ClearMedium: medium}
	return nil
}
