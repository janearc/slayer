package coral

import (
	"testing"

	"github.com/janearc/slayer/maths"
)

// TestMaterialIsNamedAndMottledBySeed checks the look: its name, a texture,
// and the same seed gives the same colour at a point.
func TestMaterialIsNamedAndMottledBySeed(t *testing.T) {
	first, again := Material(7), Material(7)
	if first.Name != "branching coral" || first.Texture == nil {
		t.Fatalf("material %q has no texture or the wrong name", first.Name)
	}
	point := maths.V(.01, .02, .03)
	if first.Texture.At(point) != again.Texture.At(point) {
		t.Fatal("one seed gave two colours at one point")
	}
}

// TestMaterialSeedsDiffer is the anti-test: two seeds are not the same
// mottle at every probe.
func TestMaterialSeedsDiffer(t *testing.T) {
	one, two := Material(1), Material(2)
	for step := 0; step < 64; step++ {
		point := maths.V(float64(step)*.013, float64(step)*.007, float64(step)*.011)
		if one.Texture.At(point) != two.Texture.At(point) {
			return
		}
	}
	t.Fatal("two seeds painted the same at sixty-four points")
}
