package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The study's painted wing insignia and control-surface seams are sampled
// in the wing's model frame, so they stay on the skin from any camera.
type ws110WingPaint struct {
	base maths.Light
	star [10][2]float64
}

// wingPaint prepares the wing’s base finish and marked surface regions.
func wingPaint(base maths.Light) ws110WingPaint {
	paint := ws110WingPaint{base: base}
	for i := range paint.star {
		angle := float64(i)*math.Pi/5 - math.Pi/2
		radius := .79
		if i%2 == 1 {
			radius = .34
		}
		paint.star[i] = [2]float64{radius * math.Cos(angle), radius * math.Sin(angle)}
	}
	return paint
}

// At samples the painted wing according to its local span and chord.
func (paint ws110WingPaint) At(point maths.Vec) maths.Light {
	span := math.Abs(point.X)
	if point.Y > .41 && span > 8 && span < 18 {
		x, z := (span-13.3)/1.49, (point.Z-9.8)/1.49
		if x*x+z*z < 1 {
			inside := false
			for i, a := range paint.star {
				b := paint.star[(i+1)%len(paint.star)]
				if (a[1] > z) != (b[1] > z) && x < a[0]+(b[0]-a[0])*(z-a[1])/(b[1]-a[1]) {
					inside = !inside
				}
			}
			if inside {
				return maths.RGB(.92, .91, .86)
			}
			return maths.RGB(.035, .068, .13)
		}
		if math.Abs(x) < 1.88 && math.Abs(z) < .36 {
			if math.Abs(z) < .08 && math.Abs(x) < 1.72 {
				return maths.RGB(.58, .078, .062)
			}
			if math.Abs(z) < .24 && math.Abs(x) < 1.72 {
				return maths.RGB(.92, .91, .86)
			}
			return maths.RGB(.035, .068, .13)
		}
	}
	if span > 4.5 && point.Z > 12.8+.03*span {
		if point.Z < 12.94+.03*span {
			return paint.base.Scale(.62)
		}
		return paint.base.Scale(.90)
	}
	return paint.base
}
