package terrain

// A surface model holds the sea as a flat face at its datum's nought, with
// no bed under it. A window of such a model can be given one: a shelf that
// falls from the shore at a slope the caller says, by each drowned
// height's distance from the nearest height above the sea, to a depth the
// caller says and no deeper. The distance is Felzenszwalb and
// Huttenlocher's exact Euclidean transform over the grid [FH12].
//
// [FH12]: P. F. Felzenszwalb and D. P. Huttenlocher, "Distance Transforms
// of Sampled Functions", Theory of Computing 8 (2012), 415-428.

import "math"

// unreached is a squared distance, in samples, longer than any window's:
// a sample with no land along its line yet. It is finite, so where two
// parabolas cross stays a number.
const unreached = 1e30 // picked: far past any window's squared size

// Bedded is the window with every height at or below level laid on a
// shelf: level less the slope times its distance in metres from the
// nearest height above level, held to at most depth under level, and
// never higher than the model has it. It gives how many heights it laid.
// The window it is called on is left as it was. A depth or a slope that
// is not above nought, or not finite, lays none.
func (window Window) Bedded(level, depth, slope float64) (Window, int) {
	if !(depth > 0) || math.IsInf(depth, 0) || !(slope > 0) ||
		math.IsInf(slope, 0) {
		return window, 0
	}
	squared := window.fromLand(level)
	heights := make([]float64, len(window.heights))
	var laid int
	for index, height := range window.heights {
		heights[index] = height
		if height > level {
			continue
		}
		away := window.step * math.Sqrt(squared[index])
		heights[index] = math.Min(height, level-math.Min(depth, slope*away))
		laid++
	}
	window.heights = heights
	return window, laid
}

// fromLand is, for each sample, the square of its distance in samples to
// the nearest sample above level: nought on land, and unreached or more
// where the window holds no land. The transform runs down each column and
// then along each row [FH12, section 2.2].
func (window Window) fromLand(level float64) []float64 {
	squared := make([]float64, len(window.heights))
	for index, height := range window.heights {
		squared[index] = unreached
		if height > level {
			squared[index] = 0
		}
	}
	line := make([]float64, max(window.across, window.down))
	for column := range window.across {
		transformed(squared, column, window.across, window.down, line)
	}
	for row := range window.down {
		transformed(squared, row*window.across, 1, window.across, line)
	}
	return squared
}

// transformed puts count values of squared, from first and stride apart,
// through the lower envelope, line holding them meanwhile.
func transformed(squared []float64, first, stride, count int,
	line []float64) {
	for at := range count {
		line[at] = squared[first+at*stride]
	}
	envelope := lowerEnvelope(line[:count])
	for at := range count {
		squared[first+at*stride] = envelope[at]
	}
}

// lowerEnvelope is, for each place along a line, the least over every
// place of the squared distance between them plus that place's value:
// the lower envelope of parabolas rooted at the values [FH12, algorithm 1].
func lowerEnvelope(values []float64) []float64 {
	roots, bounds := parabolas(values)
	made := make([]float64, len(values))
	var held int
	for at := range values {
		for bounds[held+1] < float64(at) {
			held++
		}
		apart := float64(at - roots[held])
		made[at] = apart*apart + values[roots[held]]
	}
	return made
}

// parabolas are the places whose parabolas are on a line's lower
// envelope, in order, and the bounds of each: the k-th is lowest from
// bounds[k] to bounds[k+1].
func parabolas(values []float64) (roots []int, bounds []float64) {
	roots = make([]int, 1, len(values))
	bounds = []float64{math.Inf(-1), math.Inf(1)}
	for at := 1; at < len(values); at++ {
		crossing := meet(values, at, roots[len(roots)-1])
		for crossing <= bounds[len(roots)-1] {
			roots, bounds = roots[:len(roots)-1], bounds[:len(bounds)-1]
			crossing = meet(values, at, roots[len(roots)-1])
		}
		roots = append(roots, at)
		bounds[len(bounds)-1] = crossing
		bounds = append(bounds, math.Inf(1))
	}
	return roots, bounds
}

// meet is where the parabolas rooted at two places along a line, the
// later past the earlier, cross.
func meet(values []float64, later, earlier int) float64 {
	return (values[later] + float64(later*later) - values[earlier] -
		float64(earlier*earlier)) / float64(2*(later-earlier))
}
