package terrace

import "math"

// Where a crop may stand on a tread, a row should run near: a place a
// crop may stand is a row or nearer from the nearest row on its tread,
// but in a sliver narrower than a row between the water, a wall and the
// margin, where no row fits.

// unsown is how many of the places a step apart across the flight's
// outline a crop may stand at are further than a row from every row on
// their tread, and how many places a crop may stand at there are.
func (laid Laid) unsown(rows, step float64) (bare, sowable int) {
	lines := make([][][][2]float64, len(laid.Treads))
	for tread := range laid.Treads {
		lines[tread] = laid.rowsOn(tread, rows)
	}
	west, north, east, south := laid.bounds()
	for x := west; x <= east; x += step {
		for z := north; z <= south; z += step {
			tread, inside := laid.TreadUnder(x, z)
			if !inside || !laid.sown([2]float64{x, z}, tread, rows) {
				continue
			}
			sowable++
			if distanceTo([2]float64{x, z}, lines[tread]) > rows {
				bare++
			}
		}
	}
	return bare, sowable
}

// bounds is the box the flight's outline fills: its least and most x and
// its least and most z.
func (laid Laid) bounds() (west, north, east, south float64) {
	west, north = math.Inf(1), math.Inf(1)
	east, south = math.Inf(-1), math.Inf(-1)
	for _, corner := range laid.flight.Outline {
		west, east = min(west, corner[0]), max(east, corner[0])
		north, south = min(north, corner[1]), max(south, corner[1])
	}
	return west, north, east, south
}
