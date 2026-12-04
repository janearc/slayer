// This file is the rocks that stand in a sea: where each stands through
// the sea's level, how far each place round it is from its rock, and the
// collar of white water it wears at its waterline, as a face of the shore
// does.

package arid

import (
	"errors"
	"fmt"
	"math"
)

// Footing is where a rock stands through a sea's level: a grid of square
// cells in the sea's frame and whether the rock fills each.
type Footing struct {
	// East and South are the middle of the first cell, in metres in the
	// sea's frame, and Step the side of a cell; the cells run Across
	// eastward and Down southward.
	East, South, Step float64
	Across, Down      int
	// Solid is whether the rock fills each cell at the sea's level, row
	// by row southward, each row eastward.
	Solid []bool
}

// footingsRead refuses a footing whose step is not a length, whose place
// is not finite, that has no cells or more than mostFootingCells, or whose
// cells are not as many as it says.
func footingsRead(rocks []Footing) error {
	for index, footing := range rocks {
		cells := footing.Across * footing.Down
		switch {
		case !finite(footing.Step) || !(footing.Step > 0) ||
			!finite(footing.East) || !finite(footing.South):
			return fmt.Errorf("arid: rock %d stands at %g, %g in cells of "+
				"%g m", index, footing.East, footing.South, footing.Step)
		case footing.Across < 1 || footing.Down < 1 ||
			cells > mostFootingCells:
			return fmt.Errorf("arid: rock %d is %d cells by %d", index,
				footing.Across, footing.Down)
		case len(footing.Solid) != cells:
			return errors.New("arid: a rock's cells are not as many as " +
				"it says")
		}
	}
	return nil
}

// rock is a footing's distances: how far the middle of each cell of the
// footing, grown by reach on each side, is from the rock, in metres.
type rock struct {
	east, south, step float64
	across, down      int
	distance          []float64
	// reach is how far from the rock its collar is kept.
	reach float64
}

// newRock is a footing's distances out to reach metres from it. A cell
// the rock fills is at nought; any other is as far as the edge of the
// nearest filled cell, the middles' distance less half a cell. A footing
// that fills no cell is reach away everywhere.
func newRock(footing Footing, reach float64) rock {
	grown := int(math.Ceil(reach / footing.Step))
	made := rock{step: footing.Step, reach: reach,
		east:   footing.East - float64(grown)*footing.Step,
		south:  footing.South - float64(grown)*footing.Step,
		across: footing.Across + pair*grown,
		down:   footing.Down + pair*grown}
	edges := footing.edges()
	made.distance = make([]float64, made.across*made.down)
	for at := range made.distance {
		made.distance[at] = math.Min(footing.nearest(at%made.across-grown,
			at/made.across-grown, edges), reach)
	}
	return made
}

// filled is whether the rock fills the cell at a column and a row; off
// the footing it fills none.
func (footing Footing) filled(column, row int) bool {
	return column >= 0 && row >= 0 && column < footing.Across &&
		row < footing.Down && footing.Solid[row*footing.Across+column]
}

// edges are the filled cells with a cell beside them that is not filled,
// as a column and a row each: the only cells a nearest filled cell can be
// for a cell that is not filled.
func (footing Footing) edges() [][2]int {
	var found [][2]int
	for at, solid := range footing.Solid {
		column, row := at%footing.Across, at/footing.Across
		if !solid {
			continue
		}
		for _, step := range around[:4] {
			if !footing.filled(column+step[0], row+step[1]) {
				found = append(found, [2]int{column, row})
				break
			}
		}
	}
	return found
}

// nearest is how far the cell at a column and a row, which may be off the
// footing, is from the edge of the nearest filled cell, in metres.
func (footing Footing) nearest(column, row int, edges [][2]int) float64 {
	if footing.filled(column, row) {
		return 0
	}
	least := math.Inf(1)
	for _, edge := range edges {
		least = math.Min(least, math.Hypot(float64(column-edge[0]),
			float64(row-edge[1])))
	}
	return math.Max((least-halfCell)*footing.Step, 0)
}

// pair is two: a footing grows by its reach on both its sides, and a
// place is read between the two cells either side of it along each axis.
const pair = 2

// halfCell is how far a cell's edge is from its middle, in cells.
const halfCell = 0.5

// rocky is the white water the rocks' collars lay at an east and a south:
// each rock's collar (collarAt) at its distance there, read between the
// cells' middles, laid one over another as covers of their own. Past a
// rock's reach, where its collar is under two in a hundred, it lays none.
func (waves *surf) rocky(east, south float64) float64 {
	untouched := 1.0
	for _, standing := range waves.rocks {
		distance, near := standing.at(east, south)
		if near {
			untouched *= 1 - waves.collarAt(distance)
		}
	}
	return 1 - untouched
}

// at is how far a place is from the rock, read on the straight lines
// between the four cells' middles round it, and whether that is within
// the rock's reach.
func (standing rock) at(east, south float64) (float64, bool) {
	across := (east - standing.east) / standing.step
	down := (south - standing.south) / standing.step
	if !(across >= 0 && down >= 0 && across <= float64(standing.across-1) &&
		down <= float64(standing.down-1)) {
		return 0, false
	}
	column := min(int(across), standing.across-pair)
	row := min(int(down), standing.down-pair)
	into, deep := across-float64(column), down-float64(row)
	first := row*standing.across + column
	near := standing.distance[first]*(1-into) +
		standing.distance[first+1]*into
	far := standing.distance[first+standing.across]*(1-into) +
		standing.distance[first+standing.across+1]*into
	distance := near*(1-deep) + far*deep
	return distance, distance < standing.reach
}
