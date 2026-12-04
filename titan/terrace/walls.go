package terrace

import (
	"fmt"
	"math"
	"slices"

	"github.com/janearc/slayer/manufacture/strew"
)

// Each riser is the contour between two treads, found as the sides of the
// treads' parts that lie along it and joined end to end. Its wall stands
// on the tread below it, leaning into the hill, its top course's back on
// the contour; a crop's rows run along the contours, clear of the walls.

// samplesPerRow is how many places a row's line is read at for each row's
// width along it, to cut it where it leaves its tread or meets a wall.
// Picked: a quarter of a row is finer than a plant strays.
const samplesPerRow = 4

// leastRun is the fewest places a line has. Defined: two ends.
const leastRun = 2

// mostMitre is the most times its distance a row's corner is moved at a
// turn of its contour: the cosine of half a turn of 120 degrees is a
// half. Picked: past it a turn is a fold, which the rows' own check
// against the contour cuts.
const mostMitre = 2

// risen is the flight's risers: each the runs of the contour between two
// treads past the margin, the higher on the right, joined end to end.
func (laid Laid) risen() []Riser {
	runs := make([][][2][2]float64, max(len(laid.Treads)-1, 0))
	for _, each := range laid.pieces {
		if each.tread > 0 && each.nearest == inland {
			runs[each.tread-1] = append(runs[each.tread-1],
				each.shape.runsAlong(each.tread)...)
		}
	}
	risers := make([]Riser, len(runs))
	for index, segments := range runs {
		risers[index] = Riser{Lines: joinedRuns(segments),
			Low: laid.Treads[index].Level, High: laid.Treads[index+1].Level}
	}
	return risers
}

// runsAlong is the sides of a polygon that lie along a contour, each from
// one end to the other with the polygon on its right.
func (shape polygon) runsAlong(index int) [][2][2]float64 {
	middleX, middleZ := shape.middle()
	var runs [][2][2]float64
	for at, along := range shape.sides {
		one := shape.corners[at]
		other := shape.corners[(at+1)%len(shape.corners)]
		east, south := other.x-one.x, other.z-one.z
		if along != index || !(math.Hypot(east, south) > joined) {
			continue
		}
		run := [2][2]float64{{one.x, one.z}, {other.x, other.z}}
		if (middleX-one.x)*-south+(middleZ-one.z)*east < 0 {
			run[0], run[1] = run[1], run[0]
		}
		runs = append(runs, run)
	}
	return runs
}

// joinedRuns is runs joined into lines where one ends where the next
// begins: each line begun where no run ends, and then any ring.
func joinedRuns(runs [][2][2]float64) [][][2]float64 {
	starting := map[[2]int64]int{}
	ending := map[[2]int64]bool{}
	for at, run := range runs {
		starting[keyOf(run[0])] = at
		ending[keyOf(run[1])] = true
	}
	var order []int
	for at, run := range runs {
		if !ending[keyOf(run[0])] {
			order = append(order, at)
		}
	}
	for at := range runs {
		order = append(order, at)
	}
	used := make([]bool, len(runs))
	var lines [][][2]float64
	for _, first := range order {
		if !used[first] {
			lines = append(lines, follow(runs, starting, used, first))
		}
	}
	return lines
}

// follow is the line of runs from a first, each next the one that begins
// where the last ends, until none does or the line comes round.
func follow(runs [][2][2]float64, starting map[[2]int64]int, used []bool,
	first int) [][2]float64 {
	line := [][2]float64{runs[first][0]}
	at, found := first, true
	for found && !used[at] {
		used[at] = true
		line = append(line, runs[at][1])
		at, found = starting[keyOf(runs[at][1])]
	}
	return line
}

// keyOf is a place as the corner it is taken to be.
func keyOf(point [2]float64) [2]int64 {
	return [2]int64{int64(math.Round(point[0] / joined)),
		int64(math.Round(point[1] / joined))}
}

// Walls are the flight's walls as a strew stacks them: one along each run
// of each riser past the margin, and then one along each taper across it
// that holds a drop at any of its wall's corners. Each stands on the
// lower tread as high as the drop it holds, leaning into the higher by
// the flight's batter so its top course's back is on the riser, of the
// flight's stones and capped with its cope.
func (laid Laid) Walls() []strew.Wall {
	var walls []strew.Wall
	flight := laid.flight
	for index, riser := range laid.Risers {
		out := flight.Batter*riser.Drop() + half*flight.Stone
		for _, line := range riser.Lines {
			walls = append(walls, strew.Wall{
				Name: fmt.Sprintf("riser %d", index+1),
				Line: offset(line, -out), Height: riser.Drop(),
				Stone: flight.Stone, Batter: flight.Batter, Cope: flight.Cope})
		}
	}
	for _, taper := range laid.Tapers {
		if wall := laid.taperWall(taper); wall.Height > 0 {
			walls = append(walls, wall)
		}
	}
	return walls
}

// Footprint is how far a riser's wall stands out from the contour over
// the tread below it.
func (laid Laid) Footprint(riser Riser) float64 {
	return laid.footprintOf(riser.Drop())
}

// footprintOf is how far a wall holding a drop stands out from the edge it
// holds: its lean over the drop, and a stone, or half a stone and half its
// cope where the cope is the longer. Picked: a stone lies about as deep
// into the wall as it is long.
func (laid Laid) footprintOf(drop float64) float64 {
	return laid.flight.Batter*drop + laid.face()
}

// face is how far a wall's top stands out from the edge it holds: a
// stone, or half a stone and half its cope where the cope is the longer.
func (laid Laid) face() float64 {
	flight := laid.flight
	return max(flight.Stone, half*(flight.Stone+flight.Cope))
}

// overhang is how far a wall's cope reaches back over the tread above it,
// where the cope is longer than the wall's stones.
func (laid Laid) overhang() float64 {
	return max(0, half*(laid.flight.Cope-laid.flight.Stone))
}

// Rows are the lines a crop's rows may be sown along, a row apart: on each
// tread along the contour, the first half a row clear of the wall it rests
// against, each cut where it leaves its tread or comes within half a row
// of a wall. A flight of one tread has no contour to sow along, and none.
func (laid Laid) Rows(rows float64) [][][2]float64 {
	var lines [][][2]float64
	for tread := range laid.Treads {
		lines = append(lines, laid.rowsOn(tread, rows)...)
	}
	return lines
}

// rowsOn is the rows on one tread, along its guide run on past its ends,
// each a row further from it, until one finds no ground of the tread.
func (laid Laid) rowsOn(tread int, rows float64) [][][2]float64 {
	guide, from, way := laid.guideOf(tread, rows)
	guide = laid.extended(guide, rows)
	var lines [][][2]float64
	for row := 0; len(guide) > 0; row++ {
		reach := from + float64(row)*rows
		reached := false
		for _, line := range guide {
			runs, found := laid.sownAlong(mitred(line, way*reach), tread,
				rows, guide, reach)
			lines, reached = append(lines, runs...), reached || found
		}
		if !reached {
			return lines
		}
	}
	return lines
}

// guideOf is the contour a tread's rows run along, how far from it the
// first row is, and which way, right up the hill or left down it: the
// contour under the tread, or where none of that lies past the margin,
// as under the lowest, the contour over it.
func (laid Laid) guideOf(tread int, rows float64) ([][][2]float64, float64,
	float64) {
	clear := half * rows
	switch {
	case tread > 0 && len(laid.Risers[tread-1].Lines) > 0:
		return laid.Risers[tread-1].Lines, laid.overhang() + clear, 1
	case tread < len(laid.Risers):
		return laid.Risers[tread].Lines,
			laid.Footprint(laid.Risers[tread]) + clear, -1
	}
	return nil, 0, 0
}

// extended is a tread's guide with each line that does not close on
// itself run on straight past both its ends as far as the outline spans,
// so its rows reach the whole tread however its contour meets the margin.
func (laid Laid) extended(guide [][][2]float64,
	rows float64) [][][2]float64 {
	span := laid.span()
	lines := make([][][2]float64, 0, len(guide))
	for _, line := range guide {
		if keyOf(line[0]) == keyOf(line[len(line)-1]) {
			lines = append(lines, line)
			continue
		}
		backward := slices.Clone(line)
		slices.Reverse(backward)
		made := append([][2]float64{runOn(backward, span, rows)}, line...)
		lines = append(lines, append(made, runOn(line, span, rows)))
	}
	return lines
}

// runOn is the place a line runs on to straight past its last corner, a
// distance on, the way it runs over its last length or all of it where
// it is shorter.
func runOn(line [][2]float64, distance, length float64) [2]float64 {
	end := line[len(line)-1]
	from, walked := line[0], 0.0
	for at := len(line) - 2; at >= 0 && walked < length; at-- {
		walked += between(line[at], line[at+1])
		from = line[at]
	}
	share := distance / between(from, end)
	return [2]float64{end[0] + (end[0]-from[0])*share,
		end[1] + (end[1]-from[1])*share}
}

// span is the longest way across the flight's outline, corner to corner.
func (laid Laid) span() float64 {
	longest := 0.0
	for _, one := range laid.flight.Outline {
		for _, other := range laid.flight.Outline {
			longest = max(longest, between(one, other))
		}
	}
	return longest
}

// sownAlong is the runs of a row a reach from a tread's guide its crop
// may be sown along, and whether any of the row is on the tread at all: a
// place is sown only where the guide is no nearer it than half a row
// short of the reach, so a row folded back near another part of the
// guide, or run on past an end, does not sow over that part's rows.
func (laid Laid) sownAlong(line [][2]float64, tread int, rows float64,
	guide [][][2]float64, reach float64) ([][][2]float64, bool) {
	var runs [][][2]float64
	var run [][2]float64
	reached := false
	for _, point := range samplesOf(line, rows/samplesPerRow) {
		on, inside := laid.TreadUnder(point[0], point[1])
		reached = reached || (inside && on == tread)
		if laid.sown(point, tread, rows) &&
			distanceTo(point, guide) >= reach-half*rows {
			run = append(run, point)
			continue
		}
		runs, run = withRun(runs, run), nil
	}
	return withRun(runs, run), reached
}

// withRun is runs with one more, where it has two places or more.
func withRun(runs [][][2]float64, run [][2]float64) [][][2]float64 {
	if len(run) < leastRun {
		return runs
	}
	return append(runs, run)
}

// sown is whether a tread's crop may stand at a place: on the tread, half
// a row past the margin, and half a row clear of the water, of the wall
// standing on the tread and of the cope of the wall under it, the walls'
// clearances as near as a contour's corners are joined, so a row laid
// at a clearance is not cut by the rounding of its own distance.
func (laid Laid) sown(point [2]float64, tread int, rows float64) bool {
	on, inside := laid.TreadUnder(point[0], point[1])
	clear := half * rows
	if !inside || on != tread ||
		laid.depth(point[0], point[1]) < laid.flight.Margin+clear ||
		!laid.dry(point, rows) {
		return false
	}
	if tread < len(laid.Risers) && distanceTo(point,
		laid.Risers[tread].Lines) <
		laid.Footprint(laid.Risers[tread])+clear-joined {
		return false
	}
	return tread == 0 || distanceTo(point, laid.Risers[tread-1].Lines) >=
		laid.overhang()+clear-joined
}

// samplesOf is places along a line no further apart than a step, its
// corners among them.
func samplesOf(line [][2]float64, step float64) [][2]float64 {
	places := [][2]float64{line[0]}
	for at := 1; at < len(line); at++ {
		from, to := line[at-1], line[at]
		count := max(1, int(math.Ceil(math.Hypot(to[0]-from[0],
			to[1]-from[1])/step)))
		for part := 1; part <= count; part++ {
			share := float64(part) / float64(count)
			places = append(places, [2]float64{
				from[0] + share*(to[0]-from[0]),
				from[1] + share*(to[1]-from[1])})
		}
	}
	return places
}

// distanceTo is how far a place is from the nearest of some lines.
func distanceTo(point [2]float64, lines [][][2]float64) float64 {
	nearest := math.Inf(1)
	for _, line := range lines {
		for at := 1; at < len(line); at++ {
			nearest = min(nearest, fromRun(point, line[at-1], line[at]))
		}
	}
	return nearest
}

// fromRun is how far a place is from a run between two places.
func fromRun(point, from, to [2]float64) float64 {
	return between(point, closestOn(point, from, to))
}

// closestOn is the place on a run between two places nearest a place.
func closestOn(point, from, to [2]float64) [2]float64 {
	east, south := to[0]-from[0], to[1]-from[1]
	length := east*east + south*south
	share := ((point[0]-from[0])*east + (point[1]-from[1])*south) / length
	share = min(max(share, 0), 1)
	return [2]float64{from[0] + share*east, from[1] + share*south}
}

// offset is a line moved square to itself, to its right by a distance,
// or to its left by a distance below nought.
func offset(line [][2]float64, distance float64) [][2]float64 {
	distances := make([]float64, len(line))
	for at := range distances {
		distances[at] = distance
	}
	return offsetBy(line, distances)
}

// offsetBy is a line moved square to itself, each corner to its right by
// its own distance, or to its left by one below nought: along the mean of
// the ways square to the runs it joins.
func offsetBy(line [][2]float64, distances []float64) [][2]float64 {
	moved := make([][2]float64, len(line))
	for at, point := range line {
		distance := distances[at]
		way := [2]float64{}
		if at > 0 {
			way = plus(way, rightOf(line[at-1], point))
		}
		if at+1 < len(line) {
			way = plus(way, rightOf(point, line[at+1]))
		}
		length := math.Hypot(way[0], way[1])
		moved[at] = [2]float64{point[0] + way[0]/length*distance,
			point[1] + way[1]/length*distance}
	}
	return moved
}

// mitred is a line moved square to itself, to its right by a distance,
// or to its left by one below nought: each corner along the mean of the
// ways square to the runs it joins, and as far along it as keeps both
// runs the distance away, the distance over the cosine of half the turn
// there, but no more than mostMitre times it at a sharp turn.
func mitred(line [][2]float64, distance float64) [][2]float64 {
	moved := make([][2]float64, len(line))
	for at, point := range line {
		way, runs := [2]float64{}, 0.0
		if at > 0 {
			way, runs = plus(way, rightOf(line[at-1], point)), runs+1
		}
		if at+1 < len(line) {
			way, runs = plus(way, rightOf(point, line[at+1])), runs+1
		}
		length := math.Hypot(way[0], way[1])
		reach := distance / max(length/runs, 1/mostMitre) / length
		moved[at] = [2]float64{point[0] + way[0]*reach,
			point[1] + way[1]*reach}
	}
	return moved
}

// rightOf is the unit way square to a run, to its right: x east and z
// south, so a run east has south on its right.
func rightOf(from, to [2]float64) [2]float64 {
	east, south := to[0]-from[0], to[1]-from[1]
	length := math.Hypot(east, south)
	return [2]float64{-south / length, east / length}
}

// plus is two ways added.
func plus(one, other [2]float64) [2]float64 {
	return [2]float64{one[0] + other[0], one[1] + other[1]}
}
