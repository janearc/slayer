package seasonal

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// Ground is the height of the ground under a plant at a point of its own
// frame, x and z, over the plant's foot: nought everywhere for flat
// ground. A plant told its ground roots its stems, lands its roots and
// stops its hanging shoots on it; a plant told none stands on flat ground.
type Ground func(x, z float64) float64

// flat is the ground of a plant told none: level with its foot.
func flat(float64, float64) float64 { return spaceZero }

// footSamples is how many points evenly round a stem's foot the ground
// under it is read at, besides its middle.
const footSamples = 8

// lowestAbout is the lowest of the ground at the middle of a circle and
// at points evenly round it.
func (ground Ground) lowestAbout(middle maths.Vec, radius float64) float64 {
	lowest := ground(middle.X, middle.Z)
	for index := range footSamples {
		sine, cosine := math.Sincos(fullTurn * float64(index) / footSamples)
		lowest = math.Min(lowest, ground(middle.X+radius*cosine,
			middle.Z+radius*sine))
	}
	return lowest
}
