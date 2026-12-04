package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// component selects a standalone display module and supplies its local and installed reference frames.
func (e vEngineLayout) component(name string, side float64, i int) vEngineComponent {
	p := vEngineComponent{layout: e, ref: EngineComponentReference{
		Component: name, Anchors: map[string]maths.Subspace{"mount": engineFrameAt(maths.V(0, 0, 0))},
	}}
	if side < 0 {
		p.ref.Bank = "left"
	} else if side > 0 {
		p.ref.Bank = "right"
	}
	world := map[string]maths.Subspace{}
	anchor := func(name string, at maths.Vec) { world[name] = engineFrameAt(at) }
	b, end := e.bore, e.length()/2
	switch name {
	case "turbocharger":
		ports := e.turboPorts(side)
		p.ref.Installed = engineFrameAt(e.turboAt(side))
		anchor("compressor-in", ports.coldIn)
		anchor("compressor-out", ports.coldOut)
		anchor("turbine-in", ports.hotIn)
		anchor("turbine-out", ports.hotOut)
		p.draw = func(a *gadgetAssembly) { e.turboCartridge(a, side) }
	case "intercooler":
		p.ref.Installed = engineFrameAt(maths.V(side*e.intakeX(), 1.82*b, 0))
		anchor("charge-in", e.coolerIn(side, 2.45*b))
		anchor("charge-out", e.coolerOut(side))
		anchor("coolant-out", e.coolerWaterOut(side))
		for index, z := range []float64{-.64 * end, .64 * end} {
			anchor(fmt.Sprintf("brace-%d", index+1), maths.V(side*e.intakeX(), 1.90*b, z))
		}
		p.draw = func(a *gadgetAssembly) { e.intercoolerCore(a, side) }
	case "cylinder-head":
		p.ref.Installed = e.headFrame(side)
		for j := range e.spec.Cylinders / 2 {
			world[fmt.Sprintf("intake-%d", j+1)] = e.headPortFrame(side, e.station(j), true)
			world[fmt.Sprintf("exhaust-%d", j+1)] = e.headPortFrame(side, e.station(j), false)
			if e.spec.HydraulicValvetrain {
				anchor(fmt.Sprintf("hydraulic-%d", j+1), e.serviceBranch(side, true, e.station(j)))
			}
			if e.spec.DirectInjection {
				anchor(fmt.Sprintf("injector-%d", j+1), e.injectorTip(side, e.station(j)))
			}
		}
		p.draw = func(a *gadgetAssembly) { e.cylinderHead(a, side) }
	case "intake-manifold":
		p.ref.Installed = engineFrameAt(e.intakeIn(side))
		anchor("charge-in", e.intakeIn(side))
		for j := range e.spec.Cylinders / 2 {
			world[fmt.Sprintf("runner-%d", j+1)] = e.headPortFrame(side, e.station(j), true)
		}
		p.draw = func(a *gadgetAssembly) { e.intakes(a, side) }
	case "supercharger":
		p.ref.Installed = engineFrameAt(e.superchargerAt())
		anchor("drive", e.superchargerAt().Add(maths.V(0, -.45*b, .30*b)))
		world["charge-out"] = maths.NewSubspace(e.superchargerOutlet(), maths.Rotation(maths.YAxis, math.Pi/2), 1)
		p.draw = e.superchargerBody
	case "hydraulic-manifold", "fuel-manifold":
		hydraulic := name == "hydraulic-manifold"
		feed := e.serviceRailPoint(side, hydraulic, end)
		p.ref.Installed = engineFrameAt(feed)
		anchor("feed", feed)
		for j := range e.spec.Cylinders / 2 {
			anchor(fmt.Sprintf("branch-%d", j+1), e.serviceBranch(side, hydraulic, e.station(j)))
		}
		p.draw = func(a *gadgetAssembly) { e.serviceManifold(a, side, hydraulic) }
	case "propane-air-manifold":
		p.ref.Installed = engineFrameAt(e.exhaustRail(side))
		anchor("air", e.exhaustFeed(side, true))
		anchor("propane", e.exhaustFeed(side, false))
		upstream, downstream := e.exhaustInjectionSites(side)
		anchor("upstream-witness", e.exhaustWitness(side, upstream))
		anchor("downstream-witness", e.exhaustWitness(side, downstream))
		p.draw = func(a *gadgetAssembly) { e.exhaustFittings(a, side, upstream, downstream) }
	case "piston":
		p.ref.Cylinder = i + 1
		p.ref.Installed = e.pistonFrame(side, i)
		anchor("wrist-pin", e.wristPin(side, i))
		p.draw = func(a *gadgetAssembly) { e.pistonBody(a, side, i) }
	case "connecting-rod":
		p.ref.Cylinder = i + 1
		p.ref.Installed, _ = spaceAlong(e.crankPin(i), e.wristPin(side, i).Sub(e.crankPin(i)))
		anchor("big-end", e.crankPin(i))
		anchor("small-end", e.wristPin(side, i))
		p.draw = func(a *gadgetAssembly) { e.connectingRod(a, side, i) }
	case "crankshaft":
		y := e.crankAxisY()
		p.ref.Installed = engineFrameAt(maths.V(0, y, 0))
		anchor("front-drive", maths.V(0, y, -end-.53*b))
		anchor("flywheel", maths.V(0, y, end+.25*b))
		for j := range e.spec.Cylinders / 2 {
			anchor(fmt.Sprintf("crankpin-%d", j+1), e.crankPin(j))
		}
		p.draw = e.crankshaft
	}
	for name, target := range world {
		f := p.ref.Installed
		turn := maths.Orientation{
			X: f.Orientation.In(target.Orientation.X),
			Y: f.Orientation.In(target.Orientation.Y),
			Z: f.Orientation.In(target.Orientation.Z),
		}
		p.ref.Anchors[name] = maths.NewSubspace(f.In(target.Origin), turn, 1)
	}
	return p
}

// headFrame places the cylinder head on the bank and applies the exploded offset when shown.
func (e vEngineLayout) headFrame(side float64) maths.Subspace {
	frame := e.bank(side)
	deck := e.stroke + engineHeadDeck*e.bore
	if e.spec.ExplodedCylinderBank && side > 0 {
		deck += .84 * e.bore
	}
	frame.Origin = frame.Out(maths.V(0, deck, 0))
	return frame
}

// injectorTip locates the injector connection in the placed cylinder head frame.
func (e vEngineLayout) injectorTip(side, z float64) maths.Vec {
	b := e.bore
	return e.headFrame(side).Out(maths.V(0, .53*b, z-.139*b))
}

// serviceRailPoint locates the fuel or hydraulic rail at a longitudinal station.
func (e vEngineLayout) serviceRailPoint(side float64, hydraulic bool, z float64) maths.Vec {
	b := e.bore
	x := side * .63 * b
	if hydraulic {
		x = -x
	}
	return e.headFrame(side).Out(maths.V(x, .59*b, z))
}

// serviceBranch locates the branch endpoint on the injector or valve actuator.
func (e vEngineLayout) serviceBranch(side float64, hydraulic bool, z float64) maths.Vec {
	if !hydraulic {
		return e.injectorTip(side, z)
	}
	b := e.bore
	return e.headFrame(side).Out(maths.V(-side*.46*b, .507*b, z+.12*b))
}

// serviceManifold adds the bank’s lengthwise service rail and branches to its cylinders.
func (e vEngineLayout) serviceManifold(a *gadgetAssembly, side float64, hydraulic bool) {
	b, end := e.bore, e.length()/2
	point := func(z float64) maths.Vec { return e.serviceRailPoint(side, hydraulic, z) }
	role := engineFuelRail
	if hydraulic {
		role = engineHydraulicLine
	}
	a.rod(point(-end), point(end), .081*b, role)
	for i := range e.spec.Cylinders / 2 {
		z := e.station(i)
		port := e.serviceBranch(side, hydraulic, z)
		a.displayPipe(.036*b, role, point(z), port.Add(maths.V(0, .089*b, 0)), port)
	}
}

// coolerIn locates the charge inlet at the front of the intercooler.
func (e vEngineLayout) coolerIn(side, height float64) maths.Vec {
	return maths.V(side*e.intakeX(), height, -e.length()/2-.25*e.bore)
}

// coolerOut locates the charge outlet at the rear of the intercooler.
func (e vEngineLayout) coolerOut(side float64) maths.Vec {
	return maths.V(side*e.intakeX(), 2.62*e.bore, e.length()/2+.10*e.bore)
}

// coolerWaterOut locates the separate coolant outlet aft of the intercooler.
func (e vEngineLayout) coolerWaterOut(side float64) maths.Vec {
	return maths.V(side*1.28*e.bore, 1.46*e.bore, e.length()/2+.44*e.bore)
}

// intakeIn locates the charge connection on the intake manifold.
func (e vEngineLayout) intakeIn(side float64) maths.Vec {
	return maths.V(side*e.intakeX(), 3.26*e.bore, e.length()/2-.07*e.bore)
}

// exhaustRail locates the auxiliary exhaust rail on the selected bank.
func (e vEngineLayout) exhaustRail(side float64) maths.Vec {
	return maths.V(side*1.55*e.bore, 3.31*e.bore, e.length()*.37)
}

// exhaustOutlet places the tail connection relative to the turbine’s hot outlet.
func (e vEngineLayout) exhaustOutlet(side float64) maths.Vec {
	ports := e.turboPorts(side)
	return maths.V(side*1.07*e.bore, ports.hotOut.Y+.25*e.bore, e.length()/2+.54*e.bore)
}

// exhaustInjectionSites locates the two auxiliary fittings on the exhaust path.
func (e vEngineLayout) exhaustInjectionSites(side float64) (maths.Vec, maths.Vec) {
	ports := e.turboPorts(side)
	return maths.V(side*.66*e.bore, 2.83*e.bore+e.stroke/2, ports.hotIn.Z), e.exhaustOutlet(side)
}

// exhaustWitness offsets a fitting’s visible end from its exhaust connection.
func (e vEngineLayout) exhaustWitness(side float64, port maths.Vec) maths.Vec {
	return port.Add(maths.V(side*.24*e.bore, .07*e.bore, 0))
}

// exhaustFeed locates the auxiliary air or fuel feed on the selected bank.
func (e vEngineLayout) exhaustFeed(side float64, air bool) maths.Vec {
	direction := 1.0
	if !air {
		direction = -1
	}
	b := e.bore
	return e.exhaustRail(side).Add(maths.V(side*.40*b, direction*.055*b, -direction*.12*b))
}
