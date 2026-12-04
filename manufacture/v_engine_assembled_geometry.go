package manufacture

import (
	"math"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

type engineLayer struct {
	name string
	draw func(*gadgetAssembly)
}

type engineRotor struct {
	engineLayer
	motion thing.Motion
}

// rotors selects the rotating accessories included by the fully assembled view.
func (row VEngineAssembly) rotors() []engineRotor {
	if row.view != assembledEngine {
		return nil
	}
	e := row.layout
	var rotors []engineRotor
	if e.spec.CrankSupercharger {
		// The crank display is one turn per second. This ratio makes its
		// centrifugal wheel visibly lead the crank during a render.
		drive := assembly.Drive{Hertz: 1, PhaseDeg: throwAngle(0) / maths.Degree}
		rotors = append(rotors, engineRotor{engineLayer{"supercharger-rotor", func(a *gadgetAssembly) {
			a.compressorRotor(maths.Vec{}, e.superchargerRadius())
		}}, thing.PlaceMotion(assembly.Spin{Drive: drive, Ratio: 2}, engineFrameAt(e.superchargerAt()))})
	}
	if e.spec.HotVTwinTurbos {
		// Each turbo shares an axis within its cartridge. Display clocks
		// are independent of the crank and of one another.
		for bank, side := range []float64{-1, 1} {
			name := []string{"left-turbo-spool", "right-turbo-spool"}[bank]
			centre := e.turboAt(side)
			wheels := engineLayer{name, func(a *gadgetAssembly) {
				a.rotorWitness(maths.Vec{}, e.compressorRadius(), -1)
				a.rotorWitness(e.turbineAt(side).Sub(centre), e.turbineRadius(), 1)
			}}
			drive := assembly.Drive{Hertz: 2.9 + .55*float64(bank)}
			rotors = append(rotors, engineRotor{wheels, thing.PlaceMotion(assembly.Spin{Drive: drive, Ratio: 1}, engineFrameAt(centre))})
		}
	}
	return rotors
}

// stationary selects the nonmoving layers for the requested engine view.
func (row VEngineAssembly) stationary() []engineLayer {
	var layers []engineLayer
	if row.hasBlock() {
		layers = append(layers, engineLayer{"crankcase-and-liners", row.drawBlock})
	}
	if row.hasHeads() {
		for bank, side := range []float64{-1, 1} {
			if row.view == engineCutaway && side > 0 {
				continue
			}
			layers = append(layers, engineLayer{[]string{"left-head", "right-head"}[bank],
				func(a *gadgetAssembly) { row.layout.installComponent(a, "cylinder-head", side, 0) }})
		}
	}
	if row.view == assembledEngine {
		layers = append(layers, engineLayer{"ancillaries", row.drawAncillaries})
	}
	return layers
}

// crankOutputZ returns the axial position of the crank output past the block.
func (row VEngineAssembly) crankOutputZ() float64 {
	return row.layout.length()/2 + .62*row.layout.bore
}

// drawCrankshaft builds the crankshaft’s shaft, journals and throws in their local frames.
func (row VEngineAssembly) drawCrankshaft(a *gadgetAssembly) {
	e, b := row.layout, row.layout.bore
	count, end := e.spec.Cylinders/2, e.length()/2
	for i := range count {
		pins := row.pinFrames(i)
		if e.spec.RotatingThrow.LeftCrankpinLeadDeg == 0 {
			drawCrankIn(a, pins[1], row.throw.drawCheeks)
		} else {
			row.drawSplitThrow(a, pins)
		}
		if a.trouble != nil {
			return
		}
	}
	for j := range count + 1 {
		z := row.mainZ(j)
		half := e.pitch()/2 - row.throw.cheekHalf - .119*b
		lo, hi := z-half, z+half
		if j == 0 {
			lo = z - .62*b
		}
		if j == count {
			hi = z + .55*b
		}
		a.rod(maths.V(0, 0, lo), maths.V(0, 0, hi), throwMainRadius*b, engineJournal)
	}
	a.witnessRing(maths.V(0, 0, end+.53*b), .088*b, .40*b, .07*b, engineCrank)
	a.witnessRing(maths.V(0, 0, end+.56*b), .39*b, .429*b, .041*b, engineJournal)
	a.witnessRing(maths.V(0, 0, -end-.56*b), .097*b, .31*b, .059*b, engineCrank)
	for i := range 8 {
		s, c := math.Sincos(fullTurn * float64(i) / 8)
		a.rod(maths.V(.23*b*c, .23*b*s, end+.55*b), maths.V(.23*b*c, .23*b*s, row.crankOutputZ()), .043*b, gadgetHardware)
	}
}

// drawCrankIn places one layer of crank geometry under the supplied frame.
func drawCrankIn(a *gadgetAssembly, frame maths.Subspace, draw func(*gadgetAssembly)) {
	layer := gadgetAssembly{instrumentAssembly: instrumentAssembly{fine: a.fine}}
	draw(&layer)
	if layer.trouble != nil {
		a.trouble = layer.trouble
		return
	}
	for _, p := range layer.object.parts {
		p.space = p.space.Within(frame)
		a.object.parts = append(a.object.parts, p)
	}
}

// drawSplitThrow gives each rod its own journal and retains one rigid
// crankshaft by bridging the two axes in the space between the bearings.
func (row VEngineAssembly) drawSplitThrow(a *gadgetAssembly, pins [2]maths.Subspace) {
	one, b := row.throw, row.throw.bore
	webHalf := one.pitchHalf - one.seatHalf - .012*b
	for bank, side := range []float64{-1, 1} {
		drawCrankIn(a, pins[bank], func(layer *gadgetAssembly) {
			one.drawCheek(layer, side)
			layer.rod(maths.V(0, one.radius, side*(webHalf-.001*b)),
				maths.V(0, one.radius, side*(one.cheekHalf+.001*b)), throwPinRadius*b, engineJournal)
		})
		if a.trouble != nil {
			return
		}
	}
	left := pins[0].Out(maths.V(0, one.radius, 0))
	right := pins[1].Out(maths.V(0, one.radius, 0))
	link := right.Sub(left)
	dir := link.Unit()
	frame := maths.NewSubspace(left.Sub(dir.Scale(.155*b)),
		maths.Orientation{X: dir.Cross(maths.ZAxis), Y: dir, Z: maths.ZAxis}, 1)
	a.casing(frame, engineCrank, .31*b, link.Len()+.31*b, 2*webHalf, .007*b)
}

// drawBlock constructs the stationary crankcase and cylinder banks.
func (row VEngineAssembly) drawBlock(a *gadgetAssembly) {
	e, b := row.layout, row.layout.bore
	axis, end := e.crankAxisY(), e.length()/2
	cutaway := row.view == engineCutaway
	a.feet(2.4*b, .24*b, 2*end+.51*b)
	a.casing(gadgetAt(0, .18*b, 0), gadgetBlack, 2.18*b, .38*b, 2*end+.19*b, .14*b)
	for _, side := range []float64{-1, 1} {
		if !cutaway || side < 0 {
			a.casing(gadgetAt(side*.97*b, .43*b, 0), gadgetCasting, .32*b, axis-.16*b, 2*end+.25*b, .083*b)
		}
		for i := range e.spec.Cylinders / 2 {
			bank := e.bank(side)
			bank.Origin = bank.Out(maths.V(0, 0, e.station(i)))
			bottom, top := (boreLinerBottom-assembledBankDatum)*b, e.stroke+engineHeadDeck*b
			if cutaway && side > 0 {
				a.add(cutEngineLiner{b, bottom, top}, bank, engineBore)
			} else {
				a.turned(bank, engineBore, [2]float64{.5 * b, bottom}, [2]float64{.57 * b, bottom},
					[2]float64{.62 * b, top - .18*b}, [2]float64{.63 * b, top}, [2]float64{.5 * b, top})
			}
		}
	}
	for j := range e.spec.Cylinders/2 + 1 {
		z := row.mainZ(j)
		a.casing(gadgetAt(0, .49*b, z), gadgetCasting, .60*b, axis-.61*b, .14*b, .046*b)
		a.witnessRing(maths.V(0, axis, z), mainBoreRadius*b, .166*b, mainBearingHalf*b, engineBearing)
		a.witnessRing(maths.V(0, axis, z), .165*b, .218*b, .088*b, gadgetCasting)
	}
}

// cutEngineLiner is a capped half liner for inspecting working pistons.
type cutEngineLiner struct{ bore, bottom, top float64 }

// skin makes the cutaway liner shell at the requested resolution.
func (liner cutEngineLiner) skin(fine cut) surface {
	b := liner.bore
	profile := [][2]float64{{.5 * b, liner.bottom}, {.60 * b, liner.bottom}, {.63 * b, liner.top}, {.5 * b, liner.top}}
	sides := max(4, fine.around/2)
	point := func(mark, band int) maths.Vec {
		angle := math.Pi/2 + math.Pi*float64(mark)/float64(sides)
		s, c := math.Sincos(angle)
		r, y := profile[band][0], profile[band][1]
		return maths.V(r*c, y, -r*s)
	}
	var out surface
	for band := range profile {
		next := (band + 1) % len(profile)
		for mark := range sides {
			out = quad(out, point(mark, band), point(mark+1, band), point(mark+1, next), point(mark, next))
		}
	}
	out = quad(out, point(0, 0), point(0, 1), point(0, 2), point(0, 3))
	out = quad(out, point(sides, 3), point(sides, 2), point(sides, 1), point(sides, 0))
	return out
}

// drawAncillaries adds the ancillaries visible in the assembled display.
func (row VEngineAssembly) drawAncillaries(a *gadgetAssembly) {
	e := row.layout
	e.frontDrive(a)
	for _, side := range []float64{-1, 1} {
		if e.spec.HotVTwinTurbos {
			e.turboBank(a, side)
		}
		if e.spec.StructuralIntercoolers {
			e.intercooler(a, side)
		}
		e.installComponent(a, "intake-manifold", side, 0)
		if e.spec.DirectInjection {
			e.installComponent(a, "fuel-manifold", side, 0)
		}
	}
	e.services(a)
}
