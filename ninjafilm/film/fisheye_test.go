package film

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestFisheyeMapsFilmRadiusToAngle(t *testing.T) {
	lens := Fisheye{Wide: math.Pi}
	edge := lens.RayThrough(99, 49, .5, .5, 100, 100, maths.Band{})
	if edge.Dir.Sub(maths.XAxis).Len() > 1e-12 {
		t.Errorf("180 degree gate edge points %v", edge.Dir)
	}
	mid := lens.RayThrough(74, 49, .5, .5, 100, 100, maths.Band{})
	if math.Abs(mid.Dir.Dot(maths.ZAxis)+math.Sqrt(.5)) > 1e-12 {
		t.Errorf("half the radius should be 45 degrees: %v", mid.Dir)
	}
}
