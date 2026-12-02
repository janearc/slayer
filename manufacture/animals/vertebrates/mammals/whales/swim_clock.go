package whales

import (
	"math"
	"time"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// SwimAtTime constructs the swimming model a scene time into the swim: the
// phase is one turn, two pi radians, for each of the profile's cycles.
func (p Profile) SwimAtTime(at time.Duration, place maths.Subspace) ([]thing.Thing, error) {
	return p.Swim(2*math.Pi*at.Seconds()/p.Cycle, place)
}
