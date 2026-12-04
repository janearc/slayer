package seasonal

import (
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
)

const (
	spaceZero = 0
	spaceOne  = 1
	spaceHalf = .5
	fullTurn  = 2 * math.Pi
	picking   = 0
	growing   = 1
)

type span struct{ least, most float64 }

// pick interpolates the authored interval by the supplied share.
func (s span) pick(v float64) float64 { return s.least + (s.most-s.least)*v }

// count picks an integer inside the authored interval.
func (s span) count(v float64) int { return maths.CountBetween(s.least, s.most, v) }

// positive requires a positive finite plant dimension.
func positive(v float64) bool { return v > 0 && !math.IsInf(v, 0) }

type face = [3]maths.Vec
type surface []face

// placed applies the requested placement to each surface corner.
func (s surface) placed(p maths.Subspace) surface { return geometry.Placed(s, p) }

// meshed converts the surface to a checked triangle mesh.
func (s surface) meshed() (*mesh.Mesh, error) { return geometry.FaceMesh(s, nil) }

// enclosing returns the box that contains both input boxes.
func enclosing(a, b maths.Box) maths.Box { return geometry.Enclosing(a, b) }

// transformed bounds the box after applying the supplied placement.
func transformed(a maths.Box, b maths.Subspace) maths.Box { return geometry.Transformed(a, b) }

// quad appends the two triangles of a surface quad.
func quad(s surface, a, b, c, d maths.Vec) surface { return geometry.Quad(s, a, b, c, d) }

type cut struct{ around int }
