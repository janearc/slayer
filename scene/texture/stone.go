package texture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

// DimensionStone describes cut stone in metres. Pale is the parent stone,
// Dark its mineral inclusions, and Vein is the strength of folded bands.
// Panel and Joint optionally describe staggered rectangular ashlar.
type DimensionStone struct {
	Pale, Dark  maths.Light
	Grain, Vein float64
	Panel       [2]float64
	Joint       float64
	Seed        uint64
}

// At samples the stone at a point without a filtering footprint.
func (stone DimensionStone) At(point maths.Vec) maths.Light {
	return stone.Within(point, 0)
}

// Within samples with an upward-facing normal when no orientation is supplied.
func (stone DimensionStone) Within(point maths.Vec, footprint float64) maths.Light {
	return stone.FacingWithin(point, point, maths.YAxis, footprint)
}

// Facing samples the oriented stone without a filtering footprint.
func (stone DimensionStone) Facing(local, world, normal maths.Vec) maths.Light {
	return stone.FacingWithin(local, world, normal, 0)
}

// FacingWithin filters the mineral scales and the bedding joints separately.
// Joint rows project onto the stronger axis of the face.
func (stone DimensionStone) FacingWithin(local, world, normal maths.Vec, footprint float64) maths.Light {
	// The world chart keeps the mineral variation continuous across a
	// curved surface. Local joints follow the dressed face of each part.
	p := world
	slow := noise.Gradient(stone.Seed, p.X*1.53, p.Y*1.91, p.Z*1.62)
	field := .13 + .30*slow*Detail(footprint, .55)
	if stone.Grain > 0 {
		fine := noise.Gradient(stone.Seed+1, p.X/stone.Grain, p.Y/stone.Grain, p.Z/stone.Grain)
		field += .30 * fine * Detail(footprint, stone.Grain)
	}
	if stone.Vein > 0 {
		fold := noise.Gradient(stone.Seed+2, p.X*.77, p.Y*.61, p.Z*.72)
		phase := .68*p.X + 1.88*p.Y - .63*p.Z + 1.12*fold
		band := math.Abs(math.Sin(math.Pi * phase))
		field += stone.Vein * (1 - maths.Smooth(.035, .25, band)) * Detail(footprint, .12)
	}
	joints, piece := stone.joints(local, normal, footprint)
	share := min(1, max(0, field+.17*piece+.43*joints))
	return stone.Pale.Scale(1 - share).Add(stone.Dark.Scale(share))
}

// joints computes the filtered panel and course joints for the surface normal.
func (stone DimensionStone) joints(point, normal maths.Vec, footprint float64) (float64, float64) {
	width, course := stone.Panel[0], stone.Panel[1]
	if width <= 0 || course <= 0 || stone.Joint <= 0 {
		return 0, 0
	}
	u, v := point.X, point.Y
	if math.Abs(normal.X) > math.Abs(normal.Z) {
		u = point.Z
	}
	if math.Abs(normal.Y) > max(math.Abs(normal.X), math.Abs(normal.Z)) {
		u, v = point.X, point.Z
	}
	row := math.Floor(v / course)
	shift := .5 * width * (row - 2*math.Floor(.5*row))
	col := math.Floor((u + shift) / width)
	edge := min(math.Abs(math.Remainder(u+shift, width)), math.Abs(math.Remainder(v, course)))
	joint := (1 - maths.Smooth(.2*stone.Joint, 1.4*stone.Joint, edge)) * Detail(footprint, 2.3*stone.Joint)
	tone := (2*noise.Hash(stone.Seed+3, int64(row)*73856093^int64(col)*19349663) - 1) * Detail(footprint, min(width, course))
	return joint, tone
}
