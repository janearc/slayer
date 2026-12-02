package sky

import (
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestCloudedGradientIsLocalToItsPuff(t *testing.T) {
	base := Gradient{Horizon: maths.RGB(.58, .71, .87), Zenith: maths.RGB(.16, .34, .64), Ground: maths.RGB(.12, .15, .09)}
	puff := NewPuff(30*maths.Degree, 18*maths.Degree, 6*maths.Degree, 31)
	clouded := Clouded{Base: base, Puffs: []Puff{puff}}
	if got, clear := clouded.Light(puff.centre), base.Light(puff.centre); got.R <= clear.R {
		t.Fatalf("cloud centre was not lit: %v, clear %v", got, clear)
	}
	for _, direction := range []maths.Vec{maths.ZAxis, maths.YAxis.Scale(-1)} {
		if got, want := clouded.Light(direction), base.Light(direction); got != want {
			t.Errorf("uncovered direction %v gave %v, want %v", direction, got, want)
		}
	}
}
