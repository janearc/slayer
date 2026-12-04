package primates

import "fmt"

// HumanChestControls applies optional chest edits to a human specification.
// Common applies to both sides before Left and Right override individual
// values. A nil field preserves the preceding value, including asymmetry.
// These are authored shape controls, not fitted anatomical measurements.
type HumanChestControls struct {
	Common, Left, Right ChestSideControls
}

// ChestSideControls uses canonical metres before stature scaling for lengths,
// radians for angles, and dimensionless values for fullness and pole length.
// AreolaRadius is the radius of the surface chart, not a measured diameter on
// the curved, posed surface. RootOutward and AreolaOutward are relative
// offsets, not absolute nipple-to-nipple distance. UpperFullness and
// LowerPoleLength do not specify an exact upper-to-lower pole ratio.
type ChestSideControls struct {
	Width, Projection, Height                 *float64
	AreolaRadius, PapillaRadius               *float64
	PapillaProjection                         *float64
	RootOutward, UpperFullness, LowerFullness *float64
	LowerPoleLength                           *float64
	AreolaOutward, AreolaUp                   *float64
	PapillaOutwardTilt, PapillaUpTilt         *float64
	WithoutAreola                             *bool
}

// WithChestControls returns an edited copy, or an error if its controls are
// incompatible with the anatomy or outside the constructor's study bounds.
// It does not alter the receiver on failure.
func (spec HumanSpec) WithChestControls(controls HumanChestControls) (HumanSpec, error) {
	applyChestSide(&spec.Torso.Left, &spec.Breasts.Left, controls.Common)
	applyChestSide(&spec.Torso.Right, &spec.Breasts.Right, controls.Common)
	applyChestSide(&spec.Torso.Left, &spec.Breasts.Left, controls.Left)
	applyChestSide(&spec.Torso.Right, &spec.Breasts.Right, controls.Right)
	if err := spec.check(); err != nil {
		return HumanSpec{}, fmt.Errorf("human chest controls: %w", err)
	}
	return spec, nil
}

// applyChestSide applies only explicitly authored overrides to the selected chest side.
func applyChestSide(side *Side, form *BreastSideForm, controls ChestSideControls) {
	set := func(dst *float64, src *float64) {
		if src != nil {
			*dst = *src
		}
	}
	set(&side.Width, controls.Width)
	set(&side.Projection, controls.Projection)
	set(&side.Height, controls.Height)
	set(&side.AreolaRadius, controls.AreolaRadius)
	set(&side.PapillaRadius, controls.PapillaRadius)
	set(&side.PapillaProjection, controls.PapillaProjection)
	set(&form.RootOutward, controls.RootOutward)
	set(&form.UpperFullness, controls.UpperFullness)
	set(&form.LowerFullness, controls.LowerFullness)
	set(&form.LowerPoleLength, controls.LowerPoleLength)
	set(&form.AreolaOutward, controls.AreolaOutward)
	set(&form.AreolaUp, controls.AreolaUp)
	set(&form.PapillaOutwardTilt, controls.PapillaOutwardTilt)
	set(&form.PapillaUpTilt, controls.PapillaUpTilt)
	if controls.WithoutAreola != nil {
		form.WithoutAreola = *controls.WithoutAreola
	}
}
