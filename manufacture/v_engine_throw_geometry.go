package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

const (
	engineJournal = engineInjectorNose + 1 + iota
	engineBearing
	engineRing
)

// dressThrow adds the rotating throw’s display finishes to the shared engine palette.
func dressThrow(a *gadgetAssembly) {
	dressVEngine(a)
	a.object.dressed[engineJournal] = &thing.Material{
		Name: "polished journal", Colour: maths.RGB(.57, .63, .67), Gloss: .48,
	}
	a.object.dressed[engineBearing] = &thing.Material{
		Name: "bronze bearing", Colour: maths.RGB(.69, .36, .12), Gloss: .39,
	}
	a.object.dressed[engineRing] = &thing.Material{
		Name: "piston ring", Colour: maths.RGB(.13, .16, .18), Gloss: .38,
	}
}

// drawCrank builds the standalone throw’s crank geometry.
func (one VEngineThrow) drawCrank(a *gadgetAssembly) {
	one.drawCheeks(a)
	for _, side := range []float64{-1, 1} {
		inner := side * one.cheekHalf
		outer := side * (one.cheekHalf + .34*one.bore)
		a.rod(maths.V(0, 0, inner), maths.V(0, 0, outer), throwMainRadius*one.bore, engineJournal)
	}
}

// drawCheeks places the paired cheeks beside the crank journals.
func (one VEngineThrow) drawCheeks(a *gadgetAssembly) {
	b := one.bore
	pin := maths.V(0, one.radius, 0)
	zOffset := func(at maths.Vec, z float64) maths.Vec { return at.Add(maths.ZAxis.Scale(z)) }
	a.rod(zOffset(pin, -one.cheekHalf), zOffset(pin, one.cheekHalf), throwPinRadius*b, engineJournal)
	for _, side := range []float64{-1, 1} {
		one.drawCheek(a, side)
	}
}

// drawCheek constructs one cheek at the requested side of the throw.
func (one VEngineThrow) drawCheek(a *gadgetAssembly, side float64) {
	b := one.bore
	cheek := side * (one.cheekHalf + .06*b)
	a.casing(gadgetAt(0, -.21*b, cheek), engineCrank, .31*b, one.radius+.34*b, .12*b, .035*b)
	a.witnessRing(maths.V(0, -.16*b, cheek), .07*b, .183*b, .059*b, engineCrank)
}

// drawRod builds the small and large bearings and rod shank.
func (one VEngineThrow) drawRod(a *gadgetAssembly) {
	b := one.bore
	big := maths.Vec{}
	small := maths.V(0, one.length, 0)
	a.witnessRing(big, .16*b, .216*b, one.seatHalf, engineRod)
	a.witnessRing(big, throwBigBore*b, .159*b, one.seatHalf, engineBearing)
	a.witnessRing(small, .094*b, .128*b, throwSmallHalf*b, engineRod)
	a.witnessRing(small, throwSmallBore*b, .093*b, throwSmallHalf*b, engineBearing)
	a.casing(gadgetAt(0, .175*b, 0), engineRod, .115*b, one.length-.284*b,
		min(.095*b, one.seatHalf*1.6), .023*b)
	for _, side := range []float64{-1, 1} {
		a.casing(gadgetAt(side*.051*b, .199*b, 0), gadgetHardware, .021*b, one.length-.326*b,
			min(.109*b, one.seatHalf*1.8), .009*b)
	}
}

// drawPiston constructs the piston and its wrist-pin geometry.
func (one VEngineThrow) drawPiston(a *gadgetAssembly) {
	b := one.bore
	crown := gadgetAt(0, throwWristDepth*b, 0)
	profile := [][2]float64{{0, -.142 * b}, {.449 * b, -.142 * b}, {.463 * b, -.115 * b}}
	for _, low := range []float64{-.102, -.071, -.036} {
		profile = append(profile, [2]float64{.463 * b, low * b}, [2]float64{.441 * b, low * b},
			[2]float64{.441 * b, (low + .016) * b}, [2]float64{.463 * b, (low + .016) * b})
		a.turned(crown, engineRing, [2]float64{.443 * b, (low + .002) * b}, [2]float64{.477 * b, (low + .002) * b},
			[2]float64{pistonRingRadius * b, (low + .014) * b}, [2]float64{.443 * b, (low + .014) * b})
	}
	profile = append(profile, [2]float64{.463 * b, -.012 * b}, [2]float64{.448 * b, 0}, [2]float64{0, 0})
	a.turned(crown, enginePiston, profile...)
	for _, side := range []float64{-1, 1} {
		z := side * throwBossOffset * b
		a.witnessRing(maths.V(0, 0, z), throwBossRadius*b, .131*b, throwBossHalf*b, gadgetCasting)
		a.casing(gadgetAt(0, .086*b, z), gadgetCasting, .21*b, .16*b, .15*b, .032*b)
	}
	a.rod(maths.V(0, 0, -throwWristHalf*b), maths.V(0, 0, throwWristHalf*b),
		throwWristRadius*b, engineJournal)
}

// drawFixture builds the display support under the rotating throw.
func (one VEngineThrow) drawFixture(a *gadgetAssembly) {
	b, y := one.bore, one.centre().Y
	a.casing(maths.Local(), gadgetBlack, .76*b, .095*b, 2*(one.cheekHalf+.40*b), .04*b)
	for _, side := range []float64{-1, 1} {
		z := side * (one.cheekHalf + .25*b)
		a.casing(gadgetAt(0, .07*b, z), gadgetCasting, .32*b, y-.20*b, .15*b, .04*b)
		a.witnessRing(maths.V(0, y, z), .121*b, .166*b, .058*b, engineBearing)
		a.witnessRing(maths.V(0, y, z), .167*b, .215*b, .066*b, gadgetCasting)
	}
}
