package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

const WS110DisplayKind = "ws110a-study"
const ws110WingSkin slot = gadgetTip + 1

type ws110Display struct{ afterburner bool }

type flightSection struct {
	at, height, halfWidth, halfHeight float64
}

// The 1955–56 outline is interpreted as an exterior display. Ring
// stations and proportions are authored for this scene.
func (row ws110Display) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt builds the selected aircraft display at the requested detail.
func (row ws110Display) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	finishes := gadgetFinishes()
	finishes[gadgetCasting].Colour = maths.RGB(.76, .78, .77)
	finishes[gadgetHardware].Colour = maths.RGB(.53, .57, .63)
	finishes[gadgetHardware].Gloss = .24
	finishes[gadgetCover].Colour = maths.RGB(.031, .070, .115)
	finishes[gadgetBlack].Colour = maths.RGB(.045, .047, .05)
	finishes[gadgetExhaust].Colour = maths.RGB(.18, .14, .13)
	finishes[gadgetTip].Colour = maths.RGB(.73, .24, .094)
	wing := *finishes[gadgetCasting]
	wing.Name = "panelled wing with painted insignia"
	wing.Texture = wingPaint(wing.Colour)
	finishes[ws110WingSkin] = &wing
	display := gadgetAssembly{instrumentAssembly: instrumentAssembly{
		fine:   cut{around: int(spacecraftValue("sides-" + detail))},
		object: good{dressed: finishes},
	}}
	display.add(flightBody(0, []flightSection{
		{-27, .08, .11, .09}, {-24, .20, .53, .24},
		{-16, .08, 1.28, .55}, {-9, 0, 1.65, .78},
		{2, -.08, 2.4, 1.01}, {11, -.17, 2.45, .70},
		{17, -.18, 1.45, .40},
	}), maths.Local(), gadgetCasting)
	display.add(flightBody(0, []flightSection{
		{-21.7, .51, .54, .15}, {-20.6, .66, .78, .25}, {-18.7, .74, .79, .28},
		{-16.8, .63, .58, .21}, {-15.6, .55, .18, .07},
	}), maths.Local(), gadgetCover)
	row.wings(&display)
	row.rear(&display)
	if display.trouble != nil {
		return good{}, display.trouble
	}
	return display.object, nil
}

// flightBody lofts the aircraft body from authored cross-section stations.
func flightBody(x float64, sections []flightSection) alfaLoft {
	var rings [][]maths.Vec
	for _, section := range sections {
		ring := make([]maths.Vec, 24)
		for i := range ring {
			angle := 2 * math.Pi * float64(i) / float64(len(ring))
			ring[i] = maths.V(x+section.halfWidth*math.Cos(angle),
				section.height+section.halfHeight*math.Sin(angle), section.at)
		}
		rings = append(rings, ring)
	}
	return alfaLoft{rings: rings}
}

type wingSection struct{ across, up, front, back, thickness float64 }

// flightWing uses closed sections with thin leading and trailing edges.
// Reversing the span mirrors a wing using the same section definitions.
func flightWing(side float64, sections ...wingSection) alfaLoft {
	var rings [][]maths.Vec
	for _, section := range sections {
		x, y, z := side*section.across, section.up, section.front
		chord, thick := section.back-z, section.thickness
		rings = append(rings, []maths.Vec{
			maths.V(x, y, z), maths.V(x, y+thick*.53, z+.12*chord),
			maths.V(x, y+thick*.67, z+.34*chord), maths.V(x, y+thick*.31, z+.76*chord),
			maths.V(x, y+.035*thick, section.back), maths.V(x, y-.035*thick, section.back),
			maths.V(x, y-thick*.31, z+.35*chord), maths.V(x, y-thick*.28, z+.12*chord),
		})
	}
	return alfaLoft{rings: rings}
}

type tailSection struct{ x, y, front, back, width float64 }

// flightTail lofts the aircraft tail from its authored section profiles.
func flightTail(sections ...tailSection) alfaLoft {
	var rings [][]maths.Vec
	for _, a := range sections {
		chord := a.back - a.front
		rings = append(rings, []maths.Vec{
			maths.V(a.x, a.y, a.front),
			maths.V(a.x+a.width, a.y, a.front+.24*chord),
			maths.V(a.x+.07*a.width, a.y, a.back),
			maths.V(a.x-.07*a.width, a.y, a.back),
			maths.V(a.x-a.width, a.y, a.front+.24*chord),
		})
	}
	return alfaLoft{rings: rings}
}

// wings places the airframe’s paired wings and associated geometry.
func (ws110Display) wings(display *gadgetAssembly) {
	for _, side := range []float64{-1, 1} {
		display.add(flightWing(side,
			wingSection{0, .27, -3.6, 15.8, .99},
			wingSection{8.6, .29, 1.4, 14.7, .71},
			wingSection{20.9, .37, 5.5, 15.8, .36},
			wingSection{23.4, .40, 6.2, 15.9, .28},
		), maths.Local(), ws110WingSkin)
		display.add(flightWing(side,
			wingSection{23.6, .46, 5.9, 15.3, .39},
			wingSection{27.1, .55, 7.8, 16.7, .28},
			wingSection{34.3, .78, 11.4, 16.6, .14},
		), maths.Local(), gadgetHardware)
		display.add(flightWing(side,
			wingSection{0, .13, -25.7, -18.2, .31},
			wingSection{6.4, .22, -23.1, -18.6, .15},
			wingSection{8.2, .26, -19.3, -18.5, .075},
		), maths.Local(), gadgetCasting)
		display.add(flightBody(side*23.6, []flightSection{
			{-1.3, .39, .08, .07}, {.7, .46, .44, .29},
			{5.9, .50, .98, .53}, {10.9, .49, 1.13, .53},
			{16.4, .44, .58, .31}, {21.6, .39, .10, .09},
		}), maths.Local(), gadgetCasting)
		display.add(flightTail(
			tailSection{side * 23.6, .70, 15.1, 21, .26},
			tailSection{side * 24.2, 2.8, 16.8, 21.2, .15},
			tailSection{side * 24.6, 4.4, 18.1, 21.1, .06},
		), maths.Local(), gadgetCasting)
		display.add(flightWing(side,
			wingSection{23.6, .81, 17.1, 21.1, .18},
			wingSection{27.6, 1.08, 19.3, 21.3, .09},
		), maths.Local(), gadgetCasting)
		display.add(flightTail(
			tailSection{side * 3.6, .45, 5.9, 17.1, .55},
			tailSection{side * 3.96, 3.1, 9, 17.8, .35},
			tailSection{side * 4.35, 6.16, 12.4, 18.2, .14},
			tailSection{side * 4.43, 6.62, 13.2, 18.1, .07},
		), maths.Local(), gadgetCasting)
		display.add(flightTail(
			tailSection{side * 4.35, 6.17, 12.45, 18.18, .142},
			tailSection{side * 4.44, 6.63, 13.2, 18.1, .071},
		), maths.Local(), gadgetTip)
	}
}

// rear assembles the aircraft rear housing and exhaust fittings.
func (row ws110Display) rear(display *gadgetAssembly) {
	display.casing(gadgetAt(0, -1.30, 8.6), gadgetHardware, 9.45, 1.60, 16.9, .45)
	display.casing(gadgetAt(0, -.95, 17.15), gadgetBlack, 8.6, 1.82, .45, .13)
	for _, side := range []float64{-1, 1} {
		display.casing(gadgetAt(3.1*side, -1.32, 2.1), gadgetBlack, 2.85, .80, .3, .08)
	}
	for i := range 4 {
		x := (float64(i) - 1.5) * 1.95
		centre := maths.NewSubspace(maths.V(x, -.11, 17.1), maths.Rotation(maths.XAxis, math.Pi/2), 1)
		display.turned(centre, gadgetExhaust, j58Ring(.71, .89, 0, 1.12)...)
		display.turned(centre, gadgetFin, j58Ring(.64, .95, .80, 1.09)...)
		if row.afterburner {
			at := gadgetAt(0, 1.12, 0).Within(centre)
			display.object.volumes = append(display.object.volumes,
				displayExhaust(at, .67, .67, 12.5, float64(i)*1.7)...)
		}
	}
}
