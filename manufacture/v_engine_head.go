package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

const (
	headPortX  = .88
	headPortY  = .17
	headRecess = .155
)

// headBay is a closed casting slice with a recessed chamber on its deck.
// Its outside transitions through rounded rectangular sections.
type headBay struct{ bore float64 }

// skin builds the chamber bay’s rim and shaped head surfaces.
func (bay headBay) skin(fine cut) surface {
	type rim struct {
		x, y, z float64
		square  bool
	}
	sections := []rim{
		{0, headRecess, 0, false}, {.44, headRecess, .44, false},
		{.475, 0, .475, false}, {.71, 0, .637, true},
		{.76, .065, .642, true}, {.76, .235, .642, true},
		{.64, .315, .642, true}, {0, .315, 0, false},
	}
	point := func(row rim, side int) maths.Vec {
		sin, cos := math.Sincos(fullTurn * float64(side%fine.around) / float64(fine.around))
		if row.square {
			// The fourth-power superellipse keeps a flat-looking deck
			// near each edge while rounding its four corners.
			s2, c2 := sin*sin, cos*cos
			r := 1 / math.Sqrt(math.Sqrt(s2*s2+c2*c2))
			sin, cos = sin*r, cos*r
		}
		return maths.V(row.x*cos*bay.bore, row.y*bay.bore, -row.z*sin*bay.bore)
	}
	var skin surface
	for i := 1; i < len(sections); i++ {
		low, high := sections[i-1], sections[i]
		for j := range fine.around {
			skin = quad(skin, point(low, j), point(low, j+1), point(high, j+1), point(high, j))
		}
	}
	return skin
}

type vHeadValve struct {
	x, z, radius float64
	intake       bool
}

// The five-valve study uses three outboard intake faces and two inboard
// exhaust faces. The display witness geometry scales with its bore.
func (e vEngineLayout) headValves(side float64) []vHeadValve {
	var all []vHeadValve
	for _, intake := range []bool{true, false} {
		count := e.spec.ValvesPerCylinder / 2
		x, radius := -side*.205, .122
		if intake {
			count = (e.spec.ValvesPerCylinder + 1) / 2
			x, radius = side*.205, .106
		}
		for index := range count {
			z := (float64(index) - float64(count-1)/2) * .235
			all = append(all, vHeadValve{x, z, radius, intake})
		}
	}
	return all
}

// cylinderHead builds the selected bank’s head and its visible fittings.
func (e vEngineLayout) cylinderHead(a *gadgetAssembly, side float64) {
	b := e.bore
	frame := e.headFrame(side)
	for _, direction := range []float64{-1, 1} {
		cover := frame
		cover.Origin = frame.Out(maths.V(direction*.39*b, .30*b, 0))
		a.casing(cover, gadgetCover, .48*b, .21*b, e.length()-.08*b, .08*b)
	}
	for i := range e.spec.Cylinders / 2 {
		z := e.station(i)
		bay := frame
		bay.Origin = frame.Out(maths.V(0, 0, z))
		a.add(headBay{b}, bay, gadgetCasting)
		e.chamberFittings(a, bay, side)
		for _, edge := range []float64{-1, 1} {
			port := bay.Out(maths.V(edge*side*headPortX*b, headPortY*b, 0))
			aim := bay.Orientation.Then(maths.Rotation(maths.ZAxis, -edge*side*math.Pi/2))
			mount := maths.NewSubspace(port, aim, 1)
			hole, finish := .126*b, gadgetHardware
			if edge < 0 {
				hole, finish = .100*b, gadgetExhaust
			}
			a.turned(mount, finish, [2]float64{hole, -.17 * b}, [2]float64{hole + .036*b, -.17 * b},
				[2]float64{hole + .049*b, -.045 * b}, [2]float64{hole + .049*b, 0}, [2]float64{hole, 0})
		}
		for _, x := range []float64{-.59, .59} {
			from := bay.Out(maths.V(x*b, .255*b, .41*b))
			a.rod(from, bay.Out(maths.V(x*b, .342*b, .41*b)), .055*b, gadgetHardware)
		}
	}
}

// chamberFittings places chamber hardware in the supplied local bay frame.
func (e vEngineLayout) chamberFittings(a *gadgetAssembly, bay maths.Subspace, side float64) {
	b := e.bore
	for _, v := range e.headValves(side) {
		face := bay
		face.Origin = bay.Out(maths.V(v.x*b, 0, v.z*b))
		role := engineIntakeFace
		if !v.intake {
			role = engineExhaustFace
		}
		a.turned(face, role, [2]float64{0, .122 * b}, [2]float64{v.radius * b, .122 * b},
			[2]float64{v.radius * b, .164 * b}, [2]float64{0, .164 * b})
		base, top, r := .28*b, .451*b, .059*b
		if e.spec.HydraulicValvetrain {
			top, r = .473*b, .074*b
		}
		underCover := math.Copysign(.27*b, v.x)
		a.rod(bay.Out(maths.V(underCover, base, v.z*b)),
			bay.Out(maths.V(underCover, top, v.z*b)), r, engineValve)
	}
	for index := range e.spec.PlugsPerCylinder {
		z := []float64{0, -.335, .335}[index] * b
		a.rod(bay.Out(maths.V(0, .30*b, z)), bay.Out(maths.V(0, .478*b, z)), .037*b, enginePlug)
		a.rod(bay.Out(maths.V(0, .111*b, z)), bay.Out(maths.V(0, .167*b, z)), .032*b, enginePlugNose)
	}
	if e.spec.DirectInjection {
		z := -.139 * b
		a.rod(bay.Out(maths.V(0, .30*b, z)), bay.Out(maths.V(0, .53*b, z)), .040*b, engineInjector)
		a.rod(bay.Out(maths.V(0, .129*b, z)), bay.Out(maths.V(0, .160*b, z)), .027*b, engineInjectorNose)
	}
}

// headIntake locates a head intake port at the given side and station.
func (e vEngineLayout) headIntake(side, z float64) maths.Vec {
	b := e.bore
	return e.headFrame(side).Out(maths.V(side*headPortX*b, headPortY*b, z))
}

// headExhaust locates a head exhaust port at the given side and station.
func (e vEngineLayout) headExhaust(side, z float64) maths.Vec {
	b := e.bore
	return e.headFrame(side).Out(maths.V(-side*headPortX*b, headPortY*b, z))
}

// headPortFrame orients an intake or exhaust connection in the head’s local layout.
func (e vEngineLayout) headPortFrame(side, z float64, intake bool) maths.Subspace {
	at, direction := e.headIntake(side, z), side
	if !intake {
		at, direction = e.headExhaust(side, z), -side
	}
	turn := e.headFrame(side).Orientation.Then(maths.Rotation(maths.YAxis, direction*math.Pi/2))
	return maths.NewSubspace(at, turn, 1)
}
