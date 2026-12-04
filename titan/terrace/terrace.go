// Package terrace lays a flight of terraces on a map's ground, as
// terraces are built: earth cut from the uphill part of each step and
// filled behind a dry-stone wall along its downhill edge until the step's
// tread is level, and topsoil on the tread.
//
// A flight is a convex outline over the map and a rise. Its treads are the
// ground between contours of the survey a rise apart, so each runs along
// the contour however the slope turns. Each tread is set level at the
// height its cut and fill balance at: the mean of the survey over it.
//
// A riser is the drop from one tread to the next, along the contour between
// them, and its wall stands as high as that drop, leaning into the hill.
// The ground outside the outline is not touched.
//
// Inside the outline a margin is graded back into the hillside: across
// it the made ground eases from the natural ground at the outline toward
// the tread's level, departing from the natural by at most the grade
// times its depth into the margin.
//
// The margin is wide enough to take the whole of any tread's departure
// from the ground, so each tread meets its margin at its own level, and
// each riser's wall runs on across the margin as high as the drop it
// holds there, tapering to nothing at the outline. Each tread is set
// where its cut and fill balance with its margin's.
//
// A flight may carry water down it: a lined channel along each tread at
// the foot of the wall over it, falling along the tread, dropping through
// a spout in the wall below into the next, the ends alternating.
package terrace

import (
	"errors"
	"math"

	"github.com/janearc/slayer/titan/over"
)

// the numbers of the arithmetic
const (
	half  = 0.5     // defined: the middle of a span
	third = 1.0 / 3 // defined: a triangle's mean is its corners' third
	// triangleCorners is the corners of a triangle, and the fewest of an
	// outline. Defined.
	triangleCorners = 3
)

// the numbers a flight is laid by
const (
	// leastArea is the least area, square metres, a face is kept with:
	// a square millimetre's millionth. Picked: under any rounding of the
	// ground's metres, over the rounding of the arithmetic.
	leastArea = 1e-12
	// joined is how near, metres, two ends of a contour's runs are taken
	// to be one corner: a micrometre. Picked: far under any stone, far over
	// the rounding of two crossings of one survey side.
	joined = 1e-6
	// sought is how many halvings a tread's balanced level is sought by:
	// two to the minus sixty of its ground's span of heights. Picked: past
	// the rounding of the level itself, so its cut and fill agree as
	// nearly as their sums can.
	sought = 60
)

// ErrFlight is the refusal of a flight that cannot be laid: an outline
// of fewer than three corners or not convex, no rise and no tread, a
// batter below nought, no stone, a cope or margin below nought, no
// grade, or water that cannot run.
var ErrFlight = errors.New("terrace: a flight needs a convex outline of " +
	"three corners or more, a rise or a tread, a batter of nought or more, " +
	"a stone, a cope and a margin of nought or more, and a grade; its " +
	"water a width, a flow under its depth, a fall and a spout of nought " +
	"or more")

// ErrDry is the refusal of a flight whose water has no channel to run
// in: it has one tread, or no channel fits on any tread.
var ErrDry = errors.New("terrace: no channel fits on any of the flight's " +
	"treads at the foot of the wall over it: say a narrower channel, or " +
	"deeper treads")

// ErrMargin is the refusal of a flight whose margin is too narrow for its
// grade to take a whole rise: a tread would stand off its margin there.
var ErrMargin = errors.New("terrace: the flight's margin is narrower " +
	"than its rise over its grade, so a tread would step where it meets " +
	"its margin: say a wider margin, a steeper grade, or no margin")

// ErrOffMap is the refusal of a flight whose outline holds none of the
// map's ground.
var ErrOffMap = errors.New("terrace: the flight's outline holds none of " +
	"the map's ground")

// ErrFlat is the refusal of a flight laid by its tread on level ground,
// which gives no rise.
var ErrFlat = errors.New("terrace: the ground in the flight's outline " +
	"is level, so a tread gives no rise: say the rise")

// Flight is a flight of terraces, in the map's metres: places x east and
// z south of its first sample, heights over a floor.
type Flight struct {
	// Outline is the flight's corners, each [x, z], in order round it. It
	// is convex.
	Outline [][2]float64
	// Rise is the height from one tread to the next, metres. Nought lays
	// the treads Tread metres deep instead: the rise is Tread times the
	// ground's mean slope over the outline.
	Rise, Tread float64
	// Batter is how far a wall leans into the hill, run over rise.
	Batter float64
	// Stone is how long a wall's stones are, metres, and Cope how long the
	// stones of the course that caps it are; nought caps it with none.
	Stone, Cope float64
	// Margin is how wide the band inside the outline is, metres, across
	// which the made ground is graded back into the natural, and Grade
	// the most it departs from the natural there for each metre of depth
	// into the margin, rise over run. Nought makes the margin the rise
	// over the grade, the narrowest that takes a whole rise.
	Margin, Grade float64
	// Water is how the flight carries water down it, or nil where it
	// carries none.
	Water *Water
}

// Laid is a flight laid on its ground: its treads and risers, the walls
// tapering across its margin, and what was cut and filled to lay them.
type Laid struct {
	flight Flight
	sides  []side
	survey over.Map
	floor  float64
	// Rise is the height between contours, metres, and Base the first
	// contour's height over the floor: tread k lies over the ground from
	// Base plus k rises to Base plus k and one.
	Rise, Base float64
	// Treads are the flight's treads, the lowest first.
	Treads []Tread
	// Risers are the drops between treads past the margin: Risers[k] is
	// the drop from Treads[k+1] to Treads[k].
	Risers []Riser
	// Tapers are the risers' walls where they cross the margin, each as
	// high as the drop it holds, coming to nothing at the outline.
	Tapers []Taper
	// Runs are the water's way down the flight, one a tread, from the
	// head to the outfall; none where the flight carries no water.
	Runs   []Run
	pieces []piece
}

// Tread is one step's level ground, and what was moved to lay it.
type Tread struct {
	// Level is the height of the tread over the floor, metres, and Mean
	// the survey's mean over its ground, where its level would be with no
	// margin to balance.
	Level, Mean float64
	// Area is the ground it holds, its margin's with it, square metres.
	// Cut and Fill are the earth taken from over the made ground and laid
	// under it, cubic metres, its margin's with them.
	Area, Cut, Fill float64
	// MarginCut and MarginFill are the share of the cut and fill in its
	// margin, cubic metres.
	MarginCut, MarginFill float64
}

// Riser is the drop between two treads, along the contour between them.
type Riser struct {
	// Lines are the contour's runs inside the outline, each its corners
	// [x, z] in order along it, the higher tread on its right.
	Lines [][][2]float64
	// Low and High are the levels of the treads below and above it.
	Low, High float64
}

// Drop is how high the riser stands: its wall's height.
func (riser Riser) Drop() float64 { return riser.High - riser.Low }

// piece is the part of a survey's triangle that one tread holds, past the
// margin or in it, and in the margin, the side of the outline it is
// nearest, whose depth it is graded by.
type piece struct {
	shape   polygon
	tread   int
	nearest int
}

// patch is the part of a survey's triangle inside the outline, and the
// slope of the triangle, rise over run.
type patch struct {
	shape polygon
	slope float64
}

// Lay lays a flight on a map's ground over a floor: its treads between
// contours a rise apart, from the lowest ground in its outline, each at
// the level its cut and fill balance at, and its risers between them.
func Lay(flight Flight, survey over.Map, floor float64) (Laid, error) {
	if !flight.sayable() {
		return Laid{}, ErrFlight
	}
	laid := Laid{flight: flight, sides: sidesOf(flight.Outline),
		survey: survey, floor: floor}
	inside := laid.within()
	if len(inside) == 0 {
		return Laid{}, ErrOffMap
	}
	rise, err := flight.riseOver(inside)
	if err != nil {
		return Laid{}, err
	}
	if laid.flight.Margin, err = flight.marginFor(rise); err != nil {
		return Laid{}, err
	}
	laid.Rise, laid.Base = rise, lowestOf(inside)
	laid.pieces = laid.banded(inside)
	laid.Treads = laid.levelled()
	laid.Risers = laid.risen()
	laid.Tapers = laid.tapered()
	if laid.Runs, err = laid.watered(); err != nil {
		return Laid{}, err
	}
	return laid, nil
}

// marginFor is the flight's margin over a rise: the one it says, or the
// rise over its grade. A tread's level and the ground under it are each
// between the contours under and over the tread, so no tread departs
// from its ground by more than a rise, and a margin that wide at the
// grade takes the whole of it.
func (flight Flight) marginFor(rise float64) (float64, error) {
	least := rise / flight.Grade
	switch {
	case flight.Margin == 0:
		return least, nil
	case flight.Margin < least:
		return 0, ErrMargin
	}
	return flight.Margin, nil
}

// Level is the height of the tread at a place, and whether a tread is
// there: inside the outline and past its margin.
func (laid Laid) Level(x, z float64) (float64, bool) {
	tread, inside := laid.TreadUnder(x, z)
	if !inside || laid.depth(x, z) < laid.flight.Margin {
		return 0, false
	}
	return laid.Treads[tread].Level, true
}

// Holds is whether a place is inside the flight's outline.
func (laid Laid) Holds(x, z float64) bool { return laid.holds(x, z) }

// TreadUnder is which tread a place is on, by the survey's height there,
// and whether the place is inside the outline.
func (laid Laid) TreadUnder(x, z float64) (int, bool) {
	if !laid.holds(x, z) {
		return 0, false
	}
	return laid.treadAt(laid.surveyed(x, z)), true
}

// sayable is whether the flight can be laid.
func (flight Flight) sayable() bool {
	return len(flight.Outline) >= triangleCorners && Convex(flight.Outline) &&
		(flight.Rise > 0 || flight.Tread > 0) && flight.Batter >= 0 &&
		flight.Stone > 0 && flight.Cope >= 0 && flight.Margin >= 0 &&
		flight.Grade > 0 && (flight.Water == nil || flight.Water.sayable())
}

// riseOver is the flight's rise: the one it says, or its tread times the
// mean slope of the ground in its outline.
func (flight Flight) riseOver(inside []patch) (float64, error) {
	if flight.Rise > 0 {
		return flight.Rise, nil
	}
	area, sloped := 0.0, 0.0
	for _, each := range inside {
		held := each.shape.area()
		area += held
		sloped += held * each.slope
	}
	if !(sloped > 0) {
		return 0, ErrFlat
	}
	return flight.Tread * sloped / area, nil
}

// lowestOf is the lowest of the survey's heights in the outline.
func lowestOf(inside []patch) float64 {
	lowest := math.Inf(1)
	for _, each := range inside {
		for _, point := range each.shape.corners {
			lowest = min(lowest, point.h)
		}
	}
	return lowest
}

// contour is the height of a contour over the floor.
func (laid Laid) contour(index int) float64 {
	return laid.Base + float64(index)*laid.Rise
}

// treadAt is the tread the ground at a height is under, held to the
// flight's treads.
func (laid Laid) treadAt(height float64) int {
	index := int(math.Floor((height - laid.Base) / laid.Rise))
	return min(max(index, 0), len(laid.Treads)-1)
}

// banded is the parts of the patches in the outline each tread holds: the
// part of each between the contours under and over the tread, parted by
// the margin.
func (laid Laid) banded(inside []patch) []piece {
	var pieces []piece
	for _, each := range inside {
		low, high := each.shape.heights()
		first := int(math.Floor((low - laid.Base) / laid.Rise))
		last := int(math.Floor((high - laid.Base) / laid.Rise))
		for tread := max(first, 0); tread <= last; tread++ {
			part := each.shape.keep(each.shape.above(laid.contour(tread)),
				tread)
			part = part.keep(part.below(laid.contour(tread+1)), tread+1)
			if part.solid() {
				pieces = append(pieces, laid.parted(part, tread)...)
			}
		}
	}
	return pieces
}

// levelled is the flight's treads: each at the level its cut and fill
// balance at, its margin's with them, and how much is cut and filled.
func (laid Laid) levelled() []Tread {
	count := 0
	for _, each := range laid.pieces {
		count = max(count, each.tread+1)
	}
	held := make([][]piece, count)
	for _, each := range laid.pieces {
		held[each.tread] = append(held[each.tread], each)
	}
	treads := make([]Tread, count)
	for index, pieces := range held {
		treads[index] = laid.treadOf(pieces)
	}
	return treads
}

// treadOf is one tread laid from its pieces: its area, the survey's mean
// over it, the level its cut and fill balance at, and what is moved.
func (laid Laid) treadOf(pieces []piece) Tread {
	var tread Tread
	held := 0.0
	for _, each := range pieces {
		tread.Area += each.shape.area()
		held += each.shape.volume()
	}
	tread.Mean = held / tread.Area
	tread.Level = laid.balanced(pieces)
	for _, each := range pieces {
		cut, fill := laid.moved(each, tread.Level)
		tread.Cut, tread.Fill = tread.Cut+cut, tread.Fill+fill
		if each.nearest != inland {
			tread.MarginCut += cut
			tread.MarginFill += fill
		}
	}
	return tread
}
