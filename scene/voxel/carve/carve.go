// Package carve makes a .vox model from a spec: a box of cubes, filled and
// carved in order by shapes, their surfaces roughened by noise if the spec
// asks, painted by the fills and then by height. It knows no things, only
// boxes, ellipsoids, capsules, tubes, lofts and convex solids in cube units.
//
// Its axes are the file's: x east, y north, z up. A cube x, y, z is the
// unit box from that corner, and a shape holds it when the shape holds its
// middle. The same spec makes the same bytes on the same architecture, and
// across architectures only where gradient noise agrees; see Carve.
package carve

import (
	"bytes"
	"errors"
	"fmt"

	yaml "gopkg.in/yaml.v3"
)

// Spec is a model to carve, as its YAML says it: how many cubes it has
// along x, y and z, the colour of each paint as srgb bytes, the fills and
// carves in the order they are done, and the bands of paint by height
// that go over the filled cubes last.
type Spec struct {
	Dims    []Whole           `yaml:"dims"`
	Palette map[Whole][]Whole `yaml:"palette"`
	Ops     []Op              `yaml:"ops"`
	Bands   []Band            `yaml:"bands"`
	// SurfaceTolerance selects direct contouring at staging, in recipe units.
	SurfaceTolerance *float64 `yaml:"surface-tolerance"`
	// Keep, when it is grounded, empties after the ops every filled cube
	// no path of filled cubes, face to face, joins to the floor, z nought:
	// the islands noise leaves floating beside a shape. Unsaid keeps all.
	Keep string `yaml:"keep"`
}

// keepGrounded is the one word Keep takes.
const keepGrounded = "grounded"

// Whole is a whole number a spec says. yaml.v3 alone cuts a fraction
// said where a whole number goes, 4.5 to 4, and says nothing; a Whole
// refuses anything the YAML does not write as a whole number.
type Whole int

// UnmarshalYAML reads a whole number, and refuses any other value.
func (whole *Whole) UnmarshalYAML(value *yaml.Node) error {
	var number int
	if value.Kind != yaml.ScalarNode || value.Tag != "!!int" {
		return fmt.Errorf("line %d: %q is not a whole number", value.Line,
			value.Value)
	}
	if err := value.Decode(&number); err != nil {
		return err
	}
	*whole = Whole(number)
	return nil
}

// Op is one step: a fill, which paints the cubes its shape holds, or a
// carve, which empties them. It says one and not both.
type Op struct {
	Fill  *Shaped `yaml:"fill"`
	Carve *Shaped `yaml:"carve"`
}

// Shaped is one primitive, the noise that roughens its surface,
// if any, and for a fill the paint it lays.
type Shaped struct {
	Box       *Box       `yaml:"box"`
	Ellipsoid *Ellipsoid `yaml:"ellipsoid"`
	Capsule   *Capsule   `yaml:"capsule"`
	Loft      *Loft      `yaml:"loft"`
	Convex    *Convex    `yaml:"convex"`
	Tube      *Tube      `yaml:"tube"`
	Noise     *Noise     `yaml:"noise"`
	Paint     *Whole     `yaml:"paint"`
}

// Box is the cubes between two corners, the lower and the upper.
type Box struct {
	Min []float64 `yaml:"min"`
	Max []float64 `yaml:"max"`
}

// Convex intersects a box with half-spaces a*x+b*y+c*z <= d.
type Convex struct {
	Min    []float64   `yaml:"min"`
	Max    []float64   `yaml:"max"`
	Planes [][]float64 `yaml:"planes"`
}

// Ellipsoid is the cubes within its radii along x, y and z of its centre.
type Ellipsoid struct {
	Centre []float64 `yaml:"centre"`
	Radii  []float64 `yaml:"radii"`
}

// Capsule is the cubes within radius of the line from from to to.
type Capsule struct {
	From   []float64 `yaml:"from"`
	To     []float64 `yaml:"to"`
	Radius float64   `yaml:"radius"`
}

// Tube is the cubes within radius of a line through its points in order,
// two or more: a capsule from each point to the next.
type Tube struct {
	Points [][]float64 `yaml:"points"`
	Radius float64     `yaml:"radius"`
}

// Noise moves a shape's surface out where it is above nought and in where
// it is below, by at most amount cubes: gradient noise as wide as scale
// cubes, octaves of it each half as wide and half as strong as the last,
// from its seed.
type Noise struct {
	Seed    Whole   `yaml:"seed"`
	Scale   float64 `yaml:"scale"`
	Amount  float64 `yaml:"amount"`
	Octaves Whole   `yaml:"octaves"`
}

// Band paints the filled cubes whose middles are below its height with
// its paint. Bands are written low to high, and a cube takes the first
// whose height it is under.
type Band struct {
	Below float64 `yaml:"below"`
	Paint Whole   `yaml:"paint"`
}

const (
	// mostSide is the most cubes a model may have along an axis.
	mostSide = 256
	// lastPaint is the highest paint; the lowest is one.
	lastPaint = 255
	// byteTop is the largest a colour byte is.
	byteTop = 255
	// opaque is the alpha every paint is written with.
	opaque = 255
	// mostOctaves is the most octaves of noise a spec may ask for. Picked:
	// past eight, an octave is narrower than a cube of the largest model.
	mostOctaves = 8
	// axes is how many numbers a place or a size is.
	axes = 3
	// leastPoints is how few points a tube may go through.
	leastPoints = 2
	// mostPoints is how many points a tube may go through. Picked: four
	// times a model's longest diagonal in cubes, and every one a segment
	// asked of every cube near it.
	mostPoints = 1024
	// mostOps is how many ops a spec may do. Picked: each asks every cube
	// near its shape, and a model of 256 cubes a side has sixteen million.
	mostOps = 256
	// finestNoise is the narrowest noise a spec may ask for, in cubes.
	// Picked: finer than a hundredth of a cube is no surface but grain.
	finestNoise = 0.01
	// widestNoise is the widest noise a spec may ask for, in cubes. Picked:
	// wider than a million cubes is flat across any model.
	widestNoise = 1e6
)

// Read is the spec a YAML document says, checked. It refuses a key no
// spec has, a document of more than one, and every spec check refuses.
func Read(source []byte) (Spec, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	decoder.KnownFields(true)
	var spec Spec
	if err := decoder.Decode(&spec); err != nil {
		return Spec{}, fmt.Errorf("carve: %w", err)
	}
	var more yaml.Node
	if err := decoder.Decode(&more); err == nil {
		return Spec{}, errors.New("carve: a spec is one document")
	}
	return spec, spec.check()
}
