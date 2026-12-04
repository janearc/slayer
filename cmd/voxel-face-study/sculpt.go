package main

import (
	"fmt"
	"io"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"github.com/janearc/slayer/scene/voxel"
)

// The sculpt coordinate frame faces +Z, with the centre of the face near
// Y=0. Coordinates are authored in portrait units.
type clay func(maths.Vec) float64
type pigment func(maths.Vec, float64) maths.Light

// At evaluates the pigment at a point without filtering.
func (p pigment) At(v maths.Vec) maths.Light { return p(v, 0) }

// Within evaluates the pigment using the supplied footprint.
func (p pigment) Within(v maths.Vec, footprint float64) maths.Light { return p(v, footprint) }

type sculptor struct {
	parts  []thing.Thing
	report io.Writer
	err    error
}

// directSculpt constructs a procedural portrait and collects its finished parts.
func directSculpt(name string, report io.Writer) (portrait, []thing.Thing, error) {
	s := sculptor{report: report}
	var p portrait
	switch name {
	case "walrus":
		p = portrait{eye: xyz(1.12, .28, 5.55), aim: xyz(0, -.27, 0), wide: 34}
		s.walrus()
	case "harbor-seal":
		p = portrait{eye: xyz(.90, .38, 5.35), aim: xyz(0, -.06, .16), wide: 31}
		s.seal()
	case "human":
		p = portrait{eye: xyz(1.38, .51, 5.17), aim: xyz(0, -.07, 0), wide: 30}
		s.human()
	default:
		return p, nil, fmt.Errorf("unknown sculpt %q", name)
	}
	return p, s.parts, s.err
}

// ellipsoid returns a bounded signed field for a centred, scaled ellipsoid.
func ellipsoid(x, y, z, rx, ry, rz float64) clay {
	scale := min(rx, ry, rz)
	return func(p maths.Vec) float64 {
		a, b, c := (p.X-x)/rx, (p.Y-y)/ry, (p.Z-z)/rz
		return (math.Sqrt(a*a+b*b+c*c) - 1) * scale
	}
}

// roll rotates the input coordinates of a field around the X axis.
func roll(shape clay, y, z, angle float64) clay {
	s, c := math.Sincos(angle)
	return func(p maths.Vec) float64 {
		dy, dz := p.Y-y, p.Z-z
		p.Y, p.Z = y+c*dy+s*dz, z-s*dy+c*dz
		return shape(p)
	}
}

// smoothMin joins two distance values with a transition of the given radius.
func smoothMin(a, b, r float64) float64 {
	h := max(r-math.Abs(a-b), 0) / r
	return min(a, b) - h*h*r*.25
}

// join combines multiple fields into a smooth union.
func join(r float64, forms ...clay) clay {
	return func(p maths.Vec) float64 {
		d := forms[0](p)
		for _, form := range forms[1:] {
			d = smoothMin(d, form(p), r)
		}
		return d
	}
}

// carve subtracts tool fields from the base with a blended edge.
func carve(base clay, r float64, tools ...clay) clay {
	return func(p maths.Vec) float64 {
		d := base(p)
		for _, cut := range tools {
			d = -smoothMin(-d, cut(p), r)
		}
		return d
	}
}

// match intersects two fields by keeping their larger signed distance.
func match(a, b clay) clay {
	return func(p maths.Vec) float64 { return max(a(p), b(p)) }
}

// mirror reflects a field across its local X symmetry plane.
func mirror(form clay) clay {
	return func(p maths.Vec) float64 { p.X = math.Abs(p.X); return form(p) }
}

// paint constructs a portrait material with the specified pigment and gloss.
func paint(name string, color maths.Light, gloss float64, pattern pigment) *thing.Material {
	out := thing.Diffuse(name, color)
	if pattern != nil {
		out.Texture = pattern
	}
	out.Gloss = gloss
	if gloss < .8 {
		out.Satin = .30
	}
	out.Index = 1.42
	return out
}

// tone interpolates two colours with a bounded blend share.
func tone(a, b maths.Light, f float64) maths.Light {
	f = max(0, min(f, 1))
	return a.Scale(1 - f).Add(b.Scale(f))
}

// grain samples seeded gradient noise at the specified spatial frequency.
func grain(p maths.Vec, k float64, seed uint64) float64 {
	return noise.Gradient(seed, p.X*k, p.Y*k, p.Z*k)
}

// field samples the sculpted field into a placed mesh with the supplied finish.
func (s *sculptor) field(mat *thing.Material, low, high maths.Vec, pitch float64, form clay) {
	s.emit(mat, low, high, pitch, form, nil, true)
}

// The lattice stores the signed field. Crossing within a cell and optional
// midpoint refinement recover continuous positions between samples.
func (s *sculptor) emit(mat *thing.Material, low, high maths.Vec, pitch float64, form clay, place func(maths.Vec) maths.Vec, refine bool) {
	if s.err != nil {
		return
	}
	span := high.Sub(low).Scale(1 / pitch)
	dims := xyz(math.Ceil(span.X)+2, math.Ceil(span.Y)+2, math.Ceil(span.Z)+2)
	grid, err := voxel.New(dims, pitch)
	if err != nil {
		s.err = err
		return
	}
	centre := low.Add(high).Scale(.5)
	finish := voxel.FieldFinish{Smoothing: .92}
	if refine {
		finish.Tolerance = pitch * .08
	}
	pieces, err := grid.FieldSurfaceWith(func(delta maths.Vec) (float64, voxel.Voxel) {
		p := delta.Add(centre)
		return form(p), 1
	}, finish)
	if err != nil {
		s.err = fmt.Errorf("%s: %w", mat.Name, err)
		return
	}
	for _, piece := range pieces {
		m := piece.Mesh.(*shape.Mesh)
		vertices := make([]maths.Vec, len(m.Vertices))
		var normals []maths.Vec
		if place == nil {
			normals = m.Normals
		}
		for i, v := range m.Vertices {
			v = v.Add(centre)
			if place != nil {
				v = place(v)
			}
			vertices[i] = v
		}
		if place != nil {
			normals = make([]maths.Vec, len(vertices))
			for _, f := range m.Faces {
				n := vertices[f[1]].Sub(vertices[f[0]]).Cross(vertices[f[2]].Sub(vertices[f[0]]))
				for _, i := range f {
					normals[i] = normals[i].Add(n)
				}
			}
			for i, n := range normals {
				normals[i] = n.Unit()
			}
		}
		built, err := shape.NewSurfaceMesh(vertices, m.Faces, normals)
		if err != nil {
			s.err = fmt.Errorf("%s: %w", mat.Name, err)
			return
		}
		s.parts = append(s.parts, thing.Thing{Shape: built, Material: mat})
		if refine {
			fmt.Fprintf(s.report, "%s: %d triangles at %.5f pitch\n", mat.Name, len(m.Faces), pitch)
		}
	}
}

// strand lays a tapering curved tube into its own fine lattice. The local
// Z axis follows the root-to-tip chord, so pitch follows strand thickness.
func (s *sculptor) strand(mat *thing.Material, root, tip, bend maths.Vec, radius, tipRadius, pitch float64) {
	z := tip.Sub(root).Unit()
	x := maths.YAxis.Cross(z).Unit()
	if math.Abs(z.Y) > .94 {
		x = maths.ZAxis.Cross(z).Unit()
	}
	y := z.Cross(x)
	length := tip.Sub(root).Len()
	bx, by := bend.Dot(x), bend.Dot(y)
	form := func(p maths.Vec) float64 {
		t := max(0, min(1, p.Z/length))
		arc := 4 * t * (1 - t)
		r := radius + (tipRadius-radius)*math.Pow(t, 1.2)
		return xyz(p.X-bx*arc, p.Y-by*arc, p.Z-length*t).Len() - r
	}
	pad := radius + pitch*2
	low := xyz(min(bx, 0)-pad, min(by, 0)-pad, -pad)
	high := xyz(max(bx, 0)+pad, max(by, 0)+pad, length+pad)
	s.emit(mat, low, high, pitch, form, func(p maths.Vec) maths.Vec {
		return root.Add(x.Scale(p.X)).Add(y.Scale(p.Y)).Add(z.Scale(p.Z))
	}, false)
}

// eyeBall adds an eye ellipsoid with enough sampling space around it.
func (s *sculptor) eyeBall(mat *thing.Material, c, r maths.Vec) {
	extent := r.Scale(1.13)
	s.field(mat, c.Sub(extent), c.Add(extent), min(r.X, r.Y, r.Z)/13, ellipsoid(c.X, c.Y, c.Z, r.X, r.Y, r.Z))
}
