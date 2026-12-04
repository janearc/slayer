package carve

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// A regular icosahedron uses 20 bounding planes. Allow up to 32.
const mostPlanes = 32

type halfSpace struct {
	normal maths.Vec
	offset float64
}

type convexSolid struct {
	Box
	planes []halfSpace
}

// check checks the clip box and the authored plane equations.
func (convex Convex) check() error {
	if err := (Box{Min: convex.Min, Max: convex.Max}).check(); err != nil {
		return err
	}
	if len(convex.Planes) == 0 || len(convex.Planes) > mostPlanes {
		return fmt.Errorf("convex needs between one and %d planes", mostPlanes)
	}
	for i, plane := range convex.Planes {
		if len(plane) != axes+1 {
			return fmt.Errorf("convex plane %d needs four coefficients", i)
		}
		norm := math.Hypot(math.Hypot(plane[0], plane[1]), plane[2])
		if !(norm > 0) || math.IsInf(norm, 0) ||
			math.IsInf(plane[3]/norm, 0) || math.IsNaN(plane[3]) {
			return fmt.Errorf("convex plane %d needs a finite offset and a finite nonzero normal", i)
		}
	}
	return nil
}

// solid normalizes the clipping planes before evaluating their distances.
func (convex Convex) solid() convexSolid {
	made := convexSolid{Box: Box{Min: convex.Min, Max: convex.Max}}
	for _, plane := range convex.Planes {
		norm := math.Hypot(math.Hypot(plane[0], plane[1]), plane[2])
		made.planes = append(made.planes, halfSpace{
			normal: maths.V(plane[0]/norm, plane[1]/norm, plane[2]/norm),
			offset: plane[3] / norm,
		})
	}
	return made
}

// distance takes the largest signed distance among the box and planes.
func (convex convexSolid) distance(p maths.Vec) float64 {
	d := convex.Box.distance(p)
	for _, plane := range convex.planes {
		d = math.Max(d, dot(plane.normal, p)-plane.offset)
	}
	return d
}
