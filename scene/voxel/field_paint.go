package voxel

import "fmt"

// Split shared edges at paint transitions before publishing the per-paint
// meshes. All new points lie on the original triangles.
func (skin *fittedSurface) dividePaint() error {
	paints := make([]Voxel, len(skin.points))
	for i, point := range skin.points {
		_, paints[i] = skin.fieldAt(point)
	}
	cuts := make(map[surfaceEdge]int)
	divided := make([]voxelTriangle, 0, len(skin.faces))
	for _, face := range skin.faces {
		divided = skin.paintFace(divided, face, paints, cuts)
		if len(divided) > 2*mostSurfaceQuads {
			return fmt.Errorf("painted voxel surface exceeds %d triangles", 2*mostSurfaceQuads)
		}
	}
	skin.faces = divided
	return skin.failure
}

// paintFace divides a triangle where its corners have different paint.
func (skin *fittedSurface) paintFace(out []voxelTriangle, face voxelTriangle,
	paints []Voxel, cuts map[surfaceEdge]int) []voxelTriangle {
	a, b, c := face.corners[0], face.corners[1], face.corners[2]
	if paints[a] != Empty && paints[a] == paints[b] && paints[a] == paints[c] {
		face.paint = paints[a]
		return append(out, face)
	}
	// Rotate a two-paint triangle so the lone corner comes first.
	for range 3 {
		if paints[b] == paints[c] && paints[a] != Empty && paints[b] != Empty {
			ab := skin.paintCut(a, b, paints, cuts)
			ca := skin.paintCut(c, a, paints, cuts)
			return append(out,
				voxelTriangle{[3]int{a, ab, ca}, paints[a]},
				voxelTriangle{[3]int{ab, b, c}, paints[b]},
				voxelTriangle{[3]int{ab, c, ca}, paints[b]},
			)
		}
		a, b, c = b, c, a
	}
	return skin.paintFan(out, face, paints, cuts)
}

// A junction with three colours, or an ambiguous field value, uses a
// fan. Its perimeter uses exactly the same cut as the adjacent triangle.
func (skin *fittedSurface) paintFan(out []voxelTriangle, face voxelTriangle,
	paints []Voxel, cuts map[surfaceEdge]int) []voxelTriangle {
	var boundary [3]int
	changes := 0
	for i, a := range face.corners {
		b := face.corners[(i+1)%3]
		boundary[i] = -1
		if paints[a] != Empty && paints[b] != Empty && paints[a] != paints[b] {
			boundary[i] = skin.paintCut(a, b, paints, cuts)
			changes++
		}
	}
	if changes == 0 {
		return append(out, face)
	}
	a, b, c := face.corners[0], face.corners[1], face.corners[2]
	centre := len(skin.points)
	skin.points = append(skin.points, skin.points[a].Add(skin.points[b]).Add(skin.points[c]).Scale(1.0/3))
	for i, start := range face.corners {
		end := face.corners[(i+1)%3]
		if cut := boundary[i]; cut >= 0 {
			out = append(out,
				voxelTriangle{[3]int{start, cut, centre}, paints[start]},
				voxelTriangle{[3]int{cut, end, centre}, paints[end]},
			)
		} else {
			paint := paints[start]
			if paint == Empty {
				paint = paints[end]
			}
			if paint == Empty {
				paint = face.paint
			}
			out = append(out, voxelTriangle{[3]int{start, end, centre}, paint})
		}
	}
	return out
}

// paintCut shares the split vertex for an edge so adjacent faces agree.
func (skin *fittedSurface) paintCut(a, b int, paints []Voxel, cuts map[surfaceEdge]int) int {
	edge := edgeOf(a, b)
	if known, ok := cuts[edge]; ok {
		return known
	}
	start := skin.points[edge[0]]
	delta := skin.points[edge[1]].Sub(start)
	lo, hi := fieldInset, 1-fieldInset
	for range 12 {
		middle := (lo + hi) / 2
		_, paint := skin.fieldAt(start.Add(delta.Scale(middle)))
		if paint == paints[edge[0]] {
			lo = middle
		} else {
			hi = middle
		}
	}
	cut := len(skin.points)
	skin.points = append(skin.points, start.Add(delta.Scale((lo+hi)/2)))
	cuts[edge] = cut
	return cut
}
