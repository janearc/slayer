package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

const (
	rotaryAxisY     = .344
	rotaryPitch     = .124
	rotaryChamber   = .100
	rotaryEccentric = .018
	rotaryHousingR  = .147
	rotaryRotorR    = .128
	rotaryRotorBore = .049
)

// buildMazda13B builds the two-rotor Mazda display.
func buildMazda13B(a *engineModuleBuild) { buildMazdaRotary(a, 2) }

// buildMazda20B builds the three-rotor Mazda display.
func buildMazda20B(a *engineModuleBuild) { buildMazdaRotary(a, 3) }

// rotaryCavity samples the curved outline of the rotary housing cavity.
func rotaryCavity() []maths.Vec {
	return engineOutline(func(t float64) maths.Vec {
		return maths.V(rotaryHousingR*math.Cos(t)+rotaryEccentric*math.Cos(3*t),
			rotaryHousingR*math.Sin(t)+rotaryEccentric*math.Sin(3*t), 0)
	})
}

// rotaryRotor builds the rounded rotor outline and its axle opening.
func rotaryRotor(thickness float64) engineRingPlate {
	tip := func(index int) maths.Vec {
		angle := float64(index) * fullTurn / 3
		return maths.V(rotaryRotorR*math.Cos(angle), rotaryRotorR*math.Sin(angle), 0)
	}
	outside := make([]maths.Vec, 0, engineOutlinePoints)
	inside := make([]maths.Vec, 0, engineOutlinePoints)
	const perFlank = engineOutlinePoints / 3
	for side := range 3 {
		start, end := tip(side), tip((side+1)%3)
		bulge := start.Add(end).Unit().Scale(.022)
		for i := range perFlank {
			t := float64(i) / perFlank
			point := start.Scale(1 - t).Add(end.Scale(t)).Add(bulge.Scale(4 * t * (1 - t)))
			outside = append(outside, point)
			inside = append(inside, point.Unit().Scale(rotaryRotorBore))
		}
	}
	return engineRingPlate{outside, inside, thickness}
}

// Angles park the rotors around their corresponding eccentric journals.
// The dimensions and clearance belong to the display.
func rotaryPose(index, count int, station float64) maths.Subspace {
	angle := fullTurn * float64(index) / float64(3*count)
	sin, cos := math.Sincos(3 * angle)
	return maths.NewSubspace(maths.V(rotaryEccentric*cos, rotaryAxisY+rotaryEccentric*sin, station),
		maths.Rotation(maths.ZAxis, angle), 1)
}

// buildMazdaRotary places the specified number of rotary sections in a shared display.
func buildMazdaRotary(a *engineModuleBuild, count int) {
	first := -.5 * float64(count-1) * rotaryPitch
	last := -first
	front, rear := first-.5*rotaryChamber, last+.5*rotaryChamber
	span := rear - front
	a.tint(gadgetCasting, maths.RGB(.225, .246, .264))
	a.tint(gadgetCover, maths.RGB(.31, .345, .36))
	a.module("stand", "", maths.Local(), maths.V(0, -.27, -.12))
	a.roadStand(.59, .107, span+.21)
	a.module("sump", "", gadgetAt(0, .158, 0), maths.V(0, -.09, 0))
	a.casing(gadgetAt(0, .095, 0), gadgetBlack, .276, .100, span+.044, .030)

	a.module("rotor-stack", "", gadgetAt(0, rotaryAxisY, 0), maths.Vec{})
	outside := engineRoundedCase(.202, .157)
	housing := engineRingPlate{outside, rotaryCavity(), rotaryChamber}
	rotor := rotaryRotor(rotaryChamber - .016)
	iron := engineRingPlate{engineRoundedCase(.206, .16), engineCircle(.043), .020}
	for i := range count {
		suffix := fmt.Sprintf("%d", i+1)
		station := first + float64(i)*rotaryPitch
		gap := (float64(i) - float64(count-1)/2) * .37
		chamber := "chamber-" + suffix
		a.module(chamber, "rotor-stack", gadgetAt(0, rotaryAxisY, station), maths.V(0, 0, gap))
		a.module("housing-"+suffix, chamber, gadgetAt(0, rotaryAxisY, station), maths.Vec{})
		a.add(housing, gadgetAt(0, rotaryAxisY, station-.5*rotaryChamber), gadgetHardware)
		for _, y := range []float64{.305, .361} {
			a.rod(maths.V(.196, y, station), maths.V(.235, y, station), .011, gadgetFin)
			a.rod(maths.V(.235, y, station), maths.V(.250, y, station), .007, gadgetHardware)
		}
		pose := rotaryPose(i, count, station)
		a.module("rotor-"+suffix, chamber, pose, maths.V(.09, .335, 0))
		body := pose
		body.Origin.Z -= .5 * rotor.thickness
		a.add(rotor, body, gadgetExhaust)
		a.turned(engineAxial(pose.Origin), gadgetFin, j58Ring(rotaryRotorBore, .064, -.035, .035)...)

		if i < count-1 {
			at := station + .5*rotaryPitch
			a.module("intermediate-"+suffix, "rotor-stack", gadgetAt(0, rotaryAxisY, at),
				maths.V(0, 0, gap+.185))
			a.add(iron, gadgetAt(0, rotaryAxisY, at-.01), gadgetCasting)
		}
	}
	for _, side := range []float64{-1, 1} {
		station, label := front-.020, "front-plate"
		if side > 0 {
			station, label = rear, "rear-plate"
		}
		a.module(label, "rotor-stack", gadgetAt(0, rotaryAxisY, station),
			maths.V(0, 0, side*(.37*float64(count-1)/2+.32)))
		a.add(iron, gadgetAt(0, rotaryAxisY, station), gadgetFin)
		for _, x := range []float64{-.162, .162} {
			for _, y := range []float64{rotaryAxisY - .113, rotaryAxisY + .113} {
				a.turned(engineAxial(maths.V(x, y, station)), gadgetHardware,
					j58Ring(0, .011, -.005, .025)...)
			}
		}
	}

	a.module("eccentric-shaft", "", gadgetAt(0, rotaryAxisY, 0), maths.V(-.68, -.055, 0))
	a.axial(rotaryAxisY, gadgetHardware, j58Ring(0, .026, front-.077, rear+.058)...)
	for i := range count {
		station := first + float64(i)*rotaryPitch
		centre := rotaryPose(i, count, station).Origin
		a.turned(engineAxial(centre), gadgetHardware, j58Ring(0, .048, -.036, .036)...)
	}
	a.module("front-drive", "", gadgetAt(0, rotaryAxisY, front), maths.V(-.04, .04, -.58-.15*float64(count-2)))
	a.axial(rotaryAxisY, gadgetBlade, j58Ring(.026, .063, front-.082, front-.046)...)
	a.axial(rotaryAxisY, gadgetHardware, j58Ring(0, .031, front-.089, front-.080)...)
	a.module("flywheel", "", gadgetAt(0, rotaryAxisY, rear), maths.V(0, .045, .60+.15*float64(count-2)))
	a.axial(rotaryAxisY, gadgetHardware, j58Ring(.023, .118, rear+.026, rear+.052)...)
	a.axial(rotaryAxisY, gadgetFin, j58Ring(.110, .125, rear+.021, rear+.058)...)

	a.module("intake", "", gadgetAt(-.13, .53, 0), maths.V(-.34, .21, 0))
	a.casing(gadgetAt(-.105, .503, 0), gadgetCover, .235, .064, span+.073, .030)
	for c := range count {
		z := first + float64(c)*rotaryPitch
		a.rod(maths.V(-.192, .427, z), maths.V(-.225, .485, z), .024, gadgetHardware)
		a.rod(maths.V(-.225, .485, z), maths.V(-.188, .529, z), .024, gadgetHardware)
		a.displayElbow(maths.V(-.225, .485, z), .024, gadgetHardware)
	}
	a.rod(maths.V(-.107, .537, front-.026), maths.V(-.107, .537, front+.028), .047, gadgetFin)

	a.module("exhaust", "", gadgetAt(.205, .336, 0), maths.V(.24, -.034, 0))
	frontTurbo, rearTurbo := front+.046, rear-.046
	for j := range count {
		z := first + float64(j)*rotaryPitch
		elbow := maths.V(.239, .279, z)
		turboStation := frontTurbo
		if j > 0 {
			turboStation = rearTurbo
		}
		a.rod(maths.V(.192, .315, z), elbow, .020, gadgetExhaust)
		a.rod(elbow, maths.V(.264, .275, turboStation), .021, gadgetExhaust)
		a.displayElbow(elbow, .021, gadgetExhaust)
	}
	for index, station := range []float64{frontTurbo, rearTurbo} {
		at := maths.V(.282, .243, station)
		a.module(fmt.Sprintf("turbo-%d", index+1), "exhaust", engineAxial(at), maths.V(.14, 0, -.06+.12*float64(index)))
		a.displayTurbo(at, .064+.006*float64(index))
	}
}
