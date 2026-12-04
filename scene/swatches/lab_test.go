package swatches

import (
	"math"
	"testing"
)

// labNear is how near a converted colour must come to the one worked out
// by hand: picked, well under what a screen shows.
const labNear = 1e-4

// TestLabIsCIELAB turns three colours whose light is known: D65 white,
// the middle grey of lightness 50, whose luminance is ((50+16)/116)^3,
// and a black under the cube root's edge, on its line. The anti-test: a
// colour with a red a* is redder than green, and a yellow b* is less blue.
func TestLabIsCIELAB(t *testing.T) {
	white := Light(Lab(100, 0, 0))
	for _, channel := range []float64{white.R, white.G, white.B} {
		if math.Abs(channel-1) > labNear {
			t.Fatalf("Lab white is %v, not one in each lamp", white)
		}
	}
	grey := Light(Lab(50, 0, 0))
	middle := math.Pow((50.0+16)/116, 3)
	if math.Abs(grey.G-middle) > labNear || math.Abs(grey.R-grey.B) > labNear {
		t.Fatalf("Lab 50 grey is %v, want %v in each lamp", grey, middle)
	}
	dark := Light(Lab(1, 0, 0)).G
	if want := 1 / (24389.0 / 27); math.Abs(dark-want) > labNear {
		t.Fatalf("Lab 1 black is %v, want %v on the line", dark, want)
	}
	warm := Light(Lab(50, 20, 30))
	if !(warm.R > warm.G && warm.G > warm.B) {
		t.Fatalf("a red, yellow Lab came out %v", warm)
	}
}
