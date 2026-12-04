package voxel

import (
	"fmt"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

// Each lattice cube is split around its 0–7 diagonal. Adjacent cubes
// then triangulate their shared face the same way.
var voxelTetrahedra = [6][4]int{
	{0, 1, 3, 7}, {0, 1, 5, 7}, {0, 2, 3, 7},
	{0, 2, 6, 7}, {0, 4, 5, 7}, {0, 4, 6, 7},
}

type latticePoint [3]int
type latticeEdge struct{ inside, outside latticePoint }
type voxelTriangle struct {
	corners [3]int
	paint   Voxel
}

type fittedSurface struct {
	grid     *Grid
	amount   float64
	edges    map[latticeEdge]int
	coverage map[latticePoint]float64
	points   []maths.Vec
	floor    []bool
	faces    []voxelTriangle
	field    SurfaceField
	failure  error
}

// FittedSurface contours the boundary of the occupied cells, then relaxes
// the surface and computes shared normals before splitting it by paint.
// Zero uses the exact, flat voxel shell. Positive amounts up to one round
// the silhouette while keeping the same inside/outside samples.
func (g *Grid) FittedSurface(amount float64) ([]PaintedSurface, error) {
	return g.FittedSurfaceWith(amount, nil)
}

// SmoothingVertex describes a fitted vertex and its incident-triangle
// weighted neighbour mean. Positions use grid-local world units.
type SmoothingVertex struct {
	Point, NeighbourMean maths.Vec
	Amount               float64
}

// FittedSurfaceWith replaces the default positional relaxation with a
// simultaneous custom pass. Floor vertices retain their original height.
func (g *Grid) FittedSurfaceWith(amount float64,
	smooth func(SmoothingVertex) maths.Vec) ([]PaintedSurface, error) {
	if !(amount >= 0 && amount <= 1) {
		return nil, fmt.Errorf("voxel mesh smoothing must be between zero and one")
	}
	if amount == 0 && smooth == nil {
		return g.Surface()
	}
	skin := fittedSurface{grid: g, amount: amount,
		edges: make(map[latticeEdge]int), coverage: make(map[latticePoint]float64)}
	for z := -1; z < g.nz; z++ {
		for y := -1; y < g.ny; y++ {
			for x := -1; x < g.nx; x++ {
				if err := skin.cube(x, y, z); err != nil {
					return nil, err
				}
			}
		}
	}
	if len(skin.faces) == 0 {
		return nil, fmt.Errorf("voxel surface has no filled cubes")
	}
	count := skin.valence()
	if smooth == nil {
		skin.relax(count)
	} else if err := skin.customSmooth(count, smooth); err != nil {
		return nil, err
	}
	return skin.painted(count)
}

// cube samples a lattice cube and contours its tetrahedra.
func (skin *fittedSurface) cube(x, y, z int) error {
	var points [8]latticePoint
	var paint [8]Voxel
	filled := 0
	for i := range points {
		points[i] = latticePoint{x + (i & 1), y + ((i >> 1) & 1), z + (i >> 2)}
		paint[i] = skin.sample(points[i])
		if paint[i] != Empty {
			filled++
		}
	}
	if skin.failure != nil {
		return skin.failure
	}
	if filled == 0 || filled == len(points) {
		return nil
	}
	if len(skin.faces) > 2*mostSurfaceQuads-12 {
		return fmt.Errorf("fitted voxel surface exceeds %d triangles", 2*mostSurfaceQuads)
	}
	for _, tetra := range voxelTetrahedra {
		skin.contour(tetra, points, paint)
	}
	return skin.failure
}

type crossing struct {
	corner int
	paint  Voxel
}

// contour splits the occupied and empty corners of a tetrahedron into surface triangles.
func (skin *fittedSurface) contour(tetra [4]int, points [8]latticePoint, paint [8]Voxel) {
	var inside, outside [4]int
	var ni, no int
	for _, index := range tetra {
		if paint[index] != Empty {
			inside[ni] = index
			ni++
		} else {
			outside[no] = index
			no++
		}
	}
	if ni == 0 || no == 0 {
		return
	}
	cut := func(i, j int) crossing {
		in, out := inside[i], outside[j]
		return crossing{skin.vertex(points[in], points[out]), paint[in]}
	}
	out := outside[0]
	in := inside[0]
	normal := points[out].vec().Sub(points[in].vec())
	switch ni {
	case 1:
		skin.triangle(cut(0, 0), cut(0, 1), cut(0, 2), normal)
	case 2:
		a, b, c, d := cut(0, 0), cut(1, 0), cut(1, 1), cut(0, 1)
		skin.triangle(a, b, c, normal)
		skin.triangle(a, c, d, normal)
	case 3:
		skin.triangle(cut(0, 0), cut(1, 0), cut(2, 0), normal)
	}
}

// vec converts lattice indices to vector components without changing units.
func (point latticePoint) vec() maths.Vec {
	return maths.V(float64(point[0]), float64(point[1]), float64(point[2]))
}

// vertex reuses or creates the surface crossing for an occupied-to-empty edge.
func (skin *fittedSurface) vertex(in, out latticePoint) int {
	edge := latticeEdge{in, out}
	if at, known := skin.edges[edge]; known {
		return at
	}
	t := skin.crossing(in, out)
	floor := skin.field == nil && in[1] == 0 && out[1] == -1
	if floor {
		t = 0.5
	}
	at := len(skin.points)
	skin.points = append(skin.points, in.vec().Scale(1-t).Add(out.vec().Scale(t)))
	skin.floor = append(skin.floor, floor)
	skin.edges[edge] = at
	return at
}

// value uses a 3×3×3 binomial kernel, mixed with enough of the original
// sample to keep its sign at the contour. Thin parts still have a surface.
func (skin *fittedSurface) value(at latticePoint) float64 {
	if value, known := skin.coverage[at]; known {
		return value
	}
	weights := [3]int{1, 2, 1}
	sum := 0
	for z, wz := range weights {
		for y, wy := range weights {
			for x, wx := range weights {
				if skin.grid.At(at[0]+x-1, at[1]+y-1, at[2]+z-1) != Empty {
					sum += wx * wy * wz
				}
			}
		}
	}
	blend := 0.48 * skin.amount
	value := float64(sum) * blend / 64
	if skin.grid.At(at[0], at[1], at[2]) != Empty {
		value += 1 - blend
	}
	skin.coverage[at] = value
	return value
}

// triangle orients a surface triangle outward and chooses its paint from the crossings.
func (skin *fittedSurface) triangle(a, b, c crossing, out maths.Vec) {
	face := [3]int{a.corner, b.corner, c.corner}
	if triangleNormal(skin.points, face).Dot(out) < 0 {
		face[1], face[2] = face[2], face[1]
	}
	paint := a.paint
	if b.paint == c.paint {
		paint = b.paint
	}
	skin.faces = append(skin.faces, voxelTriangle{face, paint})
}

// triangleNormal returns the oriented cross product before unit normalization.
func triangleNormal(points []maths.Vec, face [3]int) maths.Vec {
	a := points[face[0]]
	return points[face[1]].Sub(a).Cross(points[face[2]].Sub(a))
}

// valence counts adjacent corners with their triangle incidences.
func (skin *fittedSurface) valence() []int {
	count := make([]int, len(skin.points))
	for _, face := range skin.faces {
		for _, corner := range face.corners {
			count[corner] += 2
		}
	}
	return count
}

// relax rounds the fitted surface with paired passes that limit shrinkage.
func (skin *fittedSurface) relax(count []int) {
	sums := make([]maths.Vec, len(skin.points))
	// Paired positive and negative passes round the contour with much less
	// shrinkage than a repeated average.
	for range 8 {
		skin.relaxPass(sums, count, 0.72*skin.amount)
		skin.relaxPass(sums, count, -0.50*skin.amount)
	}
}

// relaxPass moves each vertex toward or away from its neighbour average and pins the floor.
func (skin *fittedSurface) relaxPass(sums []maths.Vec, count []int, fraction float64) {
	skin.neighbours(sums, skin.points)
	for i, point := range skin.points {
		p := point.Add(sums[i].Scale(1 / float64(count[i])).Sub(point).Scale(fraction))
		if skin.floor[i] {
			p.Y = -0.5
		}
		skin.points[i] = p
	}
}

// neighbours accumulates the two other corners of every face incident on each vertex.
func (skin *fittedSurface) neighbours(sums, values []maths.Vec) {
	clear(sums)
	for _, face := range skin.faces {
		a, b, c := face.corners[0], face.corners[1], face.corners[2]
		sums[a] = sums[a].Add(values[b]).Add(values[c])
		sums[b] = sums[b].Add(values[c]).Add(values[a])
		sums[c] = sums[c].Add(values[a]).Add(values[b])
	}
}

type paintMesh struct {
	corners map[int]int
	points  []maths.Vec
	normals []maths.Vec
	faces   [][3]int
}

// normals combines incident face normals into the fitted vertex normals.
func (skin *fittedSurface) normals(count []int) []maths.Vec {
	normals := make([]maths.Vec, len(skin.points))
	for _, face := range skin.faces {
		normal := triangleNormal(skin.points, face.corners)
		for _, corner := range face.corners {
			normals[corner] = normals[corner].Add(normal)
		}
	}
	for i, normal := range normals {
		normals[i] = normal.Unit()
	}
	// Smooth the lighting independently of the silhouette so a small
	// change in a triangle's tilt cannot produce a dark band on a curve.
	sums := make([]maths.Vec, len(normals))
	fraction := 0.65 * skin.amount
	for range 4 {
		skin.neighbours(sums, normals)
		for i, normal := range normals {
			filtered := normal.Scale(1 - fraction).Add(sums[i].Scale(fraction / float64(count[i])))
			if filtered != (maths.Vec{}) {
				normals[i] = filtered.Unit()
			}
		}
	}
	return normals
}

// painted converts the fitted triangles into surface meshes grouped by paint.
func (skin *fittedSurface) painted(count []int) ([]PaintedSurface, error) {
	normals := skin.normals(count)
	origin := skin.grid.centre(0, 0, 0)
	for i, point := range skin.points {
		skin.points[i] = origin.Add(point.Scale(skin.grid.size))
	}
	var paints [256]paintMesh
	for _, face := range skin.faces {
		paints[face.paint].add(face.corners, skin.points, normals)
	}
	var result []PaintedSurface
	for paint, part := range paints {
		if len(part.faces) == 0 {
			continue
		}
		mesh, err := shape.NewSurfaceMesh(part.points, part.faces, part.normals)
		if err != nil {
			return nil, fmt.Errorf("fitted voxel paint %d: %w", paint, err)
		}
		result = append(result, PaintedSurface{Paint: Voxel(paint), Mesh: mesh})
	}
	return result, nil
}

// add adds one face while reusing each source corner already in the paint mesh.
func (part *paintMesh) add(face [3]int, points, normals []maths.Vec) {
	if part.corners == nil {
		part.corners = make(map[int]int)
	}
	var remapped [3]int
	for i, corner := range face {
		local, known := part.corners[corner]
		if !known {
			local = len(part.points)
			part.corners[corner] = local
			part.points = append(part.points, points[corner])
			part.normals = append(part.normals, normals[corner])
		}
		remapped[i] = local
	}
	part.faces = append(part.faces, remapped)
}
