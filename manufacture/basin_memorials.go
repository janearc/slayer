package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/texture"
)

type tidalMemorial struct{ king bool }

const (
	monumentStone slot = iota
	monumentCornice
	monumentBase
	monumentBronze
	monumentRough
	monumentInterior
	monumentFloor
	monumentLimestone
	monumentPedestal
	monumentApron
)

// made builds the selected memorial at the default detail.
func (row tidalMemorial) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt builds the selected Tidal Basin memorial and its finishes at the requested detail.
func (row tidalMemorial) madeAt(from seed, detail string) (good, error) {
	around := 48
	if detail == "demo" {
		around = 72
	}
	work := gadgetAssembly{instrumentAssembly: instrumentAssembly{
		fine: cut{around: around},
		object: good{dressed: looks{
			monumentStone:   plain("pale monument stone", .74, .713, .653),
			monumentCornice: plain("worked pale marble", .66, .638, .586),
			monumentBase:    plain("weathered stepped granite", .438, .447, .434),
			monumentBronze:  plain("dark cast bronze", .074, .056, .036),
			monumentRough:   plain("rough pink granite", .541, .48, .429),
		}},
	}}
	if row.king {
		work.object.dressed[monumentStone] = plain("pink granite carving", .68, .589, .527)
		work.object.dressed[monumentCornice] = plain("finished granite of the inscription wall", .46, .396, .342)
		for _, slot := range []slot{monumentStone, monumentRough, monumentCornice} {
			material := work.object.dressed[slot]
			material.Texture = basinStoneTexture{material.Colour, .063}
		}
		kingMemorial(&work, from)
	} else {
		dressJefferson(work.object.dressed)
		jeffersonMemorial(&work)
	}
	if work.trouble != nil {
		return good{}, work.trouble
	}
	return work.object, nil
}

type basinStoneTexture struct {
	base     maths.Light
	variance float64
}

// At samples the stone without a filtering footprint.
func (stone basinStoneTexture) At(point maths.Vec) maths.Light { return stone.Within(point, 0) }

// Within filters the stone’s mineral and grain patterns by the supplied footprint.
func (stone basinStoneTexture) Within(point maths.Vec, footprint float64) maths.Light {
	mineral := noise.Gradient(45, point.X*5, point.Y*7, point.Z*5)
	grain := noise.Gradient(51, point.X*73, point.Y*73, point.Z*73)
	tone := 1 + stone.variance*(mineral*texture.Detail(footprint, .16)+grain*texture.Detail(footprint, .014))
	return stone.base.Scale(tone)
}

// monumentRound turns a radial profile about the upright axis at the requested point.
func monumentRound(b *gadgetAssembly, at maths.Vec, role slot, profile ...[2]float64) {
	b.turned(maths.NewSubspace(at, maths.Identity, 1), role, profile...)
}

// monumentDisc adds a solid radial plinth at the supplied radius and height.
func monumentDisc(b *gadgetAssembly, y, r, h float64, role slot) {
	monumentRound(b, maths.V(0, y, 0), role, [2]float64{0, 0}, [2]float64{r, 0},
		[2]float64{r, h}, [2]float64{0, h})
}

// jeffersonBronze places the bronze figure and its pedestal on the chamber floor.
func jeffersonBronze(b *gadgetAssembly, floor float64) {
	b.box(2.47, 1.36, 2.18, maths.V(-1.235, floor, -1.09), monumentPedestal)
	stand := floor + 1.36
	for _, x := range []float64{-.43, .46} {
		b.rod(maths.V(x, stand, -.08), maths.V(x*.78, stand+2.39, .08), .29, monumentBronze)
	}
	monumentRound(b, maths.V(0, stand+1.94, .11), monumentBronze, [2]float64{0, 0}, [2]float64{.70, 0},
		[2]float64{.76, .62}, [2]float64{.71, 1.42}, [2]float64{.83, 2.55},
		[2]float64{.52, 2.97}, [2]float64{.27, 3.1}, [2]float64{.29, 3.30}, [2]float64{.0, 3.30})
	b.rod(maths.V(-.73, stand+4.31, .15), maths.V(-.98, stand+2.39, -.31), .233, monumentBronze)
	b.rod(maths.V(.68, stand+4.31, .11), maths.V(.79, stand+2.82, -.41), .22, monumentBronze)
	monumentRound(b, maths.V(-.05, stand+4.91, -.032), monumentBronze, [2]float64{0, 0},
		[2]float64{.27, 0}, [2]float64{.344, .22}, [2]float64{.40, .47}, [2]float64{.32, .74}, [2]float64{0, .88})
}

// kingMemorial builds the memorial’s plaza, inscribed walls and two rock masses.
func kingMemorial(b *gadgetAssembly, from seed) {
	// Continue the plaza below its paving grade. The shore around the
	// terrace falls away in the terrain model, exposing its foundation.
	monumentRound(b, maths.V(0, -2.30, 0), monumentBase,
		[2]float64{0, 0}, [2]float64{19.7, 0},
		[2]float64{19.1, .64}, [2]float64{17.75, 2.10},
		[2]float64{17.75, 2.30}, [2]float64{0, 2.30})
	for _, side := range []float64{-1, 1} {
		block := graniteBlockOf(from.sprout(21, int(side+1)), side, 7.5, 8.2, 6.4)
		at := maths.NewSubspace(maths.V(side*6.02, -.17, 15.1),
			maths.Rotation(maths.YAxis, side*.067), 1)
		b.add(block, at, monumentRough)
		for i := range 19 {
			angle := side * (.31 + .049*float64(i))
			r := 32.0
			x := r * math.Sin(angle)
			z := 31.5 - r*math.Cos(angle)
			pose := maths.NewSubspace(maths.V(x, -.08, z+12.8), maths.Rotation(maths.YAxis, angle), 1)
			b.boxAt(1.55, 2.15-.047*float64(i), .61, maths.V(-.775, 0, -.305), pose, monumentCornice)
			b.boxAt(1.55, .075, .71, maths.V(-.775, 2.15-.047*float64(i), -.355), pose, monumentRough)
		}
	}
	work := carvedStone{}
	b.add(work, maths.Local(), monumentStone)
}

type graniteBlock [][4]float64

// skin lofts the irregular perimeter rings into the block’s surface.
func (rings graniteBlock) skin(cut) surface {
	var points [][]maths.Vec
	for _, ring := range rings {
		x, y, z, offset := ring[0], ring[1], ring[2], ring[3]
		points = append(points, []maths.Vec{
			maths.V(offset-x*.94, y, -z*.75), maths.V(offset-x*.19, y+.46, -z),
			maths.V(offset+x*.63, y+.2, -z*.89), maths.V(offset+x, y+.06, -z*.24),
			maths.V(offset+x*.85, y-.23, z*.84), maths.V(offset+x*.08, y+.39, z),
			maths.V(offset-x*.88, y, z*.79), maths.V(offset-x, y-.13, z*.17),
		})
	}
	return geometry.Loft[face](points)
}

// graniteBlockOf constructs a seeded set of cross sections for a weathered granite block.
func graniteBlockOf(from seed, side, w, h, d float64) graniteBlock {
	var rock graniteBlock
	for i, level := range []float64{0, .16, .49, .79, 1} {
		f := 1 - .31*level + from.swing(5, i, 0)*.067
		rock = append(rock, [4]float64{w * .5 * f, level * h, d * .5 * f, -side * w * .5 * (1 - f)})
	}
	return rock
}

type carvedStone struct{}

// normals keeps facets distinct on the carved granite.
func (carvedStone) normals(skin surface) [][3]maths.Vec {
	return geometry.Creased(skin)
}

// skin samples the carved stone relief on a regular grid.
func (carvedStone) skin(cut) surface {
	const across, up = 106, 152
	p := func(i, j int) maths.Vec {
		y := 9.11 * float64(j) / up
		u := 2*float64(i)/across - 1
		w := 3.29 - .032*y + .12*math.Sin(y*.93)
		x := u * w
		z := -1.85 - stoneFigureDepth(x, y) - .16*math.Pow(math.Abs(u), 14)*math.Sin(y*3.5)
		return maths.V(x, y, z)
	}
	back := func(v maths.Vec) maths.Vec { return maths.V(v.X, v.Y, 2.23+.24*math.Cos(v.Y*.66)) }
	var walls surface
	for j := range up {
		for i := range across {
			a, b, c, d := p(i, j), p(i+1, j), p(i+1, j+1), p(i, j+1)
			walls = geometry.Quad(walls, d, c, b, a)
			walls = geometry.Quad(walls, back(a), back(b), back(c), back(d))
			if i == 0 {
				walls = geometry.Quad(walls, a, back(a), back(d), d)
			}
			if i == across-1 {
				walls = geometry.Quad(walls, b, c, back(c), back(b))
			}
			if j == 0 {
				walls = geometry.Quad(walls, a, b, back(b), back(a))
			}
			if j == up-1 {
				walls = geometry.Quad(walls, d, back(d), back(c), c)
			}
		}
	}
	return outwardMechanismSkin(walls)
}

// The portrait is cut as one relief in the granite. The brows, cheek
// bones, nose, moustache, jacket folds and crossed hands share its surface.
func stoneFigureDepth(x, y float64) float64 {
	g := func(cx, cy, rx, ry float64) float64 {
		u, v := (x-cx)/rx, (y-cy)/ry
		return math.Exp(-u*u - v*v)
	}
	line := func(x0, y0, x1, y1, radius float64) float64 {
		dx, dy := x1-x0, y1-y0
		t := min(1, max(0, ((x-x0)*dx+(y-y0)*dy)/(dx*dx+dy*dy)))
		u, v := x-x0-t*dx, y-y0-t*dy
		return math.Exp(-(u*u + v*v) / (radius * radius))
	}
	var depth float64
	depth += .82*g(0, 3.7, 1.52, 2.45) + .62*g(0, 5.92, 1.42, .77)
	depth += .98*g(0, 7.79, .79, .92) + .42*g(0, 8.22, .69, .41) + .46*g(0, 7.23, .56, .52)
	depth += .36*g(0, 6.89, .42, .40) + .345*g(0, 7.73, .22, .32) + .21*g(0, 7.55, .26, .15)
	depth += .10*g(0, 7.24, .30, .075) - .043*g(0, 7.31, .29, .039)
	depth += .095*g(0, 7.39, .305, .084) - .035*g(0, 7.48, .14, .061)
	for _, hand := range []float64{-1, 1} {
		depth += .24*g(hand*.51, 7.59, .235, .34) + .16*g(hand*.57, 7.28, .20, .42)
		depth -= .10 * g(hand*.34, 7.91, .205, .10)
		depth += .080 * g(hand*.35, 7.90, .145, .056)
		depth += .092*g(hand*.32, 8.045, .23, .099) + .205*g(hand*.74, 7.69, .15, .255)
		depth += .39 * line(hand*1.53, 5.77, hand*1.37, 4.57, .48)
		depth += .18 * line(hand*.36, 6.58, hand*.64, 5.55, .15)
		depth -= .058 * line(hand*.71, 6.10, hand*.20, 4.26, .102)
	}
	firstArm := .39 * line(-1.24, 4.48, .94, 5.19, .36)
	secondArm := .38 * line(1.28, 4.46, -.98, 4.88, .34)
	depth += max(firstArm, secondArm) + .22*min(firstArm, secondArm)
	depth += .215*g(-.99, 4.89, .395, .215) + .235*g(.95, 5.19, .38, .215)
	depth -= .065 * line(0, 6.59, -.04, 5.4, .087)
	return depth
}
