package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

const truckBright slot = 1500

// detailed builds the detailed truck, including the cab and optional mounted load.
func (row truck) detailed(from seed, style string, mounted bool) (good, error) {
	at, err := row.rigged()
	if err != nil {
		return good{}, err
	}
	if !from.made() {
		return good{}, errGood
	}
	paint := make(looks, len(row.dressed)+1)
	for name, finish := range row.dressed {
		paint[name] = finish
	}
	paint[truckBright] = plain("hub and latch metal", .51, .53, .56)
	build := &instrumentAssembly{fine: cut{around: 24}, object: good{dressed: paint}}
	at.wheelsWith(build, truckTyreWithBore)
	at.chassis(build)
	at.body(build)
	if !mounted {
		profile := shapedTruckCab(at, style)
		var shell func(*instrumentAssembly)
		if len(profile) > 0 {
			shell = func(b *instrumentAssembly) {
				b.add(profile, maths.Local(), truckPaint)
			}
		}
		at.cabinWith(build, shell)
		at.cabHardware(build, style, profile)
	}
	at.runningHardware(build)
	at.cargoHardware(build)
	made, err := build.finish(at.bounds())
	if err != nil {
		return good{}, fmt.Errorf("detailed truck: %w", err)
	}
	if err := build.shareComponents(); err != nil {
		return good{}, err
	}
	return *made, nil
}

// truckTyreWithBore builds a placed tyre with its central opening.
func truckTyreWithBore(b *instrumentAssembly, outer, z, radius, tread, side float64) {
	at := maths.NewSubspace(maths.V(outer-side*tread/2, radius, z),
		maths.Rotation(maths.YAxis, math.Pi/2), 1)
	b.add(mechanismSolid{Kind: "ring", Radius: radius, Bore: radius * .668, Length: tread}, at, truckRubber)
}

// cabHardware adds visible cab fittings and trim to the constructed loft.
func (at rig) cabHardware(b *instrumentAssembly, style string, cab truckCabLoft) {
	const frameWidth = .031
	width := 2*at.side - .05
	cabLength := at.face - at.behind
	tall := at.high - at.floor
	if at.row.spare {
		tall -= .15
	}
	glassBottom := at.floor + .55*tall
	for _, side := range []float64{-1, 1} {
		x := side * (at.side - .024)
		inner := side * (.465 * width)
		// Door seal, hinge leaves, handle, handrail and the cab steps.
		for _, z := range []float64{at.face - .14, at.behind + .18} {
			truckBox(b, x, at.floor+.13, z, .013, tall*.48, frameWidth, truckChassis)
		}
		truckBox(b, x, at.floor+.13, at.face-cabLength*.48, .013, frameWidth, cabLength*.8, truckChassis)
		truckBox(b, x, at.floor+.43*tall, at.behind+cabLength*.28, .015, .044, .147, truckBright)
		for height := range 3 {
			y := at.floor + .14 + float64(height)*tall*.19
			truckBox(b, x, y, at.face-.15, .015, .069, .053, truckBright)
		}
		for rung := range 3 {
			y := at.floor - float64(rung+1)*.135
			truckBox(b, side*(at.side-.07), y, at.face-.58, .128, .038, .31, truckBright)
		}
		for _, z := range []float64{at.face - .73, at.face - .43} {
			b.rod(maths.V(inner, at.floor-.41, z), maths.V(inner, at.floor+.05, z), .019, truckChassis)
		}
		b.rod(maths.V(x, glassBottom+.20*tall, at.face-.27), maths.V(inner, glassBottom+.35*tall, at.face-.065), .022, truckChassis)
		truckBox(b, x, glassBottom+.27*tall, at.face-.06, .016, .228, .11, truckChassis)
		truckBox(b, x-side*.008, glassBottom+.285*tall, at.face-.018, .014, .196, .021, truckGlass)
	}
	if len(cab) != 0 {
		drawTruckWindshield(b, cab[len(cab)-1], width, glassBottom, tall, style != "daf-xf")
	} else {
		for _, divider := range []float64{-1, 0, 1} {
			truckBox(b, divider*width*.451, glassBottom, at.face+.033, .023, tall*.384, .011, truckChassis)
		}
		for _, y := range []float64{glassBottom, glassBottom + .373*tall} {
			truckBox(b, 0, y, at.face+.034, .902*width, .027, .010, truckChassis)
		}
	}
	grilleBottom, grilleHeight, grilleWidth := at.floor+.16, .32, width*.57
	finish := truckChassis
	switch style {
	case "hemtt":
		grilleBottom, grilleHeight, grilleWidth, finish = at.floor+.09, .34, width*.55, truckGlass
	case "unimog":
		grilleBottom, grilleHeight, grilleWidth, finish = at.frame+.15, .39, width*.43, truckBright
	case "tatra":
		grilleBottom, grilleHeight, grilleWidth, finish = at.floor+.12, .34, width*.48, truckGlass
	case "kamaz":
		grilleBottom, grilleHeight, grilleWidth, finish = at.floor+.12, tall*.30, width*.61, truckGlass
	case "daf-xf":
		grilleBottom, grilleHeight, grilleWidth, finish = at.floor+.16, tall*.39, width*.77, truckBright
	case "scania-r":
		grilleBottom, grilleHeight, grilleWidth, finish = at.floor+.17, tall*.41, width*.78, truckBright
	}
	// A dark inset gives the slats a recessed radiator opening, instead of
	// drawing bright bars straight across the painted cab face.
	truckBox(b, 0, grilleBottom, at.front+.018, grilleWidth*.97,
		grilleHeight*.96, .012, truckChassis)
	if style == "unimog" || style == "tatra" {
		// The Unimog's tall slot grille and the Tatra's narrow upright
		// radiator are visually distinct from the highway trucks' wide bars.
		for i := range 5 {
			x := -grilleWidth*.35 + float64(i)*grilleWidth*.175
			truckBox(b, x, grilleBottom, at.front+.028, .017,
				grilleHeight*.82, .017, finish)
		}
	} else {
		slats := 7
		if style == "hemtt" {
			slats = 8
		}
		for i := range slats {
			y := grilleBottom + float64(i)*grilleHeight/float64(slats)
			truckBox(b, 0, y, at.front+.027, grilleWidth, .021, .019, finish)
		}
	}
	for _, side := range []float64{-1, 1} {
		truckBox(b, side*grilleWidth/2, grilleBottom, at.front+.025, .023, grilleHeight, .021, finish)
	}
	// Each make gets a small, legible grille treatment: a three-point star,
	// a centered shield or lettering bar, or the HEMTT's plain split grille.
	badgeY := grilleBottom + grilleHeight*.53
	switch style {
	case "unimog":
		centre := maths.V(0, badgeY, at.front+.033)
		for i := range 3 {
			angle := -math.Pi/2 + fullTurn*float64(i)/3
			end := maths.V(math.Cos(angle)*.052, badgeY+math.Sin(angle)*.052,
				at.front+.033)
			b.rod(centre, end, .005, truckBright)
		}
	case "scania-r":
		truckBox(b, 0, badgeY, at.front+.031, .12, .15, .012, truckBright)
		truckBox(b, 0, badgeY, at.front+.033, .045, .105, .008, truckChassis)
	case "daf-xf":
		truckBox(b, 0, badgeY, at.front+.031, .28, .055, .013, truckChassis)
		truckBox(b, 0, badgeY, at.front+.033, .21, .018, .008, truckBright)
	case "kamaz":
		truckBox(b, 0, badgeY, at.front+.031, .13, .095, .012, truckBright)
		b.rod(maths.V(-.034, badgeY-.023, at.front+.033),
			maths.V(.034, badgeY+.023, at.front+.033), .004, truckChassis)
	case "tatra":
		truckBox(b, 0, badgeY, at.front+.031, .075, .15, .012, truckBright)
	case "hemtt":
		truckBox(b, 0, grilleBottom+grilleHeight/2, at.front+.029,
			.018, grilleHeight*.9, .015, truckChassis)
	}
	// Heavy tactical and off-road cabs use low, separated rectangular
	// lamps; road tractors have taller corner lamp packs beside the grille.
	lampY, lampWidth, lampHeight := at.frame-.34, .19, .14
	if style == "unimog" {
		lampY, lampWidth, lampHeight = at.frame+.18, .17, .17
	} else if style == "tatra" {
		lampY, lampWidth, lampHeight = at.floor+.06, .19, .19
	} else if style == "scania-r" || style == "daf-xf" {
		lampY, lampWidth, lampHeight = at.floor+.31, .20, .47
	}
	for _, side := range []float64{-1, 1} {
		x := side * width * .35
		truckBox(b, x, lampY, at.front+.025, lampWidth, lampHeight,
			.027, truckLamp)
		if style == "scania-r" || style == "daf-xf" {
			truckBox(b, x, lampY, at.front+.033, lampWidth*.56,
				lampHeight*.42, .009, truckBright)
			truckBox(b, x, lampY+lampHeight*.34, at.front+.033,
				lampWidth*.56, lampHeight*.32, .009, truckLamp)
		} else {
			truckBox(b, x, lampY, at.front+.033, lampWidth*.58,
				lampHeight*.58, .009, truckBright)
			truckBox(b, x, lampY+lampHeight*.36, at.front+.033,
				lampWidth*.18, lampHeight*.20, .009, truckLamp)
		}
	}
}

// truckCabStation is one rounded cross-section in a longitudinal cab loft.
// topSetback leans the roof and upper windscreen edge back from the nose.
type truckCabStation struct {
	z, halfWidth, floor, roof, corner, topSetback float64
}

// depthAt returns the cab station’s longitudinal inset at the supplied height.
func (station truckCabStation) depthAt(height float64) float64 {
	return station.z - station.topSetback*(height-station.floor)/(station.roof-station.floor)
}

// truckCabLoft is a closed loft with clipped corners; later cab styles can
// reuse it without changing the truck's measured envelope.
type truckCabLoft []truckCabStation

// skin lofts the cab envelope through its authored stations.
func (cab truckCabLoft) skin(cut) surface {
	rings := make([][]maths.Vec, 0, len(cab))
	for _, station := range cab {
		corner := min(station.corner, min(station.halfWidth*.35,
			(station.roof-station.floor)*.35))
		w, low, high := station.halfWidth, station.floor, station.roof
		rings = append(rings, []maths.Vec{
			maths.V(-w+corner, low, station.depthAt(low)), maths.V(w-corner, low, station.depthAt(low)),
			maths.V(w, low+corner, station.depthAt(low+corner)), maths.V(w, high-corner, station.depthAt(high-corner)),
			maths.V(w-corner, high, station.depthAt(high)), maths.V(-w+corner, high, station.depthAt(high)),
			maths.V(-w, high-corner, station.depthAt(high-corner)), maths.V(-w, low+corner, station.depthAt(low+corner)),
		})
	}
	return outwardMechanismSkin(geometry.Loft[face](rings))
}

// truckCabPane is a thin, sloped glazed panel. The first ring is its visible
// face and the second is inset behind it, so the glass remains a closed mesh.
type truckCabPane struct {
	left, right, bottom, top, bottomZ, topZ, thickness float64
}

// skin builds the closed surface of an individual cab pane.
func (pane truckCabPane) skin(cut) surface {
	front := []maths.Vec{
		maths.V(pane.left, pane.bottom, pane.bottomZ),
		maths.V(pane.right, pane.bottom, pane.bottomZ),
		maths.V(pane.right, pane.top, pane.topZ),
		maths.V(pane.left, pane.top, pane.topZ),
	}
	back := make([]maths.Vec, len(front))
	for i, point := range front {
		back[i] = point.Sub(maths.V(0, 0, pane.thickness))
	}
	return outwardMechanismSkin(geometry.Loft[face]([][]maths.Vec{front, back}))
}

// These cab profiles share the same clipped corner construction with
// different roof lines and front rakes.
func shapedTruckCab(at rig, style string) truckCabLoft {
	width := at.side - .035
	end := at.front
	back := at.behind + .025
	switch style {
	case "daf-xf":
		return truckCabLoft{
			{back, width * .93, at.floor, at.high - .16, .22, 0},
			{back + .21, width, at.floor, at.high - .04, .24, 0},
			{end - .55, width, at.floor, at.high - .06, .24, .055},
			{end, width * .95, at.floor, at.high - .15, .22, .23},
		}
	case "scania-r":
		return truckCabLoft{
			{back, width * .96, at.floor, at.high - .10, .115, 0},
			{back + .15, width, at.floor, at.high - .045, .13, 0},
			{end - .38, width, at.floor, at.high - .045, .14, .025},
			{end, width * .98, at.floor, at.high - .085, .125, .10},
		}
	case "tatra":
		return truckCabLoft{
			{back, width * .94, at.floor, at.high - .10, .16, 0},
			{back + .18, width, at.floor, at.high - .035, .19, 0},
			{end - .42, width, at.floor, at.high - .035, .19, .025},
			{end, width - .035, at.floor, at.high - .09, .16, .18},
		}
	}
	return nil
}

// drawTruckWindshield fits the glass and surrounding hardware at the front cab station.
func drawTruckWindshield(b *instrumentAssembly, face truckCabStation, width, bottom, tall float64, split bool) {
	top := bottom + tall*.373
	bottomZ, topZ := face.depthAt(bottom)+.015, face.depthAt(top)+.015
	half := min(width*.43, face.halfWidth-face.corner*.65)
	panes := [][2]float64{{-half, half}}
	if split {
		panes = [][2]float64{{-half, -.035 * width}, {.035 * width, half}}
	}
	for _, pane := range panes {
		b.add(truckCabPane{pane[0], pane[1], bottom, top, bottomZ, topZ, .012}, maths.Local(), truckGlass)
	}
	left, right := -half-.015, half+.015
	bottomLeft := maths.V(left, bottom, bottomZ+.004)
	bottomRight := maths.V(right, bottom, bottomZ+.004)
	topLeft := maths.V(left, top, topZ+.004)
	topRight := maths.V(right, top, topZ+.004)
	b.rod(bottomLeft, bottomRight, .01, truckChassis)
	b.rod(topLeft, topRight, .01, truckChassis)
	b.rod(bottomLeft, topLeft, .01, truckChassis)
	b.rod(bottomRight, topRight, .01, truckChassis)
	if split {
		b.rod(maths.V(0, bottom, bottomZ+.006), maths.V(0, top, topZ+.006), .009, truckChassis)
	}
	// A pair of short wipers sits on the lower edge of the angled panes.
	for _, hand := range []float64{-1, 1} {
		b.rod(maths.V(0, bottom+.028, face.depthAt(bottom+.028)+.023),
			maths.V(hand*width*.32, bottom+.055, face.depthAt(bottom+.055)+.023), .006, truckBright)
	}
}

// runningHardware adds axle, suspension and drive components to the chassis.
func (at rig) runningHardware(b *instrumentAssembly) {
	for k, z := range at.axles {
		for _, side := range []float64{-1, 1} {
			outer := at.track/2 + at.tread/2
			// The axle remains inside the tyre. Put the dish, raised centre and
			// studs on the actual outboard sidewall so a front view reads as a
			// wheel rather than a black rubber disc.
			start := side * (outer - .055)
			axis := maths.V(side*.028, 0, 0)
			b.rodAlong(maths.V(start, at.radius, z), axis, at.radius*.22, truckChassis)
			rimFace := min(outer, at.side-.007)
			rimStart := outer - .012
			b.rodAlong(maths.V(side*rimStart, at.radius, z),
				maths.V(side*(rimFace-rimStart), 0, 0), at.radius*.68, truckBright)
			capFace := rimFace + .005
			capStart := rimFace - .006
			b.rodAlong(maths.V(side*capStart, at.radius, z),
				maths.V(side*(capFace-capStart), 0, 0), at.radius*.31, truckChassis)
			for i := range 10 {
				s, c := math.Sincos(fullTurn * float64(i) / 10)
				point := maths.V(side*(rimFace-.001), at.radius+s*at.radius*.53,
					z+c*at.radius*.53)
				b.rodAlong(point, maths.V(side*.004, 0, 0),
					at.radius*.033, truckBright)
			}
			// Hangers, axle straps, a damper body and its sliding rod.
			x := side * min(.48, at.track/2-at.tread*.75)
			top := max(at.radius+.16, at.frame-.18)
			for _, end := range []float64{-.22, .22} {
				truckBox(b, x, top-.08, z+end, .154, .14, .104, truckBright)
				truckBox(b, x, top-.115, z+end, .079, .135, .047, truckChassis)
				b.rod(maths.V(x, top-.05, z+end), maths.V(x, at.radius+.033, z+end*.44), .031, truckChassis)
			}
			b.rod(maths.V(x, at.radius+.054, z), maths.V(x, top, z+.145), .041, truckBright)
			b.rod(maths.V(x, at.radius+.054, z), maths.V(x, (at.radius+top)/2, z+.068), .079, truckChassis)
			for _, end := range []float64{-.12, .12} {
				truckBox(b, x, top-.09, z+end, .19, .065, .042, truckChassis)
			}
			if k > 0 {
				b.rod(maths.V(x, at.frame-.20, at.axles[k-1]-.09), maths.V(x, at.frame-.20, z+.09), .025, truckChassis)
			}
		}
		truckBox(b, 0, at.frame-.12, z, min(1.04, at.track*.61), .07, .19, truckBright)
	}
}

// cargoHardware places the hardware that supports the cargo body and its rear fittings.
func (at rig) cargoHardware(b *instrumentAssembly) {
	tail, start := -at.half+.08, at.behind-.32
	if at.row.spare {
		start -= 2*at.radius + .18
	}
	for _, side := range []float64{-1, 1} {
		anchor := side * (at.side - .064)
		if at.row.carries.tractor {
			// Side cabinets and rear-mudguard supports leave the fifth wheel clear.
			start = at.behind + .02
			long := start - tail
			truckBox(b, anchor-side*.055, at.frame+.055, (tail+start)/2,
				.12, .15, long, truckChassis)
			for _, z := range []float64{tail + long*.20, tail + long*.76} {
				b.rod(maths.V(side*.45, at.frame-.20, z),
					maths.V(anchor-side*.055, at.frame+.067, z), .029, truckChassis)
			}
			for i := range 8 {
				z := tail + (start-tail)*(float64(i)+.5)/8
				for row := range 4 {
					y := at.frame + .060 + float64(row)*.036
					truckBox(b, anchor, y, z, .035, .024, .084, truckBright)
				}
			}
		} else {
			sides := inScene(at.row.carries.sides)
			for i := range 8 {
				z := tail + (start-tail)*(float64(i)+.5)/8
				truckBox(b, anchor, at.frame+.123, z, .046, sides*.91, .12, truckBright)
				for _, p := range [][2]float64{{.20, -.038}, {.20, .038}, {.76, -.038}, {.76, .038}} {
					truckBox(b, anchor+side*.024, at.frame+.123+sides*p[0], z+p[1], .013, .028, .032, truckChassis)
				}
			}
		}
		for i := range 4 {
			truckBox(b, side*(at.side-.20), at.frame-.28+.052*float64(i), -at.half+.027, .153, .027, .032, truckLamp)
		}
	}
}
