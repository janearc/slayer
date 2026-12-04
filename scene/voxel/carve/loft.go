package carve

import (
	"fmt"
	"math"
	"sort"

	"github.com/janearc/slayer/maths"
)

// Loft describes a smooth series of cross sections on one axis. Each
// row gives station, centre U and V, half-width, rise, fall and shoulder.
type Loft struct {
	Axis     string      `yaml:"axis"`
	Sections [][]float64 `yaml:"sections"`
}

const (
	loftWidth = iota + 2
	loftRise
	loftFall
	loftShoulder
	loftValues
	loftRowValues      = loftValues + 1
	mostLoftStations   = 64
	leastLoftSpan      = 0.01 // cubes: below one hundredth of a cell
	leastLoftShoulder  = 0.01 // fraction of the section width
	mostLoftCoordinate = 1e6  // cubes
	// Near the outer edge, this share lets a broad shoulder keep a thin web.
	loftEdgeShare = 0.17
)

type loftStation struct {
	at             float64
	value, tangent [loftValues]float64
}

type loftSolid struct {
	order     [3]int
	stations  []loftStation
	low, high maths.Vec
}

// check validates the loft axis and its ordered positive cross sections.
func (loft Loft) check() error {
	switch loft.Axis {
	case "x", "y", "z":
	default:
		return fmt.Errorf("loft axis %q is one of x, y, z", loft.Axis)
	}
	if len(loft.Sections) < 2 || len(loft.Sections) > mostLoftStations {
		return fmt.Errorf("loft needs between 2 and %d sections", mostLoftStations)
	}
	for i, row := range loft.Sections {
		if len(row) != loftRowValues {
			return fmt.Errorf("loft section %d needs %d values", i+1, loftRowValues)
		}
		for _, value := range row {
			if !(math.Abs(value) <= mostLoftCoordinate) {
				return fmt.Errorf("loft section %d is outside the finite authoring range", i+1)
			}
		}
		if i > 0 && !(row[0]-loft.Sections[i-1][0] >= leastLoftSpan) {
			return fmt.Errorf("loft stations must be increasing by at least %g cubes", leastLoftSpan)
		}
		if !(row[1+loftWidth] >= leastLoftSpan && row[1+loftRise] >= leastLoftSpan &&
			row[1+loftFall] >= leastLoftSpan) {
			return fmt.Errorf("loft section %d needs width, rise and fall of at least %g cubes", i+1, leastLoftSpan)
		}
		shoulder := row[1+loftShoulder]
		if !(shoulder >= leastLoftShoulder && shoulder <= 1) {
			return fmt.Errorf("loft section %d needs shoulder from %g to 1", i+1, leastLoftShoulder)
		}
	}
	return nil
}

// solid reorders coordinates to sample cross sections along the authored loft axis.
func (loft Loft) solid() loftSolid {
	order := [3]int{0, 1, 2}
	switch loft.Axis {
	case "y":
		order = [3]int{1, 0, 2}
	case "z":
		order = [3]int{2, 0, 1}
	}
	stations := make([]loftStation, len(loft.Sections))
	for i, row := range loft.Sections {
		stations[i].at = row[0]
		copy(stations[i].value[:], row[1:])
	}
	for i := range stations {
		for field := range loftValues {
			stations[i].tangent[field] = stationTangent(stations, i, field)
		}
	}
	solid := loftSolid{order: order, stations: stations}
	solid.low, solid.high = solid.envelope()
	return solid
}

// stationTangent estimates a section parameter’s tangent from neighbouring stations.
func stationTangent(stations []loftStation, i, field int) float64 {
	current := stations[i]
	before := stations[max(0, i-1)]
	after := stations[min(i+1, len(stations)-1)]
	if i == 0 {
		return (after.value[field] - current.value[field]) / (after.at - current.at)
	}
	if i == len(stations)-1 {
		return (current.value[field] - before.value[field]) / (current.at - before.at)
	}
	left := (current.value[field] - before.value[field]) / (current.at - before.at)
	right := (after.value[field] - current.value[field]) / (after.at - current.at)
	if left*right <= 0 {
		return 0
	}
	// The harmonic mean limits both neighbouring intervals' tangents.
	return 2 * left * right / (left + right)
}

// Separate bounds for centres and radii cover the intervening spline.
func (loft loftSolid) envelope() (maths.Vec, maths.Vec) {
	first := loft.stations[0]
	loU, hiU, loV, hiV := first.value[0], first.value[0], first.value[1], first.value[1]
	width, rise, fall := 0.0, 0.0, 0.0
	for _, row := range loft.stations {
		loU, hiU = min(loU, row.value[0]), max(hiU, row.value[0])
		loV, hiV = min(loV, row.value[1]), max(hiV, row.value[1])
		width = max(width, row.value[loftWidth])
		rise = max(rise, row.value[loftRise])
		fall = max(fall, row.value[loftFall])
	}
	var low, high [3]float64
	axis, u, v := loft.order[0], loft.order[1], loft.order[2]
	low[axis], high[axis] = first.at, loft.stations[len(loft.stations)-1].at
	low[u], high[u] = loU-width, hiU+width
	low[v], high[v] = loV-fall, hiV+rise
	return maths.V(low[0], low[1], low[2]), maths.V(high[0], high[1], high[2])
}

// bounds returns the conservative box computed from the loft stations.
func (loft loftSolid) bounds() (maths.Vec, maths.Vec) {
	return loft.low, loft.high
}

// distance estimates signed distance from the interpolated section and loft ends.
func (loft loftSolid) distance(p maths.Vec) float64 {
	coords := [3]float64{p.X, p.Y, p.Z}
	at, u, v := coords[loft.order[0]], coords[loft.order[1]], coords[loft.order[2]]
	lo, hi := loft.stations[0].at, loft.stations[len(loft.stations)-1].at
	cap := max(lo-at, at-hi)
	row := loft.section(min(hi, max(lo, at)))
	u = math.Abs(u-row[0]) / row[loftWidth]
	v -= row[1]
	height := row[loftRise]
	if v < 0 {
		height = row[loftFall]
	}
	shoulder := row[loftShoulder]
	if shoulder < 1 {
		where := u / shoulder
		square := where * where
		shape := loftEdgeShare + (1-loftEdgeShare)/(1+square*square)
		height *= shoulder + (1-shoulder)*shape
	}
	field := (math.Hypot(u, v/height) - 1) * min(row[loftWidth], height)
	return max(field, cap)
}

// section interpolates the cross-section parameters at an axial coordinate.
func (loft loftSolid) section(at float64) [loftValues]float64 {
	stations := loft.stations
	next := sort.Search(len(stations), func(i int) bool { return stations[i].at >= at })
	if next == 0 {
		return stations[0].value
	}
	a, b := stations[next-1], stations[next]
	span := b.at - a.at
	t := (at - a.at) / span
	t2, t3 := t*t, t*t*t
	var section [loftValues]float64
	for i := range section {
		section[i] = product(2*t3-3*t2+1, a.value[i]) + product(t3-2*t2+t, span*a.tangent[i]) +
			product(-2*t3+3*t2, b.value[i]) + product(t3-t2, span*b.tangent[i])
	}
	return section
}
