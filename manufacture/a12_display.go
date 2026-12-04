package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

const A12DisplayKind = "a12-oxcart"

type a12Display struct {
	afterburner bool
	cutaway     bool
}

// The station rings are authored from exterior photographs for a static
// display. The thin chine and inboard wing share one skin.
type chineRing struct {
	station, edge, shoulder, crown, belly float64
}

// made builds the aircraft display at the default detail.
func (row a12Display) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt assembles the aircraft and its installed engine displays at the requested detail.
func (row a12Display) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	finishes := gadgetFinishes()
	finishes[gadgetCasting].Colour = maths.RGB(.111, .127, .150)
	finishes[gadgetCasting].Gloss = .21
	finishes[gadgetFin].Colour = maths.RGB(.076, .091, .115)
	finishes[gadgetFin].Gloss = .19
	finishes[gadgetCover].Colour = maths.RGB(.046, .096, .144)
	finishes[gadgetCover].Gloss = .38
	finishes[gadgetCover].Texture = a12CanopyPaint{}
	finishes[gadgetHardware].Colour = maths.RGB(.16, .175, .190)
	finishes[gadgetHardware].Gloss = .32
	finishes[gadgetExhaust].Colour = maths.RGB(.19, .158, .145)
	display := gadgetAssembly{instrumentAssembly: instrumentAssembly{
		fine:   cut{around: int(spacecraftValue("sides-" + detail))},
		object: good{dressed: finishes},
	}}

	display.add(a12Chines([]chineRing{
		{-15.25, .055, .032, .026, .021},
		{-14.68, .34, .185, .12, .12},
		{-13.45, .76, .39, .217, .24},
		{-11.82, 1.09, .51, .34, .33},
		{-9.75, 1.29, .62, .43, .405},
		{-7.65, 1.58, .72, .474, .44},
		{-5.5, 2.09, .83, .495, .48},
		{-3.25, 2.90, .91, .49, .54},
		{-1.19, 3.94, .94, .47, .57},
		{1.32, 4.77, .94, .45, .565},
		{4.4, 5.17, .86, .41, .51},
		{8.94, 5.23, .75, .34, .40},
		{10.86, 5.20, .65, .29, .32},
		{11.11, .98, .62, .28, .30},
		{12.47, .70, .49, .24, .25},
		{13.62, .40, .31, .16, .17},
		{14.35, .058, .032, .032, .032},
	}), maths.Local(), gadgetCasting)
	display.add(a12Canopy(), maths.Local(), gadgetCover)
	display.rod(maths.V(0, 0, -15.49), maths.V(0, 0, -15.22), .013, gadgetHardware)

	for _, side := range []float64{-1, 1} {
		open := row.cutaway && side > 0
		a12Wing(&display, side, !open)
		a12Cowling(&display, side, j58Display, open)
		if open {
			a12DisplayMounts(&display, side, j58Display)
		}
		if row.afterburner {
			display.object.volumes = append(display.object.volumes,
				j58Display.displayFlame(a12EngineFrame(side), 1.3*side)...)
		}
	}

	engine := &instrumentAssembly{
		fine: display.fine, object: good{dressed: j58Display.dressedCopy()},
	}
	for _, side := range []float64{-1, 1} {
		// On the closed view only the visible nozzle is needed. The open
		// nacelle uses exactly the same placement and its full J58.
		build := j58Build{assembly: engine, place: a12EngineFrame(side)}
		if row.cutaway && side > 0 {
			j58Display.build(engine, build.place)
		} else {
			j58Display.nozzle(build)
			j58Display.afterburnerInside(build)
		}
	}
	if err := engine.shareRepeats(); err != nil {
		return good{}, err
	}
	if display.trouble != nil {
		return good{}, display.trouble
	}
	return gather(display.object, engine.object)
}

// Faceted window sides and a low roof blend into the top of the chine.
func a12Canopy() alfaLoft {
	sections := []flightSection{
		{-12.65, .326, .103, .056},
		{-11.94, .412, .310, .131},
		{-11.13, .565, .423, .248},
		{-10.74, .600, .456, .251},
		{-9.88, .604, .442, .233},
		{-9.15, .562, .387, .172},
		{-8.25, .470, .223, .082},
		{-7.7, .449, .071, .025},
	}
	var rings [][]maths.Vec
	for _, profile := range sections {
		z, w := profile.at, profile.halfWidth
		base := profile.height - profile.halfHeight
		top := profile.height + profile.halfHeight
		rings = append(rings, []maths.Vec{
			maths.V(-w, base, z), maths.V(-.53*w, top-.10*profile.halfHeight, z),
			maths.V(0, top, z), maths.V(.53*w, top-.10*profile.halfHeight, z),
			maths.V(w, base, z), maths.V(.51*w, base-.06, z),
			maths.V(-.51*w, base-.06, z),
		})
	}
	return alfaLoft{rings: rings}
}

type a12CanopyPaint struct{}

// At samples the canopy finish from the surface position.
func (a12CanopyPaint) At(point maths.Vec) maths.Light {
	width := math.Abs(point.X)
	if width > .11 && width < .415 &&
		(point.Z > -12.08 && point.Z < -11.34 && point.Y > .395 ||
			point.Z > -11.22 && point.Z < -9.84 && point.Y > .475) {
		return maths.RGB(.055, .112, .171)
	}
	return maths.RGB(.058, .068, .081)
}

// Width samples define a common top and bottom edge. The two surfaces
// approach the edge steeply enough that normals keep the chine crisp.
func a12Chines(sections []chineRing) alfaLoft {
	var rings [][]maths.Vec
	for _, section := range sections {
		z, edge, shoulder, top, low := section.station, section.edge, section.shoulder, section.crown, section.belly
		gap := edge - shoulder
		rings = append(rings, []maths.Vec{
			maths.V(0, top, z),
			maths.V(.45*shoulder, .96*top, z),
			maths.V(.83*shoulder, .80*top, z),
			maths.V(shoulder, .55*top, z),
			maths.V(shoulder+.30*gap, .29*top, z),
			maths.V(shoulder+.72*gap, .10*top, z),
			maths.V(edge, 0, z),
			maths.V(shoulder+.72*gap, -.09*low, z),
			maths.V(shoulder+.30*gap, -.29*low, z),
			maths.V(shoulder, -.57*low, z),
			maths.V(.72*shoulder, -.86*low, z),
			maths.V(0, -low, z),
			maths.V(-.72*shoulder, -.86*low, z),
			maths.V(-shoulder, -.57*low, z),
			maths.V(-shoulder-.30*gap, -.29*low, z),
			maths.V(-shoulder-.72*gap, -.09*low, z),
			maths.V(-edge, 0, z),
			maths.V(-shoulder-.72*gap, .10*top, z),
			maths.V(-shoulder-.30*gap, .29*top, z),
			maths.V(-shoulder, .55*top, z),
			maths.V(-.83*shoulder, .80*top, z),
			maths.V(-.45*shoulder, .96*top, z),
		})
	}
	return alfaLoft{rings: rings}
}

// a12Wing builds a wing or fin with the selected handedness.
func a12Wing(display *gadgetAssembly, side float64, fin bool) {
	display.add(flightWing(side,
		wingSection{4.18, .035, -1.48, 10.98, .29},
		wingSection{5.6, .06, .16, 10.92, .29},
		wingSection{7.38, .079, 2.48, 10.36, .21},
		wingSection{8.43, .104, 4.06, 9.75, .088},
		wingSection{8.57, .12, 4.72, 9.11, .048},
	), maths.Local(), gadgetFin)
	if !fin {
		return
	}
	display.add(flightTail(
		tailSection{side * 4.44, .91, 5.02, 12.25, .212},
		tailSection{side * 4.10, 1.85, 6.12, 12.18, .168},
		tailSection{side * 3.79, 2.73, 7.46, 11.94, .113},
		tailSection{side * 3.63, 3.19, 8.38, 11.64, .053},
	), maths.Local(), gadgetCasting)
}

const (
	a12NacelleX    = 4.44
	a12NacelleY    = .08
	a12EngineStart = 8.46
)

// Engine and outlet datums share the aft axis with the drawing. These
// mounts align the display assets in a common scene frame.
func a12EngineFrame(side float64) maths.Subspace {
	return a12Axial(side, a12EngineStart)
}

// a12Outlet sets the nacelle outlet frame from the engine length and side.
func a12Outlet(side float64, engine j58Sizes) maths.Subspace {
	return gadgetAt(0, engine.Length, 0).Within(a12EngineFrame(side))
}

// a12Axial places an axial nacelle section on the selected side.
func a12Axial(side, station float64) maths.Subspace {
	return maths.NewSubspace(maths.V(side*a12NacelleX, a12NacelleY, station),
		maths.Rotation(maths.XAxis, math.Pi/2), 1)
}

// a12Inlet assembles the visible inlet surfaces and internal intake parts.
func a12Inlet(display *gadgetAssembly, side float64) {
	at := a12Axial(side, -1.78)
	display.turned(at, gadgetHardware,
		[2]float64{0, -.93}, [2]float64{.12, -.60},
		[2]float64{.32, .06}, [2]float64{.455, .48},
		[2]float64{.49, .96}, [2]float64{.49, 1.79}, [2]float64{0, 1.79})
	display.turned(at, gadgetFin, j58Ring(.737, .79, -.05, .11)...)
	// A dark ring carries the spike visually and leaves its opening legible.
	display.turned(at, gadgetBlack, j58Ring(.25, .80, 1.45, 1.63)...)
}

// a12Cowling builds the nacelle shell with the requested cutaway opening.
func a12Cowling(display *gadgetAssembly, side float64, engine j58Sizes, open bool) {
	at := a12Axial(side, 0)
	a12Inlet(display, side)
	profile := [][2]float64{
		{.753, -1.82}, {.82, -1.35}, {.955, .07}, {1.015, 2.07},
		{1.008, 4.93}, {.978, 6.78},
	}
	if !open {
		profile = append(profile, [2]float64{.965, 7.83}, [2]float64{.872, 10.53},
			[2]float64{.738, 12.32}, [2]float64{.572, a12EngineStart + engine.Length - .1})
	}
	display.turned(at, gadgetCasting, j58Shell(profile, .048)...)
	if open {
		return
	}
	display.turned(at, gadgetExhaust,
		j58Ring(.56, .63, a12EngineStart+engine.Length-.36, a12EngineStart+engine.Length-.087)...)
	for _, station := range []float64{4.87, 7.84} {
		radius := 1.008
		if station > 7 {
			radius = .965
		}
		display.turned(at, gadgetFin, j58Ring(radius+.025, radius+.053, station, station+.031)...)
	}
}

// Visible supports in the open display terminate at the existing model's
// pins. They give the engine a readable connection to the airframe.
func a12DisplayMounts(display *gadgetAssembly, side float64, engine j58Sizes) {
	frame := a12EngineFrame(side)
	for _, pin := range engine.pins() {
		mount := frame.Out(pin)
		foot := maths.V(mount.X, -.29, mount.Z)
		display.rod(foot, mount, .055, gadgetExhaust)
	}
	for _, rail := range []float64{-.61, .61} {
		display.casing(gadgetAt(side*a12NacelleX+rail, -.38, 9.40),
			gadgetFin, .13, .10, 5.8, .04)
	}
}
