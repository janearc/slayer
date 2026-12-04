package texture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// GroundStrip describes a soft-edged ribbon along a ground segment.
type GroundStrip struct {
	From, To maths.Vec
	Width    float64
}

const coverCellM = 16

type coverCell struct{ x, z int64 }

type coverStrips struct {
	cells map[coverCell][]GroundStrip
	wide  []GroundStrip
}

// coverCellOf maps a ground point to the spatial index’s XZ cell.
func coverCellOf(x, z float64) coverCell {
	return coverCell{int64(math.Floor(x / coverCellM)), int64(math.Floor(z / coverCellM))}
}

// indexCoverStrips indexes each ground strip in the cells its bounds overlap.
func indexCoverStrips(strips []GroundStrip) coverStrips {
	if len(strips) == 0 {
		return coverStrips{}
	}
	index := coverStrips{cells: make(map[coverCell][]GroundStrip)}
	for _, strip := range strips {
		reach := strip.Width/2 + strip.edge()
		first := coverCellOf(min(strip.From.X, strip.To.X)-reach, min(strip.From.Z, strip.To.Z)-reach)
		last := coverCellOf(max(strip.From.X, strip.To.X)+reach, max(strip.From.Z, strip.To.Z)+reach)
		if last.x-first.x > 64 || last.z-first.z > 64 || (last.x-first.x+1)*(last.z-first.z+1) > 64 {
			index.wide = append(index.wide, strip)
			continue
		}
		for x := first.x; x <= last.x; x++ {
			for z := first.z; z <= last.z; z++ {
				cell := coverCell{x, z}
				index.cells[cell] = append(index.cells[cell], strip)
			}
		}
	}
	return index
}

// edge chooses a narrow transition based on strip width.
func (strip GroundStrip) edge() float64 { return min(.20, strip.Width*.12) }

// weight measures the ground point’s blend across this strip’s edge.
func (strip GroundStrip) weight(point maths.Vec) float64 {
	dx, dz := strip.To.X-strip.From.X, strip.To.Z-strip.From.Z
	x, z := point.X-strip.From.X, point.Z-strip.From.Z
	at := min(1, max(0, (x*dx+z*dz)/max(math.SmallestNonzeroFloat64, dx*dx+dz*dz)))
	distance := math.Hypot(x-at*dx, z-at*dz)
	half, edge := strip.Width/2, strip.edge()
	return 1 - maths.Smooth(half-edge, half+edge, distance)
}

// weight combines the ground-strip weights available in the point’s cell.
func (index coverStrips) weight(point maths.Vec) float64 {
	if index.cells == nil {
		return 1
	}
	weight := 0.0
	for _, strip := range index.cells[coverCellOf(point.X, point.Z)] {
		weight = max(weight, strip.weight(point))
	}
	for _, strip := range index.wide {
		weight = max(weight, strip.weight(point))
	}
	return weight
}
