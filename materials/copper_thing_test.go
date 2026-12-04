package materials_test

import (
	"math"
	"testing"

	"github.com/janearc/slayer/materials"
	"github.com/janearc/slayer/scene/thing"
)

// copperFaceOn is what copper mirrors face on, of red, green and blue,
// worked with awk from its three rows by ((n-1)^2+k^2)/((n+1)^2+k^2).
var copperFaceOn = [3]float64{0.8997, 0.6195, 0.5547}

// copperRounding is how near the tracer's shares must come to the
// worked ones: the four places they were worked to.
const copperRounding = .00005

// TestCopperIsThingsCopper finds scene/thing's copper carrying the
// numbers materials holds, band for band, and polished copper mirroring
// face on what Fresnel's equations give for them: most of red, least of
// blue. The anti-test: copper is not gold, whose numbers differ.
func TestCopperIsThingsCopper(t *testing.T) {
	made, err := materials.ByName("copper")
	if err != nil {
		t.Fatal(err)
	}
	copper := thing.Copper()
	for band, colour := range map[materials.Band]int{
		materials.Red: 0, materials.Green: 1, materials.Blue: 2,
	} {
		read := made.Optics().At(band)
		if read.N() != copper.N[colour] || read.K() != copper.K[colour] {
			t.Errorf("copper %s: thing has %v %v, materials %v %v", band,
				copper.N[colour], copper.K[colour], read.N(), read.K())
		}
	}
	got := (&thing.Material{Gloss: 1, Metal: copper}).Reflects(1)
	for colour, share := range [3]float64{got.R, got.G, got.B} {
		if math.Abs(share-copperFaceOn[colour]) > copperRounding {
			t.Errorf("copper mirrors %v face on, want %v", got,
				copperFaceOn)
		}
	}
	if *copper == *thing.Gold() {
		t.Error("copper carries gold's numbers")
	}
}
