package voxel

import (
	"fmt"
	"slices"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

// PaintedSurface is the exterior occupied surface with one palette entry.
type PaintedSurface struct {
	Paint Voxel
	Mesh  shape.Shape
}

// mostSurfaceQuads caps pathological patterns before triangulation can
// allocate geometry for an entire checkerboard volume.
const mostSurfaceQuads = 1 << 19

type skinPanel struct {
	positions []maths.Vec
	faces     [][3]int
}

// Surface wraps the occupied cubes in flat exterior meshes. Same-paint
// faces in a plane are joined into rectangles. Interfaces between filled
// cubes are omitted, and empty openings and cavities stay open.
func (g *Grid) Surface() ([]PaintedSurface, error) {
	dims := [3]int{g.nx, g.ny, g.nz}
	palette := make([][]shape.MeshMember, len(g.Palette))
	total := 0
	for axis := range dims {
		for _, sign := range []int{-1, 1} {
			panels, err := g.panels(dims, axis, sign, &total)
			if err != nil {
				return nil, err
			}
			for paint, panel := range panels {
				if len(panel.faces) == 0 {
					continue
				}
				part, err := shape.NewMesh(panel.positions, panel.faces, nil, false)
				if err != nil {
					return nil, fmt.Errorf("voxel surface paint %d: %w", paint, err)
				}
				palette[paint] = append(palette[paint], shape.MeshMember{
					Mesh: part, Space: maths.Local()})
			}
		}
	}
	return paintedSurfaces(palette)
}

// paintedSurfaces collects nonempty mesh groups under their palette values.
func paintedSurfaces(palette [][]shape.MeshMember) ([]PaintedSurface, error) {
	var surfaces []PaintedSurface
	for paint, members := range palette {
		if len(members) == 0 {
			continue
		}
		mesh, err := shape.NewMeshGroup(members)
		if err != nil {
			return nil, fmt.Errorf("voxel surface paint %d: %w", paint, err)
		}
		surfaces = append(surfaces, PaintedSurface{Paint: Voxel(paint), Mesh: mesh})
	}
	if len(surfaces) == 0 {
		return nil, fmt.Errorf("voxel surface has no filled cubes")
	}
	return surfaces, nil
}

// panels makes meshes separately by facing direction. An edge shared only
// by diagonally touching cubes cannot make a nonmanifold edge in one mesh.
func (g *Grid) panels(dims [3]int, axis, sign int, total *int) ([]skinPanel, error) {
	u, v := (axis+1)%3, (axis+2)%3
	width, height := dims[u], dims[v]
	mask := make([]Voxel, width*height)
	panels := make([]skinPanel, len(g.Palette))
	for slice := range dims[axis] {
		g.surfaceMask(mask, dims, axis, sign, slice)
		for at, paint := range mask {
			if paint == Empty {
				continue
			}
			x, y := at%width, at/width
			w, h := cutRectangle(mask, width, height, x, y, paint)
			*total++
			if *total > mostSurfaceQuads {
				return nil, fmt.Errorf("voxel surface exceeds %d rectangles", mostSurfaceQuads)
			}
			plane := slice
			if sign > 0 {
				plane++
			}
			corners := g.surfaceCorners(axis, plane, x, y, w, h)
			panels[paint].quad(corners, sign)
		}
	}
	return panels, nil
}

// surfaceMask marks exposed faces on one side of a lattice slice.
func (g *Grid) surfaceMask(mask []Voxel, dims [3]int, axis, sign, slice int) {
	u, v := (axis+1)%3, (axis+2)%3
	for y := range dims[v] {
		for x := range dims[u] {
			var cell [3]int
			cell[axis], cell[u], cell[v] = slice, x, y
			paint := g.At(cell[0], cell[1], cell[2])
			cell[axis] += sign
			if g.At(cell[0], cell[1], cell[2]) != Empty {
				paint = Empty
			}
			mask[y*dims[u]+x] = paint
		}
	}
}

// cutRectangle finds a contiguous same-paint rectangle starting at the given mask cell.
func cutRectangle(mask []Voxel, stride, height, x, y int, paint Voxel) (int, int) {
	w := 1
	for x+w < stride && mask[y*stride+x+w] == paint {
		w++
	}
	h := 1
	for y+h < height {
		row := mask[(y+h)*stride+x : (y+h)*stride+x+w]
		if slices.ContainsFunc(row, func(cell Voxel) bool { return cell != paint }) {
			break
		}
		h++
	}
	for row := y; row < y+h; row++ {
		clear(mask[row*stride+x : row*stride+x+w])
	}
	return w, h
}

// surfaceCorners places the four corners of a mask rectangle on the selected voxel plane.
func (g *Grid) surfaceCorners(axis, plane, x, y, w, h int) [4]maths.Vec {
	var corners [4]maths.Vec
	origin := g.corner()
	for i, point := range [4][2]int{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}} {
		var xyz [3]float64
		xyz[axis] = float64(plane)
		xyz[(axis+1)%3] = float64(point[0])
		xyz[(axis+2)%3] = float64(point[1])
		corners[i] = origin.Add(maths.V(xyz[0], xyz[1], xyz[2]).Scale(g.size))
	}
	return corners
}

// quad emits two triangles with winding set by the exposed face direction.
func (panel *skinPanel) quad(corners [4]maths.Vec, sign int) {
	start := len(panel.positions)
	if sign < 0 {
		corners[1], corners[3] = corners[3], corners[1]
	}
	panel.positions = append(panel.positions, corners[:]...)
	panel.faces = append(panel.faces, [3]int{start, start + 1, start + 2},
		[3]int{start, start + 2, start + 3})
}
