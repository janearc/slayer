package mesh

import "github.com/janearc/slayer/maths"

// NearestRestPoint returns the rest-space coordinate corresponding to
// the point on the posed mesh nearest the supplied local coordinate.
func (made *Mesh) NearestRestPoint(point maths.Vec) (maths.Vec, bool) {
	if !made.Posed() {
		return maths.Vec{}, false
	}
	face, weights, _ := made.nearest(point)
	if face < 0 {
		return maths.Vec{}, false
	}
	return made.RestPointAt(Met{face: face, weights: weights})
}
