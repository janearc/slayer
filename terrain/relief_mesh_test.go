package terrain

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestReliefLandMeshUsesOriginalRadialHeightSamples(t *testing.T) {
	const radius, step = 1e6, 1000
	window, err := BuildWindow(-step, step, 3, 3, step, func(col, row int) (float64, error) {
		if col == 0 && row == 0 {
			return -8, nil
		}
		return float64(18 + col + 4*row), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	surface, stats, err := ReliefLandMesh(window, radius)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Retained != 6 || stats.Omitted != 2 {
		t.Fatalf("unexpected coverage: %+v", stats)
	}
	points := surface.Points()
	for _, local := range points {
		body := local.Add(maths.V(0, radius, 0))
		col := int(math.Round(body.X*radius/body.Y/step)) + 1
		row := int(math.Round(body.Z*radius/body.Y/step)) + 1
		height := body.Len() - radius
		if math.Abs(height-window.At(col, row)) > 1e-8 {
			t.Fatalf("node %d,%d: got relief %g, want %g", col, row, height, window.At(col, row))
		}
	}
	for _, face := range surface.Faces() {
		a, b, c := points[face[0]], points[face[1]], points[face[2]]
		centre := a.Add(b).Add(c).Scale(1.0 / 3).Add(maths.V(0, radius, 0))
		if !(b.Sub(a).Cross(c.Sub(a)).Dot(centre) > 0) || !(centre.Len() > radius) {
			t.Fatalf("face %v crossed the sphere or faced inward", face)
		}
	}
}

func TestReliefGridDigestCanonicalizesSignedZero(t *testing.T) {
	makeGrid := func(zero float64) Window {
		grid, err := BuildWindow(zero, zero, 2, 2, 10, func(column, row int) (float64, error) {
			if column == row {
				return zero, nil
			}
			return 50, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return grid
	}
	positive, negative := makeGrid(0), makeGrid(math.Copysign(0, -1))
	if string(positive.Bytes()) == string(negative.Bytes()) {
		t.Fatal("original grid encoding lost the sign")
	}
	if ReliefGridDigest(positive) != ReliefGridDigest(negative) {
		t.Fatal("rendered digest differs after signed zero normalization")
	}
	if !math.Signbit(negative.At(0, 0)) {
		t.Fatal("digest modified its input")
	}
}
