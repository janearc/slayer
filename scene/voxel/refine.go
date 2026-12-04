package voxel

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// Bound local refinement to one eighth of a base edge, and share one
// midpoint per requested edge across every triangle that uses it.
const fieldRefinementPasses = 3

type surfaceEdge [2]int

// edgeOf assigns an unordered vertex pair a stable key.
func edgeOf(a, b int) surfaceEdge { return surfaceEdge{min(a, b), max(a, b)} }

// refine splits shared edges to improve the fit to the authored field.
func (skin *fittedSurface) refine(tolerance float64) error {
	for range fieldRefinementPasses {
		splits := make(map[surfaceEdge]int)
		for _, face := range skin.faces {
			for i, a := range face.corners {
				edge := edgeOf(a, face.corners[(i+1)%3])
				if _, done := splits[edge]; done {
					continue
				}
				splits[edge] = skin.splitPoint(edge, tolerance)
			}
		}
		if skin.failure != nil {
			return skin.failure
		}
		refined := make([]voxelTriangle, 0, len(skin.faces))
		for _, face := range skin.faces {
			pieces, count := splitFace(face, splits)
			refined = append(refined, pieces[:count]...)
			if len(refined) > 2*mostSurfaceQuads {
				return fmt.Errorf("refined voxel surface exceeds %d triangles", 2*mostSurfaceQuads)
			}
		}
		if len(refined) == len(skin.faces) {
			return nil
		}
		skin.faces = refined
	}
	return nil
}

// splitPoint finds a refined point for the edge when the field error exceeds tolerance.
func (skin *fittedSurface) splitPoint(edge surfaceEdge, tolerance float64) int {
	a, b := skin.points[edge[0]], skin.points[edge[1]]
	middle := a.Add(b).Scale(0.5)
	distance, _ := skin.fieldAt(middle)
	if math.Abs(distance) <= tolerance {
		return -1
	}
	point := skin.project(middle, a.Sub(b).Len()/2)
	if point == middle {
		return -1
	}
	at := len(skin.points)
	skin.points = append(skin.points, point)
	return at
}

// project moves the candidate point toward the zero crossing within the allowed reach.
func (skin *fittedSurface) project(middle maths.Vec, reach float64) maths.Vec {
	point := middle
	for range 4 {
		distance, _ := skin.fieldAt(point)
		gradient := maths.V(skin.fieldSlope(point, maths.XAxis),
			skin.fieldSlope(point, maths.YAxis), skin.fieldSlope(point, maths.ZAxis))
		length := gradient.Dot(gradient)
		if !(length > 0) {
			return point
		}
		next := point.Sub(gradient.Scale(distance / length))
		if next.Sub(middle).Len() > reach {
			return point
		}
		point = next
	}
	return point
}

// fieldSlope estimates the field slope along an axis by symmetric sampling.
func (skin *fittedSurface) fieldSlope(point, axis maths.Vec) float64 {
	step := axis.Scale(fieldInset)
	a, _ := skin.fieldAt(point.Add(step))
	b, _ := skin.fieldAt(point.Sub(step))
	return (a - b) / (2 * fieldInset)
}

// Each original edge is split in both incident faces. Processing those
// edges in face order preserves winding and leaves no hanging vertices.
func splitFace(face voxelTriangle, splits map[surfaceEdge]int) ([4]voxelTriangle, int) {
	var pieces [4]voxelTriangle
	pieces[0] = face
	count := 1
	for i, a := range face.corners {
		b := face.corners[(i+1)%3]
		middle := splits[edgeOf(a, b)]
		if middle < 0 {
			continue
		}
		for j := range count {
			for k, start := range pieces[j].corners {
				if start != a || pieces[j].corners[(k+1)%3] != b {
					continue
				}
				other := pieces[j].corners[(k+2)%3]
				pieces[j].corners = [3]int{a, middle, other}
				pieces[count] = voxelTriangle{[3]int{middle, b, other}, face.paint}
				count++
				break
			}
		}
	}
	return pieces, count
}
