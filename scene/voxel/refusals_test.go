package voxel_test

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/voxel"
)

// A grid is made from whole dimensions of at least one and a size above
// zero, and reads back the dimensions and size it was given.
func TestNewMakesAGrid(t *testing.T) {
	dims := maths.V(2, 3, 4)
	g, err := voxel.New(dims, 0.25)
	if err != nil || g == nil {
		t.Fatalf("a normal grid was refused: %v", err)
	}
	if g.Dims() != dims || g.Size() != 0.25 {
		t.Errorf("dims %v and size %v, wanted %v and 0.25",
			g.Dims(), g.Size(), dims)
	}
}

// Dimensions that are zero, negative, fractional, not a number or infinite
// on any one of the three axes are refused, with no grid.
// anti-test of TestNewMakesAGrid
func TestNewRefusesBadDimensions(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for _, c := range []struct {
		name string
		dims maths.Vec
	}{
		{"zero across", maths.V(0, 2, 2)},
		{"zero up", maths.V(2, 0, 2)},
		{"zero deep", maths.V(2, 2, 0)},
		{"negative across", maths.V(-1, 2, 2)},
		{"negative up", maths.V(2, -1, 2)},
		{"negative deep", maths.V(2, 2, -1)},
		{"fractional across", maths.V(1.5, 2, 2)},
		{"fractional up", maths.V(2, 1.5, 2)},
		{"fractional deep", maths.V(2, 2, 1.5)},
		{"nan across", maths.V(nan, 2, 2)},
		{"nan up", maths.V(2, nan, 2)},
		{"nan deep", maths.V(2, 2, nan)},
		{"+inf across", maths.V(inf, 2, 2)},
		{"+inf up", maths.V(2, inf, 2)},
		{"+inf deep", maths.V(2, 2, inf)},
	} {
		if g, err := voxel.New(c.dims, 1); g != nil || err == nil {
			t.Errorf("%s: made a grid %v, err %v", c.name, g, err)
		}
	}
}

// A size that is zero, negative, not a number or infinite is refused, with
// no grid, even when the dimensions are fine.
// anti-test of TestNewMakesAGrid
func TestNewRefusesBadSize(t *testing.T) {
	for _, c := range []struct {
		name string
		size float64
	}{
		{"zero", 0},
		{"negative", -1},
		{"nan", math.NaN()},
		{"+inf", math.Inf(1)},
	} {
		if g, err := voxel.New(maths.V(2, 2, 2), c.size); g != nil || err == nil {
			t.Errorf("%s: made a grid %v, err %v", c.name, g, err)
		}
	}
}

// A grid that would hold more voxels than the cap is refused, whether it
// is big on every axis or on one.
// anti-test of TestNewMakesAGrid
func TestNewRefusesAGridOverTheCap(t *testing.T) {
	for _, dims := range []maths.Vec{
		maths.V(1<<10, 1<<10, 1<<10),
		maths.V(1<<28+1, 1, 1),
	} {
		if g, err := voxel.New(dims, 1); g != nil || err == nil {
			t.Errorf("%v: made a grid %v, err %v", dims, g, err)
		}
	}
}

// A point just outside any one face of a lone filled voxel is in a cell
// next to it, and gets that voxel's paint.
func TestPaintFindsTheNeighbourCell(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 5)
	g.Palette[5] = maths.RGB(0.9, 0.1, 0.1)
	for _, p := range []maths.Vec{
		maths.V(0.75, 0, 0), maths.V(-0.75, 0, 0),
		maths.V(0, 0.75, 0), maths.V(0, -0.75, 0),
		maths.V(0, 0, 0.75), maths.V(0, 0, -0.75),
	} {
		if c := g.Paint().At(p); c != g.Palette[5] {
			t.Errorf("at %v: %v, wanted the lone voxel's paint %v",
				p, c, g.Palette[5])
		}
	}
}

// Between two filled voxels of different paints, a point gets the paint of
// the one it is nearer.
func TestPaintPicksTheNearerVoxel(t *testing.T) {
	g := grid(3, 1, 1, 1)
	g.Set(0, 0, 0, 2)
	g.Set(2, 0, 0, 4)
	g.Palette[2] = maths.RGB(0, 0, 1)
	g.Palette[4] = maths.RGB(1, 1, 0)
	if c := g.Paint().At(maths.V(-0.6, 0, 0)); c != g.Palette[2] {
		t.Errorf("nearer the left voxel: %v", c)
	}
	if c := g.Paint().At(maths.V(0.6, 0, 0)); c != g.Palette[4] {
		t.Errorf("nearer the right voxel: %v", c)
	}
}

// A point with no filled voxel anywhere near it gets Palette[0], which is
// the zero light.
// anti-test of TestPaintFindsTheNeighbourCell
func TestPaintFarFromVoxelsIsPalette0(t *testing.T) {
	g := grid(5, 1, 1, 1)
	g.Set(0, 0, 0, 3)
	g.Palette[3] = maths.Grey(1)
	for _, p := range []maths.Vec{maths.V(2, 0, 0), maths.V(1.2, 0, 0)} {
		c := g.Paint().At(p)
		if c != g.Palette[0] || c != (maths.Light{}) {
			t.Errorf("at %v: %v, wanted the zero light", p, c)
		}
	}
}

// Beside a flat cube, the normal is the face it stands next to.
func TestNormalIsTheFaceBeside(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	if n := g.Normal(maths.V(0.75, 0, 0)); n != maths.V(1, 0, 0) {
		t.Errorf("beside the +x face: %v", n)
	}
}

// A point with no filled voxel beside it has no normal, the zero vector,
// on a flat paint and on a smooth one.
// anti-test of TestNormalIsTheFaceBeside
func TestNormalIsZeroWithNoVoxelBeside(t *testing.T) {
	for _, smooth := range []bool{false, true} {
		g := grid(5, 1, 1, 1)
		g.Set(0, 0, 0, 1)
		g.Palette[1] = maths.Grey(1)
		g.Smooth[1] = smooth
		if n := g.Normal(maths.V(2, 0, 0)); n != (maths.Vec{}) {
			t.Errorf("smooth %v: a point with nothing beside it has normal %v",
				smooth, n)
		}
	}
}
