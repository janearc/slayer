package terrace

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The survey is the map's own ground: two triangles to a cell, each cut
// from the cell's north-west corner to its south-east, as the terrain's
// mesh is and as made ground is laid along. The height is straight across
// each triangle, so a contour is a straight run across each.

// the number of the next sample along a way of the map, and of the last
// cell's first sample from the map's count of samples. Defined.
const (
	nextSample = 1
	lastCell   = 2
)

// surveyed is the survey's height over the floor at a place, held to the
// map's edge.
func (laid Laid) surveyed(x, z float64) float64 {
	across, down, step := laid.survey.Size()
	x = min(max(x/step, 0), float64(across-nextSample))
	z = min(max(z/step, 0), float64(down-nextSample))
	column, row := min(across-lastCell, int(x)), min(down-lastCell, int(z))
	east, south := x-float64(column), z-float64(row)
	northWest := laid.survey.At(column, row)
	northEast := laid.survey.At(column+nextSample, row)
	southWest := laid.survey.At(column, row+nextSample)
	southEast := laid.survey.At(column+nextSample, row+nextSample)
	if east >= south {
		return northWest + east*(northEast-northWest) +
			south*(southEast-northEast) - laid.floor
	}
	return northWest + south*(southWest-northWest) +
		east*(southEast-southWest) - laid.floor
}

// within is the parts of the survey's triangles inside the outline, each
// with its triangle's slope.
func (laid Laid) within() []patch {
	across, down, step := laid.survey.Size()
	low, high := boundsOf(laid.flight.Outline)
	first := max(int(math.Floor(low[0]/step)), 0)
	last := min(int(math.Floor(high[0]/step)), across-lastCell)
	top := max(int(math.Floor(low[1]/step)), 0)
	bottom := min(int(math.Floor(high[1]/step)), down-lastCell)
	var inside []patch
	for row := top; row <= bottom; row++ {
		for column := first; column <= last; column++ {
			for _, shape := range laid.cell(column, row) {
				part := laid.inside(shape)
				if part.solid() {
					inside = append(inside, patch{shape: part,
						slope: slopeOf(shape)})
				}
			}
		}
	}
	return inside
}

// boundsOf is the least and most x and z of an outline's corners.
func boundsOf(outline [][2]float64) (low, high [2]float64) {
	low = [2]float64{math.Inf(1), math.Inf(1)}
	high = [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, point := range outline {
		low = [2]float64{min(low[0], point[0]), min(low[1], point[1])}
		high = [2]float64{max(high[0], point[0]), max(high[1], point[1])}
	}
	return low, high
}

// cell is a cell's two triangles, from its north-west corner to its
// south-east: the north-east one and the south-west one.
func (laid Laid) cell(column, row int) [2]polygon {
	sample := func(east, south int) corner {
		_, _, step := laid.survey.Size()
		height := laid.survey.At(east, south) - laid.floor
		return corner{x: float64(east) * step, z: float64(south) * step,
			y: height, h: height, normal: maths.YAxis}
	}
	northWest := sample(column, row)
	northEast := sample(column+nextSample, row)
	southWest := sample(column, row+nextSample)
	southEast := sample(column+nextSample, row+nextSample)
	sides := []int{inner, inner, inner}
	return [2]polygon{
		{corners: []corner{northWest, southEast, northEast}, sides: sides},
		{corners: []corner{northWest, southWest, southEast}, sides: sides}}
}

// inside is the part of a polygon inside the outline, its new sides along
// the outline.
func (laid Laid) inside(shape polygon) polygon {
	for _, each := range laid.sides {
		shape = shape.keep(shape.inward(each), rim)
	}
	return shape
}

// slopeOf is a triangle's slope, rise over run.
func slopeOf(shape polygon) float64 {
	at := func(index int) maths.Vec {
		point := shape.corners[index]
		return maths.V(point.x, point.h, point.z)
	}
	normal := at(1).Sub(at(0)).Cross(at(2).Sub(at(0)))
	return math.Hypot(normal.X, normal.Z) / math.Abs(normal.Y)
}
