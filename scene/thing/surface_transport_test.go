package thing

import (
	"math"
	"testing"

	"github.com/janearc/slayer/materials/tissue"
	"github.com/janearc/slayer/maths"
)

// TestSubsurfaceKeepsAuthoredWidths checks that a material's channel
// diffusion widths survive construction, and that zero share is disabled.
func TestSubsurfaceKeepsAuthoredWidths(t *testing.T) {
	profile := SubsurfaceProfile{Radius: [3]float64{.01, .02, .03}, Share: .25}
	made, err := NewSubsurface(profile)
	if err != nil || !made.Enabled() || made.Profile() != profile {
		t.Fatalf("authored subsurface = %+v, %v", made.Profile(), err)
	}
	profile.Share = 0
	made, err = NewSubsurface(profile)
	if err != nil || made.Enabled() || made.Profile() != (SubsurfaceProfile{}) {
		t.Fatalf("disabled subsurface = %+v, %v", made.Profile(), err)
	}
}

// TestSubsurfaceRejectsInvalidProfiles checks share and width bounds before
// they reach the renderer's diffusion support search.
func TestSubsurfaceRejectsInvalidProfiles(t *testing.T) {
	for _, profile := range []SubsurfaceProfile{
		{Radius: [3]float64{1, 1, 1}, Share: 1.1},
		{Radius: [3]float64{1, 0, 1}, Share: .25},
		{Radius: [3]float64{1, 1, math.MaxFloat64}, Share: .25},
	} {
		if made, err := NewSubsurface(profile); made.Enabled() || err == nil {
			t.Errorf("accepted invalid subsurface %+v", profile)
		}
	}
}

// TestThinTissueScalesAnIndependentLayerStack checks a two-layer
// pure absorber against Beer attenuation at half of the authored depth.
func TestThinTissueScalesAnIndependentLayerStack(t *testing.T) {
	layers := []tissue.Layer{
		{Thickness: .125, Absorption: maths.RGB(2, 4, 6)},
		{Thickness: .375, Absorption: maths.RGB(2, 0, 2)},
	}
	made, err := NewThinTissue(layers, .25)
	if err != nil || !made.Enabled() || made.Share() != .25 || made.MaxThickness() != .5 {
		t.Fatalf("authored tissue: enabled %t, share %g, depth %g, error %v",
			made.Enabled(), made.Share(), made.MaxThickness(), err)
	}
	layers[0].Absorption = maths.Grey(0)
	through := made.Transmittance(.25)
	want := maths.RGB(math.Exp(-.5), math.Exp(-.25), math.Exp(-.75))
	const tolerance = 1e-15
	if !nearly(through.R, want.R, tolerance) ||
		!nearly(through.G, want.G, tolerance) ||
		!nearly(through.B, want.B, tolerance) {
		t.Errorf("half-depth tissue transmittance = %v, want %v", through, want)
	}
	for _, depth := range []float64{-1, 0, .51, math.NaN()} {
		if got := made.Transmittance(depth); got != (maths.Light{}) {
			t.Errorf("unsupported depth %g transmitted %v", depth, got)
		}
	}
}

// TestThinTissueRequiresARepresentableEnabledSlab distinguishes a disabled
// response from an active slab with an invalid optical layer or total depth.
func TestThinTissueRequiresARepresentableEnabledSlab(t *testing.T) {
	invalidLayer := []tissue.Layer{{Thickness: -1}}
	made, err := NewThinTissue(invalidLayer, 0)
	if err != nil || made.Enabled() || made.Share() != 0 || made.MaxThickness() != 0 ||
		made.Transmittance(.1) != (maths.Light{}) {
		t.Fatalf("disabled tissue enabled transport or rejected unused layers: %v", err)
	}
	for _, check := range []struct {
		layers []tissue.Layer
		share  float64
	}{
		{nil, math.NaN()},
		{invalidLayer, .5},
		{nil, .5},
		{[]tissue.Layer{{Thickness: math.MaxFloat64}, {Thickness: math.MaxFloat64}}, .5},
	} {
		if made, err := NewThinTissue(check.layers, check.share); made.Enabled() || err == nil {
			t.Errorf("accepted invalid slab %+v at share %g", check.layers, check.share)
		}
	}
}
