package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// buildShvetsov assembles the Shvetsov radial display around its authored centreline.
func buildShvetsov(a *engineModuleBuild) {
	const axisHeight = .77 // picked for the engine's display rails
	a.tint(gadgetCasting, maths.RGB(.31, .39, .42))
	a.module("stand", "", maths.Local(), maths.V(0, -.51, .36))
	a.feet(.65, .19, .74)
	a.casing(gadgetAt(0, .12, .09), gadgetBlack, .34, .45, .46, .05)
	a.module("crankcase", "", gadgetAt(0, axisHeight, 0), maths.Vec{})
	a.axial(axisHeight, gadgetCasting, [2]float64{0, -.40}, [2]float64{.18, -.40},
		[2]float64{.27, -.31}, [2]float64{.30, -.21}, [2]float64{.30, .29},
		[2]float64{.22, .42}, [2]float64{0, .42})
	a.module("front-drive", "", gadgetAt(0, axisHeight, -.39), maths.V(0, 0, -.88))
	a.axial(axisHeight, gadgetHardware, [2]float64{0, -.52}, [2]float64{.075, -.52},
		[2]float64{.075, -.43}, [2]float64{.112, -.405}, [2]float64{.112, -.392},
		[2]float64{0, -.392})
	a.use("crankcase")
	for bolt := range 12 {
		turn := fullTurn * float64(bolt) / 12
		x := .207 * math.Sin(turn)
		y := axisHeight + .207*math.Cos(turn)
		a.rod(maths.V(x, y, -.363), maths.V(x, y, -.389), .015, gadgetHardware)
	}

	// The 18 cylinders form two staggered, nine-cylinder rows. Fin pitch,
	// pushrod positions and each display profile are chosen by eye.
	const cylinders = 9
	for row, station := range []float64{-.146, .166} {
		name := []string{"front", "rear"}[row]
		rowName := name + "-row"
		a.module(rowName, "", gadgetAt(0, axisHeight, station), maths.V(0, .10*float64(row), -.43+.89*float64(row)))
		for cylinder := range cylinders {
			turn := fullTurn * (float64(cylinder) + float64(row)/2) / cylinders
			frame := maths.NewSubspace(maths.V(0, axisHeight, station),
				maths.Rotation(maths.ZAxis, turn), 1)
			mount := frame
			mount.Origin = frame.Out(maths.V(0, .246, 0))
			a.module(fmt.Sprintf("%s-cylinder-%d", name, cylinder+1), rowName, mount, maths.Vec{})
			a.radialCylinder(frame)
		}
	}
}

// radialCylinder builds one radial cylinder with its stepped surface profile.
func (a *gadgetAssembly) radialCylinder(frame maths.Subspace) {
	profile := [][2]float64{{0, .246}, {.089, .246}, {.089, .306}}
	for fin := range 10 {
		up := .31 + float64(fin)*.029
		radius := .117
		if fin >= 6 {
			radius = .131
		}
		profile = append(profile, [2]float64{.089, up}, [2]float64{radius, up},
			[2]float64{radius, up + .009}, [2]float64{.089, up + .009})
	}
	profile = append(profile, [2]float64{.089, .60}, [2]float64{0, .60})
	a.turned(frame, gadgetFin, profile...)
	head := frame
	head.Origin = frame.Out(maths.V(0, .582, 0))
	a.casing(head, gadgetCasting, .235, .145, .242, .039)
	for _, side := range []float64{-1, 1} {
		a.rod(frame.Out(maths.V(side*.067, .23, -.13)),
			frame.Out(maths.V(side*.082, .65, -.10)), .016, gadgetHardware)
	}
	a.rod(frame.Out(maths.V(.094, .585, .062)),
		frame.Out(maths.V(.151, .55, .12)), .040, gadgetExhaust)
}

// buildKuznetsov assembles the Kuznetsov display and its support geometry.
func buildKuznetsov(a *engineModuleBuild) {
	const axisHeight = 2.835 // display clearance under the stationary blade tips
	a.tint(gadgetCover, maths.RGB(.25, .34, .35))
	a.tint(gadgetCasting, maths.RGB(.45, .47, .47))
	a.module("stand", "", maths.Local(), maths.V(0, -.48, .85))
	a.feet(1.36, .23, 3.45)
	for _, station := range []float64{-1.05, 1.37} {
		a.casing(gadgetAt(0, .15, station), gadgetBlack, .84, 2.05, .35, .08)
	}
	a.module("power-section", "", gadgetAt(0, axisHeight, -.98), maths.Vec{})
	a.axial(axisHeight, gadgetCasting, [2]float64{0, -1.68}, [2]float64{.40, -1.68},
		[2]float64{.57, -1.36}, [2]float64{.65, -.99}, [2]float64{.62, .04},
		[2]float64{.54, .24}, [2]float64{.48, 1.28}, [2]float64{.50, 1.70},
		[2]float64{.42, 2.25}, [2]float64{0, 2.25})
	a.module("front-casing-band", "power-section", gadgetAt(0, axisHeight, -.98), maths.V(0, 1.48, 0))
	a.axial(axisHeight, gadgetCover, [2]float64{.56, -.98}, [2]float64{.66, -.98},
		[2]float64{.657, -.42}, [2]float64{.59, -.34}, [2]float64{.56, -.34})
	a.module("exhaust", "", gadgetAt(0, axisHeight, 2.03), maths.V(0, .22, 1.14))
	a.axial(axisHeight, gadgetExhaust, [2]float64{.33, 1.98}, [2]float64{.46, 1.98},
		[2]float64{.434, 2.25}, [2]float64{.35, 2.57}, [2]float64{.28, 2.57})
	a.use("power-section")
	for _, station := range []float64{-.31, .20, .84, 1.63} {
		a.axial(axisHeight, gadgetHardware, [2]float64{.44, station},
			[2]float64{.638 - (station+.31)*.065, station},
			[2]float64{.638 - (station+.31)*.065, station + .045},
			[2]float64{.44, station + .045})
	}
	for _, side := range []float64{-1, 1} {
		a.module(engineBankSide(side)+"-accessories", "power-section", gadgetAt(side*.48, axisHeight-.16, .33), maths.V(side*1.08, -.41, 0))
		a.rod(maths.V(side*.49, axisHeight-.16, -.49), maths.V(side*.48, axisHeight-.16, 1.59), .048, gadgetBlack)
		a.casing(gadgetAt(side*.46, axisHeight-.36, .33), gadgetCover, .22, .27, .78, .043)
	}
	a.module("spinner", "", gadgetAt(0, axisHeight, -1.59), maths.V(0, .22, -3.56))
	a.axial(axisHeight, gadgetHardware, [2]float64{0, -2.73}, [2]float64{.17, -2.68},
		[2]float64{.32, -2.56}, [2]float64{.37, -2.37}, [2]float64{.37, -1.74},
		[2]float64{.40, -1.58}, [2]float64{0, -1.58})
	a.module("forward-propeller", "", gadgetAt(0, axisHeight, -2.38), maths.V(0, 0, -2.04))
	a.propeller(axisHeight, -2.38, 1, 12*maths.Degree)
	a.module("aft-propeller", "", gadgetAt(0, axisHeight, -1.89), maths.V(0, 0, -.85))
	a.propeller(axisHeight, -1.89, -1, 57*maths.Degree)
}

type gadgetBladeSection struct{ radius, chord, thick, sweep, rake float64 }

// Each fixed display propeller has four blades. The rear row mirrors the
// foil profiles and uses a different parked angle to show both rotors.
func (a *gadgetAssembly) propeller(height, station, hand, clock float64) {
	sections := []gadgetBladeSection{
		{.33, .24, .09, .00, 28}, {.59, .40, .075, .025, 24},
		{1.21, .50, .055, .085, 18}, {2.09, .45, .038, .19, 11},
		{2.59, .35, .030, .25, 8}, {2.78, .19, .020, .27, 7},
	}
	rings := make([][]maths.Vec, 0, len(sections))
	for _, section := range sections {
		pitch := section.rake * maths.Degree * hand
		sin, cos := math.Sincos(pitch)
		var ring []maths.Vec
		for _, corner := range [][2]float64{
			{-.5, 0}, {-.33, .42}, {-.08, .5}, {.30, .27},
			{.5, 0}, {.30, -.27}, {-.08, -.5}, {-.33, -.42},
		} {
			chord, thick := corner[0]*section.chord, corner[1]*section.thick
			round := chord*cos - thick*sin + hand*section.sweep
			// Walk the chord on the circumference so width and sweep
			// cannot put the blade tips beyond their shared radius.
			turn := round / section.radius
			ring = append(ring, maths.V(section.radius*math.Sin(turn),
				section.radius*math.Cos(turn), chord*sin+thick*cos))
		}
		rings = append(rings, ring)
	}
	dark := alfaLoft{rings: rings[:len(rings)-1]}
	tip := alfaLoft{rings: rings[len(rings)-2:]}
	for blade := range 4 {
		turn := clock + float64(blade)*math.Pi/2
		pose := maths.NewSubspace(maths.V(0, height, station), maths.Rotation(maths.ZAxis, turn), 1)
		a.add(dark, pose, gadgetBlade)
		a.add(tip, pose, gadgetTip)
	}
}
