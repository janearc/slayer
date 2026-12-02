package voxel_test

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/slayer/film"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/texture"
	"github.com/janearc/slayer/scene/thing"
	"github.com/janearc/slayer/scene/voxel"
	"github.com/janearc/slayer/trace"
)

// A grid is a shape, and its paint is a texture, so slayer takes them as
// it takes a sphere and a checker.
var (
	_ shape.Shape     = (*voxel.Grid)(nil)
	_ texture.Texture = (*voxel.Grid)(nil).Paint()
)

// A new grid is empty; a voxel set is there; outside the grid nothing is,
// and setting it does nothing.
func TestSetAndAt(t *testing.T) {
	g := grid(3, 4, 5, 1)
	if g.At(1, 2, 3) != voxel.Empty {
		t.Error("a new grid is not empty")
	}
	g.Set(1, 2, 3, 7)
	g.Set(9, 9, 9, 7)
	if g.At(1, 2, 3) != 7 || g.At(9, 9, 9) != voxel.Empty ||
		g.At(-1, 0, 0) != voxel.Empty {
		t.Error("set and at disagree")
	}
}

// The grid's box is centred on its own zero, whatever is in it.
func TestBoundsAreCentred(t *testing.T) {
	b := grid(2, 4, 6, 0.5).Bounds()
	if b.Min != maths.V(-0.5, -1, -1.5) || b.Max != maths.V(0.5, 1, 1.5) {
		t.Errorf("bounds %v", b)
	}
}

// One filled voxel in the middle of a three-cube: half a side inside it,
// out to its faces, edges and corners by the ordinary distances, and an
// empty grid is nowhere near anything.
func TestDistance(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	for _, c := range []struct {
		p    maths.Vec
		want float64
	}{
		{maths.V(0, 0, 0), -0.5},
		{maths.V(2, 0, 0), 1.5},
		{maths.V(1.5, 1.5, 0), math.Sqrt2},
		{maths.V(1.5, 1.5, 1.5), math.Sqrt(3)},
	} {
		if d := g.Distance(c.p); math.Abs(d-c.want) > 1e-12 {
			t.Errorf("at %v: %v, wanted %v", c.p, d, c.want)
		}
	}
	if d := grid(2, 2, 2, 1).Distance(maths.Vec{}); !math.IsInf(d, 1) {
		t.Errorf("an empty grid is %v away", d)
	}
}

// A point on a face is the paint of the filled voxel, whichever side the
// arithmetic puts it.
func TestPaintOnAFace(t *testing.T) {
	g := grid(2, 1, 1, 1)
	g.Set(0, 0, 0, 3)
	g.Palette[3] = maths.RGB(0.7, 0.3, 0.2)
	for _, x := range []float64{-1e-12, 0, 1e-12} {
		if c := g.Paint().At(maths.V(x, 0.2, 0.1)); c != g.Palette[3] {
			t.Errorf("at the face, x %v: %v", x, c)
		}
	}
}

// Slayer draws a grid as it draws any shape: a one pixel picture looking
// at a tower of three voxels meets its front face where it should, and
// brings back the tower's paint. Slayer has no single-ray trace, so this is a
// frame of one pixel, from a camera that looks straight at the tower.
func TestSlayerDrawsAGrid(t *testing.T) {
	g := grid(1, 3, 1, 1)
	for y := 0; y < 3; y++ {
		g.Set(0, y, 0, 1)
	}
	g.Palette[1] = maths.RGB(0.2, 0.6, 0.3)
	w := thing.NewWorld()
	w.Add(thing.Thing{Shape: g,
		Material: &thing.Material{Texture: g.Paint()}})
	w.Lamp(thing.Sun(maths.V(0, 0, 1), maths.Grey(1)))
	eye := maths.NewSubspace(maths.V(0, 0, 5),
		maths.LookAt(maths.V(0, 0, 5), maths.V(0, 0, 0)), 1)
	lens, err := film.PinholeOf(0.1)
	if err != nil {
		t.Fatal(err)
	}
	picture, err := trace.Render(w, eye, lens, time.Duration(0), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := picture.At(0, 0)
	if math.Abs(float64(p.Depth)-4.5) > 1e-3 {
		t.Errorf("met the tower %v away, wanted 4.5", p.Depth)
	}
	if p.G <= p.R || p.G <= p.B {
		t.Errorf("the tower came back %v", p)
	}
}

// grid is a grid of x by y by z voxels, each size on a side, for a test
// that has no use for the refusals.
func grid(x, y, z int, size float64) *voxel.Grid {
	g, err := voxel.New(maths.V(float64(x), float64(y), float64(z)), size)
	if err != nil {
		panic(err)
	}
	return g
}
