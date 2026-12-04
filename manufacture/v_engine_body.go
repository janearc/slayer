package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

const (
	engineValve slot = gadgetTip + 1 + iota
	enginePlug
	engineInjector
	engineCooler
	engineTurboHousing
	engineSupercharger
	engineGenerator
	engineHydraulicUnit
	engineOilPump
	engineOilTank
	engineExhaustPort
	engineChargeDuct
	engineWaterLine
	engineHydraulicLine
	engineOilLine
	engineCable
	engineExhaustAir
	engineExhaustPropane
	engineBore
	enginePiston
	engineWheel
	engineRod
	engineCrank
	engineFuelRail
	engineIntakeFace
	engineExhaustFace
	enginePlugNose
	engineInjectorNose
)

// dressVEngine assigns the display finishes used by the V-engine components.
func dressVEngine(a *gadgetAssembly) {
	a.tint(gadgetCasting, maths.RGB(.32, .38, .41))
	a.tint(gadgetCover, maths.RGB(.36, .055, .042))
	a.tint(gadgetExhaust, maths.RGB(.31, .16, .086))
	for id, look := range map[slot]thing.Material{
		engineValve:          {Name: "valve actuator", Colour: maths.RGB(.085, .39, .52), Gloss: .29},
		enginePlug:           {Name: "ceramic plug cap", Colour: maths.RGB(.87, .83, .70), Gloss: .27},
		engineInjector:       {Name: "direct injector", Colour: maths.RGB(.72, .46, .17), Gloss: .4},
		engineCooler:         {Name: "structural air-water exchanger", Colour: maths.RGB(.51, .60, .64), Gloss: .36},
		engineTurboHousing:   {Name: "turbo compressor housing", Colour: maths.RGB(.46, .57, .65), Gloss: .35},
		engineSupercharger:   {Name: "centrifugal supercharger", Colour: maths.RGB(.68, .51, .27), Gloss: .36},
		engineGenerator:      {Name: "crank generator", Colour: maths.RGB(.50, .48, .43), Gloss: .24},
		engineHydraulicUnit:  {Name: "electrohydraulic module", Colour: maths.RGB(.10, .29, .41), Gloss: .27},
		engineOilPump:        {Name: "electric dry-sump pump", Colour: maths.RGB(.48, .33, .20), Gloss: .27},
		engineOilTank:        {Name: "oil reservoir", Colour: maths.RGB(.43, .32, .22), Gloss: .4},
		engineExhaustPort:    {Name: "inert exhaust injection fitting", Colour: maths.RGB(.71, .30, .17), Gloss: .26},
		engineChargeDuct:     {Name: "charge air duct", Colour: maths.RGB(.26, .47, .53), Gloss: .34},
		engineWaterLine:      {Name: "exchanger water line", Colour: maths.RGB(.095, .28, .42), Gloss: .24},
		engineHydraulicLine:  {Name: "valvetrain hydraulic line", Colour: maths.RGB(.13, .40, .53), Gloss: .25},
		engineOilLine:        {Name: "dry-sump oil line", Colour: maths.RGB(.42, .26, .13), Gloss: .25},
		engineCable:          {Name: "generator harness", Colour: maths.RGB(.11, .14, .16), Gloss: .20},
		engineExhaustAir:     {Name: "inert exhaust air feed", Colour: maths.RGB(.36, .61, .65), Gloss: .24},
		engineExhaustPropane: {Name: "inert exhaust propane feed", Colour: maths.RGB(.77, .48, .19), Gloss: .27},
		engineBore:           {Name: "cylinder liner", Colour: maths.RGB(.32, .34, .35), Gloss: .36},
		enginePiston:         {Name: "piston witness", Colour: maths.RGB(.70, .68, .60), Gloss: .46},
		engineWheel:          {Name: "turbo wheel", Colour: maths.RGB(.66, .65, .63), Gloss: .47},
		engineRod:            {Name: "connecting rod", Colour: maths.RGB(.37, .39, .42), Gloss: .36},
		engineCrank:          {Name: "crankshaft", Colour: maths.RGB(.29, .33, .36), Gloss: .43},
		engineFuelRail:       {Name: "fuel manifold", Colour: maths.RGB(.63, .38, .13), Gloss: .36},
		engineIntakeFace:     {Name: "intake valve face", Colour: maths.RGB(.68, .71, .72), Gloss: .32},
		engineExhaustFace:    {Name: "exhaust valve face", Colour: maths.RGB(.49, .34, .24), Gloss: .26},
		enginePlugNose:       {Name: "spark-plug nose", Colour: maths.RGB(.90, .84, .66), Gloss: .28},
		engineInjectorNose:   {Name: "injector tip", Colour: maths.RGB(.76, .43, .16), Gloss: .28},
	} {
		material := look
		a.object.dressed[id] = &material
	}
}

// build lays out the authored V-engine display and its installed modules.
func (e vEngineLayout) build(a *gadgetAssembly) {
	dressVEngine(a)
	b, length := e.bore, e.length()
	a.feet(2.4*b, .33*b, length+.68*b)
	a.casing(gadgetAt(0, .20*b, 0), gadgetBlack, 1.95*b, .52*b, length, .16*b)
	a.casing(gadgetAt(0, .60*b, 0), gadgetCasting, 2.52*b, 1.20*b, length+.22*b, .22*b)
	e.installComponent(a, "crankshaft", 0, 0)
	e.frontDrive(a)
	for _, side := range []float64{-1, 1} {
		e.cylinderBank(a, side)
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

// cylinderBank builds one bank’s block and cylinder geometry.
func (e vEngineLayout) cylinderBank(a *gadgetAssembly, side float64) {
	b, length := e.bore, e.length()
	pose := e.bank(side)
	deck := e.stroke + .96*b
	exploded := e.spec.ExplodedCylinderBank && side > 0
	if exploded {
		deck += .84 * b
	} else {
		a.casing(pose, gadgetCasting, 1.24*b, deck, length, .18*b)
	}
	e.installComponent(a, "cylinder-head", side, 0)
	for i := range e.spec.Cylinders / 2 {
		z := e.station(i)
		if exploded {
			e.openCylinder(a, pose, z)
			e.installComponent(a, "piston", side, i)
			e.installComponent(a, "connecting-rod", side, i)
			continue
		}
		shoulder := pose
		shoulder.Origin = pose.Out(maths.V(0, deck-.40*b, z))
		a.casing(shoulder, gadgetCasting, 1.38*b, .29*b, .98*b, .12*b)
	}
}

// openCylinder shows the specified bore as an actual opening. The first
// two piston witnesses are parked at opposite ends of the full stroke.
func (e vEngineLayout) openCylinder(a *gadgetAssembly, bank maths.Subspace, z float64) {
	b := e.bore
	liner := bank
	liner.Origin = bank.Out(maths.V(0, 0, z))
	top, bottom := .81*b+e.stroke, .16*b
	a.turned(liner, engineBore,
		[2]float64{b / 2, bottom}, [2]float64{.59 * b, bottom},
		[2]float64{.59 * b, top}, [2]float64{b / 2, top})
}

// intakes adds the bank’s intake hardware at the configured stations.
func (e vEngineLayout) intakes(a *gadgetAssembly, side float64) {
	b, length := e.bore, e.length()
	x := side * e.intakeX()
	y := 3.38 * b
	a.casing(gadgetAt(x, y-.32*b, 0), engineChargeDuct, .52*b, .43*b, length+.14*b, .12*b)
	for i := range e.spec.Cylinders / 2 {
		z := e.station(i)
		port := e.headIntake(side, z)
		a.displayPipe(.12*b, engineChargeDuct, maths.V(x, y-.13*b, z),
			maths.V(x-side*.36*b, y+.03*b, z), port)
	}
}

// intakeX locates the intake horizontally from the engine centreline.
func (e vEngineLayout) intakeX() float64 {
	return 3.03*e.bore + .85*e.stroke
}

// displayPipe joins displayed pipe segments along the supplied sequence of points.
func (a *gadgetAssembly) displayPipe(radius float64, material slot, path ...maths.Vec) {
	const elbowBands = 8
	for i := 1; i < len(path); i++ {
		a.rod(path[i-1], path[i], radius, material)
		if i < len(path)-1 {
			at := path[i]
			a.turned(gadgetAt(at.X, at.Y, at.Z), material, displayJointProfile(radius, elbowBands)...)
		}
	}
}

// axialAt turns a radial profile about the local engine shaft axis.
func (a *gadgetAssembly) axialAt(at maths.Vec, role slot, profile ...[2]float64) {
	pose := maths.NewSubspace(at, maths.Rotation(maths.XAxis, math.Pi/2), 1)
	a.turned(pose, role, profile...)
}
