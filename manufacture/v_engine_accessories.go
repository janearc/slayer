package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// compressor depicts the annular mouth, case and nose of a display compressor.
// Its profile has no aerodynamic meaning.
func (a *gadgetAssembly) compressorCase(at maths.Vec, radius float64, role slot) {
	r := radius
	a.axialAt(at, role, [2]float64{.49 * r, -.50 * r}, [2]float64{.72 * r, -.50 * r},
		[2]float64{r, -.17 * r}, [2]float64{.94 * r, .31 * r},
		[2]float64{.65 * r, .51 * r}, [2]float64{.49 * r, .29 * r})
	a.axialAt(at, gadgetBlack, [2]float64{0, .13 * r}, [2]float64{.61 * r, .13 * r},
		[2]float64{.61 * r, .23 * r}, [2]float64{0, .23 * r})
}

// compressorRotor builds the visible compressor hub and vanes for the cutaway.
func (a *gadgetAssembly) compressorRotor(at maths.Vec, r float64) {
	a.axialAt(at, gadgetHardware, [2]float64{0, -.37 * r}, [2]float64{.14 * r, -.31 * r},
		[2]float64{.23 * r, -.10 * r}, [2]float64{.27 * r, .16 * r}, [2]float64{0, .16 * r})
	for mark := range 8 {
		turn := fullTurn * float64(mark) / 8
		sin, cos := math.Sincos(turn)
		from := at.Add(maths.V(.27*r*cos, .27*r*sin, .05*r))
		to := at.Add(maths.V(.52*r*cos-.06*r*sin, .52*r*sin+.06*r*cos, -.25*r))
		a.rod(from, to, .032*r, gadgetHardware)
	}
}

// frontDrive lays out the pulleys and drive hardware at the front of the engine.
func (e vEngineLayout) frontDrive(a *gadgetAssembly) {
	b, front := e.bore, -e.length()/2
	crank := maths.V(0, e.crankAxisY(), front)
	if !e.assembled {
		a.axialAt(crank, gadgetHardware, [2]float64{0, -.70 * b}, [2]float64{.22 * b, -.70 * b},
			[2]float64{.36 * b, -.55 * b}, [2]float64{.36 * b, .12 * b}, [2]float64{0, .12 * b})
	}
	if !e.spec.CrankSupercharger && !e.spec.CrankGenerator {
		return
	}
	a.casing(gadgetAt(0, .68*b, front-.52*b), gadgetBlack, 2.1*b, 1.15*b, .37*b, .14*b)
	if e.spec.CrankSupercharger {
		at := e.superchargerAt()
		e.installComponent(a, "supercharger", 0, 0)
		a.displayPipe(.26*b, gadgetCasting, crank.Add(maths.V(0, 0, -.53*b)),
			maths.V(-.18*b, 1.44*b, front-.68*b), at.Add(maths.V(0, -.45*b, .30*b)))
		outlet := e.superchargerOutlet()
		junction := outlet.Add(maths.V(.36*b, .12*b, -.24*b))
		a.rod(outlet, junction, e.superchargerOutletRadius(), engineChargeDuct)
		for _, side := range []float64{-1, 1} {
			out := maths.V(side*1.37*b, 3.47*b, front-.58*b)
			target := maths.V(side*e.intakeX(), 3.21*b, front+.03*b)
			if e.spec.HotVTwinTurbos {
				target = e.turboPorts(side).coldIn
			}
			// The two branches start at a single display header.
			a.displayPipe(.16*b, engineChargeDuct, junction, out, target)
		}
	}
	if e.spec.CrankGenerator {
		at := e.generatorAt()
		a.axialAt(at, engineGenerator, [2]float64{0, -.32 * b}, [2]float64{.37 * b, -.32 * b},
			[2]float64{.47 * b, -.20 * b}, [2]float64{.47 * b, .35 * b},
			[2]float64{.38 * b, .49 * b}, [2]float64{0, .49 * b})
		a.displayPipe(.16*b, gadgetBlack, crank.Add(maths.V(.21*b, 0, -.51*b)),
			at.Add(maths.V(-.31*b, 0, .05*b)))
	}
}

// generatorAt locates the generator beside the front drive.
func (e vEngineLayout) generatorAt() maths.Vec {
	return maths.V(1.28*e.bore, 1.22*e.bore, -e.length()/2-.66*e.bore)
}

// turboAt places the compressor clear of the bank and its housing.
func (e vEngineLayout) turboAt(side float64) maths.Vec {
	return maths.V(side*max(.74*e.bore, 1.09*e.turboCaseRadius()),
		max(3.71*e.bore+e.stroke/2, 1.14*e.turboCaseRadius()), -e.length()*.21)
}

// turboBank installs the bank’s turbocharger and connects its hot and cold sides.
func (e vEngineLayout) turboBank(a *gadgetAssembly, side float64) {
	b, length := e.bore, e.length()
	e.installComponent(a, "turbocharger", side, 0)
	turbo := e.turboPorts(side)

	rail := func(z float64) maths.Vec { return maths.V(side*.66*b, 2.83*b+e.stroke/2, z) }
	for i := range e.spec.Cylinders / 2 {
		z := e.station(i)
		port := e.headExhaust(side, z)
		a.displayPipe(.099*b, gadgetExhaust, port, port.Add(maths.V(-side*.21*b, .20*b, 0)), rail(z))
	}
	a.displayPipe(.20*b, gadgetExhaust, rail(e.station(0)-.23*b),
		rail(turbo.hotIn.Z), turbo.hotIn)
	outlet := e.exhaustOutlet(side)
	a.displayPipe(.23*b, gadgetExhaust, turbo.hotOut,
		maths.V(turbo.hotOut.X, turbo.hotOut.Y+.19*b, length/2-.26*b), outlet)
	a.axialAt(outlet, gadgetHardware, [2]float64{.20 * b, -.04 * b}, [2]float64{.252 * b, -.04 * b},
		[2]float64{.252 * b, .29 * b}, [2]float64{.20 * b, .29 * b})
	if e.spec.ExhaustInjectionDisplays {
		e.installComponent(a, "propane-air-manifold", side, 0)
	}
	if !e.spec.StructuralIntercoolers {
		e.chargeOutlet(a, side, 3.25*b)
	}
}

// chargeOutlet routes the compressor discharge toward the intercooler inlet.
func (e vEngineLayout) chargeOutlet(a *gadgetAssembly, side, height float64) {
	b, length := e.bore, e.length()
	from := e.turboPorts(side).coldOut
	a.displayPipe(.23*b, engineChargeDuct, from,
		maths.V(side*1.75*b, from.Y+.12*b, from.Z),
		maths.V(side*2.36*b, height+.15*b, -length/2-.38*b),
		e.coolerIn(side, height))
}

// intercooler installs the cooler and routes its exterior connections.
func (e vEngineLayout) intercooler(a *gadgetAssembly, side float64) {
	b, length := e.bore, e.length()
	x := side * e.intakeX()
	e.installComponent(a, "intercooler", side, 0)
	for _, z := range []float64{-.32 * length, .32 * length} {
		a.rod(maths.V(side*1.15*b, .25*b, z), maths.V(x, 1.90*b, z), .14*b, gadgetCasting)
	}
	e.chargeOutlet(a, side, 2.45*b)
	a.displayPipe(.21*b, engineChargeDuct, e.coolerOut(side),
		maths.V(x, 3.16*b, length/2+.38*b), e.intakeIn(side))
}

// intercoolerCore builds the cooler housing and internal display surfaces.
func (e vEngineLayout) intercoolerCore(a *gadgetAssembly, side float64) {
	b, length := e.bore, e.length()
	x := side * e.intakeX()
	a.casing(gadgetAt(x, 1.82*b, 0), engineCooler, 1.19*b, 1.16*b, length+.31*b, .20*b)
	xOutside := x + side*.58*b
	a.casing(gadgetAt(xOutside, 2.03*b, 0), gadgetFin, .12*b, .76*b, length*.87, .039*b)
	for rib := range 2 * e.spec.Cylinders {
		z := (float64(rib) + .5) / float64(2*e.spec.Cylinders)
		a.rod(maths.V(xOutside+side*.067*b, 2.07*b, length*.84*(z-.5)),
			maths.V(xOutside+side*.067*b, 2.74*b, length*.84*(z-.5)), .019*b, gadgetHardware)
	}
	a.axialAt(e.coolerIn(side, 2.45*b), gadgetHardware,
		[2]float64{.19 * b, -.19 * b}, [2]float64{.28 * b, -.19 * b},
		[2]float64{.28 * b, .20 * b}, [2]float64{.19 * b, .20 * b})
	a.rod(e.coolerOut(side).Add(maths.V(0, 0, -.13*b)), e.coolerOut(side), .23*b, gadgetHardware)
	a.displayPipe(.063*b, engineWaterLine, maths.V(xOutside, 2.18*b, length/2),
		maths.V(xOutside+side*.10*b, 1.71*b, length/2+.20*b),
		maths.V(side*1.28*b, 1.46*b, length/2+.44*b))
}

// exhaustFittings adds the visible auxiliary connections along the exhaust path.
func (e vEngineLayout) exhaustFittings(a *gadgetAssembly, side float64, upstream, downstream maths.Vec) {
	b := e.bore
	// Visible, inert exhibit hardware. These two external lines and
	// the bosses carry no flow, combustion or control settings.
	rail := e.exhaustRail(side)
	for _, port := range []maths.Vec{upstream, downstream} {
		witness := e.exhaustWitness(side, port)
		a.rod(port.Add(maths.V(side*.16*b, .03*b, 0)), witness, .081*b, engineExhaustPort)
		a.displayPipe(.038*b, gadgetHardware, witness, maths.V(rail.X, rail.Y, port.Z), rail)
	}
	a.casing(gadgetAt(rail.X, rail.Y-.12*b, rail.Z), gadgetExhaust, .25*b, .24*b, .46*b, .071*b)
	a.rod(rail.Add(maths.V(side*.12*b, .055*b, -.12*b)),
		rail.Add(maths.V(side*.40*b, .055*b, -.12*b)), .035*b, engineExhaustAir)
	a.rod(rail.Add(maths.V(side*.12*b, -.055*b, .12*b)),
		rail.Add(maths.V(side*.40*b, -.055*b, .12*b)), .035*b, engineExhaustPropane)
}

// services places the drive and plumbing for the engine’s exterior services.
func (e vEngineLayout) services(a *gadgetAssembly) {
	b, rear := e.bore, e.length()/2
	generator := e.generatorAt()
	if e.spec.HydraulicValvetrain {
		pump := maths.V(-1.45*b, .98*b, rear+.33*b)
		a.casing(gadgetAt(pump.X, pump.Y, pump.Z), engineHydraulicUnit, .66*b, .43*b, .73*b, .12*b)
		a.rod(pump.Add(maths.V(0, .33*b, .15*b)),
			pump.Add(maths.V(0, 1.02*b, .15*b)), .19*b, gadgetHardware)
		if e.spec.CrankGenerator {
			a.displayPipe(.044*b, engineCable, generator.Add(maths.V(0, .20*b, .32*b)),
				maths.V(1.22*b, .86*b, rear-.12*b), maths.V(-.73*b, .86*b, rear+.47*b), pump)
		}
		for _, side := range []float64{-1, 1} {
			e.installComponent(a, "hydraulic-manifold", side, 0)
			a.displayPipe(.044*b, engineHydraulicLine, pump.Add(maths.V(0, .36*b, 0)),
				maths.V(side*1.33*b, 1.58*b, rear+.50*b), e.serviceRailPoint(side, true, rear))
		}
	}
	if e.spec.ElectricDrySump {
		pump := maths.V(1.43*b, .70*b, rear+.31*b)
		a.casing(gadgetAt(pump.X, pump.Y, pump.Z), engineOilPump, .67*b, .53*b, .68*b, .13*b)
		tank := maths.V(2.42*b, 1.61*b, rear+.62*b)
		a.rod(tank.Add(maths.V(0, -.93*b, 0)), tank.Add(maths.V(0, .60*b, 0)), .46*b, engineOilTank)
		a.rod(tank.Add(maths.V(0, .51*b, 0)), tank.Add(maths.V(0, .75*b, 0)), .23*b, gadgetHardware)
		a.displayPipe(.066*b, engineOilLine, maths.V(.45*b, .48*b, rear-.02*b),
			pump.Add(maths.V(-.26*b, .20*b, 0)), pump.Add(maths.V(.24*b, .20*b, 0)),
			tank.Add(maths.V(0, -.49*b, .16*b)))
		a.displayPipe(.043*b, engineCable, generator.Add(maths.V(.17*b, .19*b, .16*b)),
			maths.V(1.31*b, .57*b, -rear), maths.V(1.26*b, .57*b, rear-.23*b), pump)
	}
}
