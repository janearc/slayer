package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

const (
	inchInMetres  = .0254
	witnessBlades = 10
)

// compressorRadius uses the authored wheel diameter, falling back to the bore scale.
func (e vEngineLayout) compressorRadius() float64 {
	if e.spec.TurboCompressorMM == 0 {
		return .40 * e.bore
	}
	return e.spec.TurboCompressorMM / 2000
}

// turbineRadius uses the authored turbine diameter, falling back to the bore scale.
func (e vEngineLayout) turbineRadius() float64 {
	if e.spec.TurboTurbineMM == 0 {
		return .38 * e.bore
	}
	return e.spec.TurboTurbineMM / 2000
}

// turboCaseRadius allows clearance around the larger of the two wheels.
func (e vEngineLayout) turboCaseRadius() float64 {
	return 1.28 * max(e.compressorRadius(), e.turbineRadius())
}

// turboDisplayPorts holds connection points in engine space.
type turboDisplayPorts struct{ coldIn, coldOut, hotIn, hotOut maths.Vec }

// turbineAt places the hot wheel aft of the compressor on the same shaft.
func (e vEngineLayout) turbineAt(side float64) maths.Vec {
	return e.turboAt(side).Add(maths.V(0, 0, 1.2*e.compressorRadius()+e.turbineRadius()))
}

// turboPorts locates the four hose connections around the two wheels.
func (e vEngineLayout) turboPorts(side float64) turboDisplayPorts {
	cold, hot := e.turboAt(side), e.turbineAt(side)
	c, h := e.compressorRadius(), e.turbineRadius()
	return turboDisplayPorts{
		coldIn:  cold.Add(maths.V(0, 0, -.49*c)),
		coldOut: cold.Add(maths.V(side*1.33*c, .14*c, .16*c)),
		hotIn:   hot.Add(maths.V(0, -1.16*h, 0)),
		hotOut:  hot.Add(maths.V(0, 0, .49*h)),
	}
}

// turboCartridge builds the coupled housings and exposes the wheels in the cutaway.
func (e vEngineLayout) turboCartridge(a *gadgetAssembly, side float64) {
	cold, hot := e.turboAt(side), e.turbineAt(side)
	c, h := e.compressorRadius(), e.turbineRadius()
	a.displayWheelCase(cold, c, 1, engineTurboHousing)
	a.displayWheelCase(hot, h, -1, gadgetExhaust)
	// The stub between the two housings is visibly shorter than either case.
	a.rod(cold.Add(maths.V(0, 0, .31*c)), hot.Add(maths.V(0, 0, -.31*h)),
		.58*min(c, h), gadgetBlack)
	ports := e.turboPorts(side)
	a.rod(cold.Add(maths.V(side*.93*c, .14*c, .16*c)), ports.coldOut, .34*c, gadgetHardware)
	a.rod(hot.Add(maths.V(0, -.87*h, 0)), ports.hotIn, .36*h, gadgetExhaust)
	if !e.assembled {
		a.rotorWitness(cold, c, -1)
		a.rotorWitness(hot, h, 1)
	}
}

// displayWheelCase is an open cosmetic housing with an internal cavity
// wider than its rotor. Direction selects which end is visible.
func (a *gadgetAssembly) displayWheelCase(at maths.Vec, r, direction float64, role slot) {
	profile := [][2]float64{{1.04 * r, -.49 * r}, {1.15 * r, -.49 * r},
		{1.28 * r, -.21 * r}, {1.28 * r, .18 * r},
		{1.13 * r, .38 * r}, {.62 * r, .38 * r}, {.62 * r, .19 * r},
		{1.04 * r, .19 * r}}
	if direction < 0 {
		for i := range profile {
			profile[i][1] *= -1
		}
		for i, j := 0, len(profile)-1; i < j; i, j = i+1, j-1 {
			profile[i], profile[j] = profile[j], profile[i]
		}
	}
	a.axialAt(at, role, profile...)
}

// rotorWitness draws a simplified wheel, with face selecting the visible side.
func (a *gadgetAssembly) rotorWitness(at maths.Vec, radius, face float64) {
	// The disc's exact radius is independent of the housing and bolts.
	a.axialAt(at, engineWheel, [2]float64{0, -.11 * radius},
		[2]float64{radius, -.11 * radius}, [2]float64{radius, .11 * radius},
		[2]float64{0, .11 * radius})
	a.axialAt(at, gadgetHardware, [2]float64{0, -.27 * radius},
		[2]float64{.21 * radius, -.27 * radius}, [2]float64{.21 * radius, .27 * radius},
		[2]float64{0, .27 * radius})
	for blade := range witnessBlades {
		sin, cos := math.Sincos(fullTurn * float64(blade) / witnessBlades)
		from := at.Add(maths.V(.25*radius*cos, .25*radius*sin, face*.20*radius))
		to := at.Add(maths.V(radius*(.85*cos-.19*sin), radius*(.85*sin+.19*cos), face*.13*radius))
		a.rod(from, to, .053*radius, gadgetBlack)
	}
}

// superchargerAt places the blower ahead of the block above the crank centreline.
func (e vEngineLayout) superchargerAt() maths.Vec {
	b := e.bore
	return maths.V(-.18*b, max(2.20*b, e.superchargerRadius()+.23*b), -e.length()/2-1.50*b)
}

// superchargerRadius reads the volute diameter in inches or scales it with the bore.
func (e vEngineLayout) superchargerRadius() float64 {
	if e.spec.SuperchargerVoluteIn == 0 {
		return .78 * e.bore
	}
	return e.spec.SuperchargerVoluteIn * inchInMetres / 2
}

// superchargerOutletRadius reads the outlet diameter or derives it from the bore.
func (e vEngineLayout) superchargerOutletRadius() float64 {
	if e.spec.SuperchargerOutletIn == 0 {
		return .29 * e.bore
	}
	return e.spec.SuperchargerOutletIn * inchInMetres / 2
}

// superchargerOutlet locates the tangent outlet on the rim of the volute.
func (e vEngineLayout) superchargerOutlet() maths.Vec {
	r := e.superchargerRadius()
	return e.superchargerAt().Add(maths.V(1.15*r, .69*r, .16*r))
}

// superchargerBody assembles the volute, tangent outlet, and optional exposed rotor.
func (e vEngineLayout) superchargerBody(a *gadgetAssembly) {
	at, volute, outlet := e.superchargerAt(), e.superchargerRadius(), e.superchargerOutletRadius()
	a.compressorCase(at, volute, engineSupercharger)
	if !e.assembled {
		a.compressorRotor(at, volute)
	}
	tangent := maths.NewSubspace(e.superchargerOutlet(), maths.Rotation(maths.ZAxis, -math.Pi/2), 1)
	a.turned(tangent, gadgetCasting, [2]float64{outlet, -.49 * volute},
		[2]float64{1.10 * outlet, -.49 * volute}, [2]float64{1.10 * outlet, 0},
		[2]float64{outlet, 0})
}

// pistonFrame alternates the stroke of successive pistons in a bank for the display.
func (e vEngineLayout) pistonFrame(side float64, i int) maths.Subspace {
	bank := e.bank(side)
	bank.Origin = bank.Out(maths.V(0, .48*e.bore+float64(i%2)*e.stroke, e.station(i)))
	return bank
}

// wristPin locates the small end of the connecting rod below the piston crown.
func (e vEngineLayout) wristPin(side float64, i int) maths.Vec {
	return e.pistonFrame(side, i).Out(maths.V(0, -.21*e.bore, 0))
}

// pistonBody turns the crown, ring grooves and skirt around the cylinder axis.
func (e vEngineLayout) pistonBody(a *gadgetAssembly, side float64, i int) {
	b, frame := e.bore, e.pistonFrame(side, i)
	a.turned(frame, enginePiston, [2]float64{0, -.34 * b}, [2]float64{.42 * b, -.34 * b},
		[2]float64{.47 * b, -.26 * b}, [2]float64{.47 * b, -.08 * b},
		[2]float64{.451 * b, -.08 * b}, [2]float64{.451 * b, -.056 * b},
		[2]float64{.47 * b, -.056 * b}, [2]float64{.47 * b, -.037 * b},
		[2]float64{.452 * b, -.037 * b}, [2]float64{.452 * b, -.022 * b},
		[2]float64{.47 * b, -.022 * b}, [2]float64{.47 * b, 0},
		[2]float64{0, 0})
	pin := e.wristPin(side, i)
	a.rod(pin.Add(maths.V(0, 0, -.44*b)), pin.Add(maths.V(0, 0, .44*b)), .09*b, gadgetHardware)
}

// crankPin spaces the crank throws around the shaft and along the cylinder stations.
func (e vEngineLayout) crankPin(i int) maths.Vec {
	turn := fullTurn * float64(i) / float64(e.spec.Cylinders/2)
	sin, cos := math.Sincos(turn)
	return maths.V(.5*e.stroke*cos, e.crankAxisY()+.5*e.stroke*sin, e.station(i))
}

// crankAxisY leaves room for the lowest throw and scales with the bore.
func (e vEngineLayout) crankAxisY() float64 {
	return max(1.12*e.bore, .5*e.stroke+.26*e.bore)
}

// witnessRing turns an annular cross section about the engine axis.
func (a *gadgetAssembly) witnessRing(at maths.Vec, inner, outer, half float64, role slot) {
	a.axialAt(at, role, [2]float64{inner, -half}, [2]float64{outer, -half},
		[2]float64{outer, half}, [2]float64{inner, half})
}

// connectingRod joins the wrist and crank pins with two bearing rings and a shank.
func (e vEngineLayout) connectingRod(a *gadgetAssembly, side float64, i int) {
	b := e.bore
	big, small := e.crankPin(i), e.wristPin(side, i)
	a.witnessRing(big, .14*b, .22*b, .079*b, engineRod)
	a.witnessRing(small, .09*b, .158*b, .067*b, engineRod)
	dir := small.Sub(big).Unit()
	length := big.Sub(small).Len()
	a.rod(big.Add(dir.Scale(min(.175*b, .3*length))),
		small.Sub(dir.Scale(min(.126*b, .25*length))), .075*b, gadgetHardware)
	if length > .53*b {
		a.rod(big.Add(dir.Scale(.24*b)).Add(maths.V(0, 0, -.045*b)),
			small.Sub(dir.Scale(.20*b)).Add(maths.V(0, 0, -.045*b)), .058*b, engineRod)
	}
}

// crankshaft adds the main shaft, offset journals, cheeks and end flange.
func (e vEngineLayout) crankshaft(a *gadgetAssembly) {
	b, end := e.bore, e.length()/2
	y := e.crankAxisY()
	a.rod(maths.V(0, y, -end-.53*b), maths.V(0, y, end+.25*b), .117*b, engineCrank)
	for i := range e.spec.Cylinders / 2 {
		pin := e.crankPin(i)
		a.rod(pin.Add(maths.V(0, 0, -.21*b)), pin.Add(maths.V(0, 0, .21*b)), .14*b, gadgetHardware)
		for _, side := range []float64{-1, 1} {
			at := pin.Add(maths.V(0, 0, side*.27*b))
			a.rod(maths.V(0, y, at.Z), at, .13*b, engineCrank)
			a.rod(maths.V(0, y, at.Z-.075*b), maths.V(0, y, at.Z+.075*b), .26*b, engineCrank)
		}
	}
	a.witnessRing(maths.V(0, y, end+.15*b), .093*b, .39*b, .10*b, engineCrank)
}
