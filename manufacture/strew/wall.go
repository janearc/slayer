package strew

import "github.com/janearc/slayer/maths"

// tailShare is the least a tapering wall stands, as a share of a course,
// where a stone is laid: under it the wall ends, so its last stone stands
// at most this share of a course proud of the height it holds. Picked:
// half a course, so the tail ends cleanly rather than in a stone higher
// than the drop it holds.
const tailShare = 0.5

// layWall stacks one wall: along each run between its corners, course on
// course, each course's stones half a step on from the one below, each
// founded on the ground under the wall's line, lifted by its course and
// leaned over by the wall's batter, and its cope on top where it has one.
func (strew Strew) layWall(laid *Laid, number int, wall Wall,
	heights []float64, ground Ground) {
	courses := wall.laid()
	for corner := 1; corner < len(wall.Line); corner++ {
		for course := range courses {
			for stone := range wall.along(corner, course) {
				draw := strew.drawer(wallRealm+uint64(number),
					corner*courses+course, stone)
				spot, kept := strew.walling(ground, wall, corner, course,
					stone, draw, heights)
				if kept {
					laid.placed = append(laid.placed, spot)
					laid.walled++
				}
			}
		}
	}
}

// wallPlace is where a stone of a course lies along the run that ends at a
// corner, the way the run goes, and how far along the run it is as a
// share of it: none past the run's end.
func (wall Wall) wallPlace(corner, course,
	stone int) (x, z float64, way maths.Vec, share float64, lies bool) {
	from, to := wall.Line[corner-1], wall.Line[corner]
	run := maths.V(to[0]-from[0], 0, to[1]-from[1])
	along := (float64(stone) + half*float64(course%2+1)) * wall.step(course)
	if along > run.Len() {
		return 0, 0, maths.Vec{}, 0, false
	}
	way = run.Unit()
	return from[0] + way.X*along, from[1] + way.Z*along, way,
		along / run.Len(), true
}

// standing is the wall as it stands a share of the way along the run that
// ends at a corner, and whether it stands there at all: as high as its
// heights say there, capped only where that holds a course and its cope,
// and none where it is lower than its tail.
func (wall Wall) standing(corner int, share float64) (Wall, bool) {
	if wall.Heights == nil {
		return wall, true
	}
	local := wall
	local.Height = wall.Heights[corner-1] +
		share*(wall.Heights[corner]-wall.Heights[corner-1])
	if local.Height < (wall.Stone+wall.Cope)*courseShare {
		local.Cope = 0
	}
	return local, local.Height >= tailShare*wall.Stone*courseShare
}

// walling is one stone of a wall and whether it lies: on the ground under
// its place on the line, its course's length along the run, skewed and
// sized as drawn, its foot sunk as a stone of its length is, lifted by its
// course and moved right of the line by the batter of its lift; and only
// where its course stands under the wall's height there. A clearing keeps
// strewn stones off its ground, and a wall said through it stands.
func (strew Strew) walling(ground Ground, wall Wall, corner, course,
	stone int, draw func(int) float64, heights []float64) (placed, bool) {
	x, z, way, share, lies := wall.wallPlace(corner, course, stone)
	local, stands := wall.standing(corner, share)
	if !lies || !stands || course >= local.laid() {
		return placed{}, false
	}
	point, _, found := ground.Under(x, z)
	if !found {
		return placed{}, false
	}
	length := local.length(course) * (1 + wallStray*(2*draw(drawSize)-1))
	kind := int(draw(drawShape) * float64(len(heights)))
	depth := strew.sink(length) * heights[kind] * length
	lift := wall.lift(course)
	right := way.Cross(maths.YAxis).Scale(wall.Batter * lift)
	turn := maths.Orientation{X: way, Y: maths.YAxis,
		Z: way.Cross(maths.YAxis)}.Then(maths.Rotation(maths.YAxis,
		wallSkew*(2*draw(drawTurn)-1)))
	foot := maths.V(x+right.X, point.Y+lift-depth, z+right.Z)
	return placed{space: maths.NewSubspace(foot, turn, length), shape: kind,
		colour: int(draw(drawColour) * float64(strew.Colours)),
		ground: point, depth: depth}, true
}
