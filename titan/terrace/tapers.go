package terrace

import (
	"fmt"
	"slices"

	"github.com/janearc/slayer/manufacture/strew"
)

// Where a riser crosses the margin, both treads ease toward the natural
// ground, so the drop between them falls from the riser's whole drop at
// the margin's inner edge to nothing at the outline. The riser's wall runs
// on along the riser as a taper, as high as the drop at each place.

// the numbers a taper is read and walled by
const (
	// samplesPerStone is how many places a taper's line is read at for
	// each stone's length along it. Picked: an eighth of a stone, finer
	// than a course steps.
	samplesPerStone = 8
	// stonesPerRun is how many stones long each run of a taper's wall is
	// between the corners its height is said at. Picked: a strew lays a
	// run's stones from half a step along it, so a run shorter than that
	// lays none; four stones lays several, and the drop is near straight
	// between.
	stonesPerRun = 4
)

// Taper is a riser's wall where the riser crosses the margin, its height
// following the drop it holds.
type Taper struct {
	// Riser is which riser it is the wall of.
	Riser int
	// Line is places along the riser across the margin, each [x, z], a
	// part of a stone apart or nearer, the higher tread on its right.
	Line [][2]float64
	// Drops is the drop the wall holds at each place of its line, metres:
	// the riser's whole drop at the margin's inner edge, nothing at the
	// outline.
	Drops []float64
}

// tapered is the flight's tapers: each riser's runs across the margin,
// joined end to end, read at places along them, where any holds a drop.
func (laid Laid) tapered() []Taper {
	crossings := make([][][2][2]float64, len(laid.Risers))
	for _, each := range laid.pieces {
		if each.nearest != inland && each.tread > 0 {
			crossings[each.tread-1] = append(crossings[each.tread-1],
				each.shape.runsAlong(each.tread)...)
		}
	}
	var tapers []Taper
	for riser, runs := range crossings {
		drop := laid.crossingDrop(riser)
		for _, line := range joinedRuns(runs) {
			taper := Taper{Riser: riser,
				Line: samplesOf(line, laid.flight.Stone/samplesPerStone)}
			for _, place := range taper.Line {
				taper.Drops = append(taper.Drops, max(drop(place), 0))
			}
			if slices.Max(taper.Drops) > 0 {
				tapers = append(tapers, taper)
			}
		}
	}
	return tapers
}

// crossingDrop is the drop at a place where a riser crosses the margin,
// from the higher tread's graded ground to the lower's.
func (laid Laid) crossingDrop(riser int) func([2]float64) float64 {
	lower := laid.Treads[riser].Level
	upper := laid.Treads[riser+1].Level
	return func(place [2]float64) float64 {
		natural := laid.surveyed(place[0], place[1])
		depth := min(laid.depth(place[0], place[1]), laid.flight.Margin)
		return laid.eased(natural, upper, depth) -
			laid.eased(natural, lower, depth)
	}
}

// taperWall is the wall of a taper as a strew stacks it: its corners a
// run of a few stones apart along the taper, and its ends, as high at each
// as the drop there, its foot moved off the riser down the hill by its
// lean there and half a stone. A taper whose drop lies only between its
// wall's corners gives a wall of no height, which stands nowhere.
func (laid Laid) taperWall(taper Taper) strew.Wall {
	flight := laid.flight
	var line [][2]float64
	var heights, outs []float64
	for _, at := range cornersOf(len(taper.Line)) {
		line = append(line, taper.Line[at])
		heights = append(heights, taper.Drops[at])
		outs = append(outs, -(flight.Batter*taper.Drops[at] +
			half*flight.Stone))
	}
	return strew.Wall{
		Name: fmt.Sprintf("riser %d across the margin", taper.Riser+1),
		Line: offsetBy(line, outs), Height: slices.Max(heights),
		Heights: heights, Stone: flight.Stone, Batter: flight.Batter,
		Cope: flight.Cope}
}

// cornersOf is which of a taper's places its wall's corners are: every
// run's length of them, and the last, which a last run shorter than half
// a run is joined to the one before.
func cornersOf(places int) []int {
	run := samplesPerStone * stonesPerRun
	corners := []int{0}
	for at := run; at < places-1; at += run {
		corners = append(corners, at)
	}
	if last := len(corners) - 1; last > 0 &&
		places-1-corners[last] < run/2 {
		corners = corners[:last]
	}
	return append(corners, places-1)
}
