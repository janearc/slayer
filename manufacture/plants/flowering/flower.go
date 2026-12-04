// Package flowering builds closed petal, perianth and floral organ meshes in metres.
package flowering

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

// Frame places a flower with its opening along Axis.
type Frame struct{ Centre, Axis, Across, Side maths.Vec }

// At builds the flower’s local frame from the centre, axis and spin.
func At(centre, axis maths.Vec, spin float64) Frame {
	axis = axis.Unit()
	x := axis.Cross(maths.ZAxis)
	if x.Len() < .1 {
		x = axis.Cross(maths.XAxis)
	}
	x = x.Unit()
	y := axis.Cross(x)
	s, c := math.Sincos(spin)
	return Frame{centre, axis, x.Scale(c).Add(y.Scale(s)), y.Scale(c).Sub(x.Scale(s))}
}

// Point places a petal point using the flower’s lateral axes and depth.
func (f Frame) Point(x, y, depth float64) maths.Vec {
	return f.Centre.Add(f.Across.Scale(x)).Add(f.Side.Scale(y)).Add(f.Axis.Scale(depth))
}

// Radial places a point at a radius and angle in the flower frame.
func (f Frame) Radial(radius, angle, depth float64) maths.Vec {
	s, c := math.Sincos(angle)
	return f.Point(radius*c, radius*s, depth)
}

// Petal forms a spoon-shaped petal with an optional apical notch.
// Length is along Across and Width is the full breadth.
func Petal[F geometry.Triangle](dst []F, f Frame, length, width, curl, notch float64) []F {
	return petal(dst, f, length, width, curl, notch, 12)
}

// SimplePetal is a petal of eight border points, for a crown seen at a
// distance of metres, where the margin and notch are not told apart.
func SimplePetal[F geometry.Triangle](dst []F, f Frame, length, width, curl, notch float64) []F {
	return petal(dst, f, length, width, curl, notch, 8)
}

// DetailedPetal resolves the rounded margin and apical notch in close views.
func DetailedPetal[F geometry.Triangle](dst []F, f Frame, length, width, curl, notch float64) []F {
	return petal(dst, f, length, width, curl, notch, 32)
}

// petal appends the curved, optionally notched petal surface.
func petal[F geometry.Triangle](dst []F, f Frame, length, width, curl, notch float64, segments int) []F {
	border := make([]maths.Vec, segments)
	for i := range border {
		angle := 2 * math.Pi * float64(i) / float64(segments)
		s, c := math.Sincos(angle)
		x := .5 + .5*c
		y := .5 * s * (.38 + .73*x)
		dip := notch * math.Exp(-40*(1-c)) * c * c
		border[i] = f.Point((x-dip)*length, y*width, curl*(x*x+.30*y*y))
	}
	return lens(dst, border, f.Point(.54*length, 0, .20*curl), f.Axis.Scale(.028*width))
}

// Corolla preserves the outline and cup of a free-petalled flower at a
// distance. Each simplified mesh represents one flower.
func Corolla[F geometry.Triangle](dst []F, f Frame, radius float64, lobes int) []F {
	return corolla(dst, f, radius, lobes, 3)
}

// CompactCorolla keeps one tip and one notch per lobe for distant crowns.
func CompactCorolla[F geometry.Triangle](dst []F, f Frame, radius float64, lobes int) []F {
	return corolla(dst, f, radius, lobes, 2)
}

// corolla builds the lobed flower surface around its radial frame.
func corolla[F geometry.Triangle](dst []F, f Frame, radius float64, lobes, segments int) []F {
	border := make([]maths.Vec, segments*lobes)
	for i := range border {
		angle := 2 * math.Pi * float64(i) / float64(len(border))
		r := radius
		if i%segments == 0 {
			r *= .51
		}
		border[i] = f.Radial(r, angle, .25*r)
	}
	return lens(dst, border, f.Centre, f.Axis.Scale(.034*radius))
}

// lens closes a petal border with a shallow inner and outer surface.
func lens[F geometry.Triangle](dst []F, border []maths.Vec, middle, half maths.Vec) []F {
	top, bottom := middle.Add(half), middle.Sub(half)
	for i, p := range border {
		q := border[(i+1)%len(border)]
		dst = append(dst, F{top, p, q}, F{bottom, q, p})
	}
	return dst
}

// Cup joins a fused corolla from the narrow base to an open, scalloped rim.
// The return wall gives the trumpet real thickness on both sides.
func Cup[F geometry.Triangle](dst []F, f Frame, length, radius float64, lobes int) []F {
	const sidesPerLobe = 4
	sides := lobes * sidesPerLobe
	rings := make([][]maths.Vec, 0, 8)
	for _, p := range [][2]float64{{.21, 0}, {.25, .34}, {.46, .71}, {1, 1}, {.95, .982}, {.40, .70}, {.19, .35}, {.15, .035}} {
		ring := make([]maths.Vec, sides)
		for j := range ring {
			a := 2 * math.Pi * float64(j) / float64(sides)
			ripple := math.Cos(float64(lobes) * a)
			ring[j] = f.Radial(radius*p[0]*(1+.145*p[1]*ripple), a, length*(p[1]+.056*p[1]*ripple))
		}
		rings = append(rings, ring)
	}
	start := len(dst)
	for i, a := range rings {
		b := rings[(i+1)%len(rings)]
		for j := range a {
			k := (j + 1) % sides
			dst = geometry.Quad(dst, a[j], a[k], b[k], b[j])
		}
	}
	if geometry.Volume(dst[start:]) < 0 {
		for i := start; i < len(dst); i++ {
			dst[i][1], dst[i][2] = dst[i][2], dst[i][1]
		}
	}
	return dst
}

// Spindle is a slender solid for a pedicel, filament, or anther.
func Spindle[F geometry.Triangle](dst []F, base, tip maths.Vec, radius float64) []F {
	run := tip.Sub(base)
	// Set the cap slightly inside its junction. Pedicels radiating from
	// one node keep separate caps when staged in the same material mesh.
	base = base.Add(run.Unit().Scale(min(.31*radius, run.Len()*.055)))
	f := At(base, run, 0)
	height := tip.Sub(base).Len()
	rings := make([][]maths.Vec, 2)
	for i, r := range []float64{radius, .58 * radius} {
		for side := range 4 {
			rings[i] = append(rings[i], f.Radial(r, math.Pi/2*float64(side), height*float64(i)))
		}
	}
	return append(dst, geometry.Loft[F](rings)...)
}
