package carve

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// check refuses a spec that cannot be carved: dims that are not three whole
// numbers from one to 256, a palette entry that is not a paint and three
// bytes, no ops, an op that is not one fill or one carve of one shape, a
// paint missing or misplaced, and bands that are not low to high.
func (spec Spec) check() error {
	if len(spec.Dims) != axes {
		return fmt.Errorf("carve: dims is %v; it takes three, x, y and z",
			spec.Dims)
	}
	for _, side := range spec.Dims {
		if side < 1 || side > mostSide {
			return fmt.Errorf("carve: dims %v; each is from 1 to %d",
				spec.Dims, mostSide)
		}
	}
	if err := spec.checkPalette(); err != nil {
		return err
	}
	if len(spec.Ops) == 0 {
		return errors.New("carve: a spec with no ops makes nothing")
	}
	if spec.Keep != "" && spec.Keep != keepGrounded {
		return fmt.Errorf("carve: keep %q; it takes %s or is unsaid",
			spec.Keep, keepGrounded)
	}
	if spec.SurfaceTolerance != nil && (!(*spec.SurfaceTolerance >= 0) || math.IsInf(*spec.SurfaceTolerance, 0) || spec.Keep != "") {
		return errors.New("carve: surface-tolerance needs a finite nonnegative number and cannot be combined with keep")
	}
	if len(spec.Ops) > mostOps {
		return fmt.Errorf("carve: %d ops; a spec does at most %d",
			len(spec.Ops), mostOps)
	}
	for index, each := range spec.Ops {
		if err := spec.checkOp(each); err != nil {
			return fmt.Errorf("carve: op %d: %w", index, err)
		}
	}
	return spec.checkBands()
}

// checkPalette refuses an entry that is not a paint from one to 255 and
// three bytes, red, green and blue.
func (spec Spec) checkPalette() error {
	for paint, colour := range spec.Palette {
		if paint < 1 || paint > lastPaint {
			return fmt.Errorf("carve: palette names paint %d; paints are "+
				"from 1 to %d", paint, lastPaint)
		}
		outside := func(part Whole) bool { return part < 0 || part > byteTop }
		if len(colour) != axes || slices.ContainsFunc(colour, outside) {
			return fmt.Errorf("carve: paint %d is %v; a colour is three "+
				"srgb bytes, red, green and blue", paint, colour)
		}
	}
	return nil
}

// checkOp refuses an op that is both a fill and a carve or neither, a
// fill with no paint or one the palette lacks, and a carve with a paint.
func (spec Spec) checkOp(each Op) error {
	if (each.Fill == nil) == (each.Carve == nil) {
		return errors.New("an op is a fill or a carve, one of the two")
	}
	if each.Carve != nil {
		if each.Carve.Paint != nil {
			return errors.New("a carve empties cubes and lays no paint")
		}
		return each.Carve.check()
	}
	if each.Fill.Paint == nil {
		return errors.New("a fill lays a paint, and this says none")
	}
	if err := spec.painted(*each.Fill.Paint); err != nil {
		return err
	}
	return each.Fill.check()
}

// painted refuses a paint the palette does not give a colour.
func (spec Spec) painted(paint Whole) error {
	if _, has := spec.Palette[paint]; !has {
		return fmt.Errorf("paint %d has no colour in the palette", paint)
	}
	return nil
}

// checkBands refuses a band of a paint the palette lacks, and bands that
// are not written lowest first.
func (spec Spec) checkBands() error {
	for index, each := range spec.Bands {
		if err := spec.painted(each.Paint); err != nil {
			return fmt.Errorf("carve: band %d: %w", index, err)
		}
		if math.IsNaN(each.Below) || math.IsInf(each.Below, 0) {
			return fmt.Errorf("carve: band %d is below %v", index, each.Below)
		}
		if index > 0 && each.Below <= spec.Bands[index-1].Below {
			return fmt.Errorf("carve: band %d is below %v, no higher than "+
				"the band before it", index, each.Below)
		}
	}
	return nil
}

// check refuses a shaping of no shape or more than one, a shape that is
// not one, and noise that is not.
func (shaped Shaped) check() error {
	var err error
	count := 0
	if shaped.Box != nil {
		count, err = count+1, shaped.Box.check()
	}
	if shaped.Loft != nil && err == nil {
		count, err = count+1, shaped.Loft.check()
	}
	if shaped.Convex != nil && err == nil {
		count, err = count+1, shaped.Convex.check()
	}
	if shaped.Ellipsoid != nil && err == nil {
		count, err = count+1, shaped.Ellipsoid.check()
	}
	if shaped.Capsule != nil && err == nil {
		count, err = count+1, shaped.Capsule.check()
	}
	if shaped.Tube != nil && err == nil {
		count, err = count+1, shaped.Tube.check()
	}
	if err == nil && count != 1 {
		err = fmt.Errorf("an op has one shape, box, loft, convex, ellipsoid, capsule or "+
			"tube, and this has %d", count)
	}
	if err == nil && shaped.Noise != nil {
		err = shaped.Noise.check()
	}
	return err
}

// check refuses a box whose corners are not places or whose lower corner
// is not below its upper on every axis.
func (box Box) check() error {
	if err := places(box.Min, box.Max); err != nil {
		return fmt.Errorf("box: %w", err)
	}
	for axis := range axes {
		if !(box.Min[axis] < box.Max[axis]) {
			return fmt.Errorf("box: min %v is not below max %v", box.Min,
				box.Max)
		}
	}
	return nil
}

// check refuses an ellipsoid whose centre is not a place or a radius not
// above nought.
func (shape Ellipsoid) check() error {
	if err := places(shape.Centre, shape.Radii); err != nil {
		return fmt.Errorf("ellipsoid: %w", err)
	}
	for _, radius := range shape.Radii {
		if !(radius > 0) {
			return fmt.Errorf("ellipsoid: radii %v; each is above nought",
				shape.Radii)
		}
	}
	return nil
}

// check refuses a capsule whose ends are not places or whose radius is
// not above nought.
func (shape Capsule) check() error {
	if err := places(shape.From, shape.To); err != nil {
		return fmt.Errorf("capsule: %w", err)
	}
	return wide("capsule", shape.Radius)
}

// check refuses a tube of fewer than two points or more than mostPoints,
// a point that is not a place, or a radius not above nought.
func (shape Tube) check() error {
	if len(shape.Points) < leastPoints || len(shape.Points) > mostPoints {
		return fmt.Errorf("tube: %d points; a tube goes through from %d to "+
			"%d", len(shape.Points), leastPoints, mostPoints)
	}
	if err := places(shape.Points...); err != nil {
		return fmt.Errorf("tube: %w", err)
	}
	return wide("tube", shape.Radius)
}

// check refuses noise narrower than finestNoise or wider than widestNoise,
// that moves the surface by no amount, of a negative seed, or with octaves
// outside one to mostOctaves.
func (rough Noise) check() error {
	if !(rough.Scale >= finestNoise && rough.Scale <= widestNoise) {
		return fmt.Errorf("noise: scale %v; it is from %v to %v cubes",
			rough.Scale, finestNoise, widestNoise)
	}
	if !(rough.Amount > 0) || math.IsInf(rough.Amount, 0) {
		return fmt.Errorf("noise: amount %v; it is above nought",
			rough.Amount)
	}
	if rough.Seed < 0 {
		return fmt.Errorf("noise: seed %d; it is nought or above", rough.Seed)
	}
	if rough.Octaves < 1 || rough.Octaves > mostOctaves {
		return fmt.Errorf("noise: octaves %d; from 1 to %d", rough.Octaves,
			mostOctaves)
	}
	return nil
}

// places refuses a list that is not three finite numbers.
func places(lists ...[]float64) error {
	unreal := func(part float64) bool {
		return math.IsNaN(part) || math.IsInf(part, 0)
	}
	for _, list := range lists {
		if len(list) != axes || slices.ContainsFunc(list, unreal) {
			return fmt.Errorf("%v is not three numbers, x, y and z", list)
		}
	}
	return nil
}

// wide refuses a radius that is not above nought and finite.
func wide(what string, radius float64) error {
	if !(radius > 0) || math.IsInf(radius, 0) {
		return fmt.Errorf("%s: radius %v; it is above nought", what, radius)
	}
	return nil
}
