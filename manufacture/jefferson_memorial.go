package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/texture"
)

const (
	jeffFloor       = 4.05
	jeffColumnTop   = jeffFloor + 12.519 // HABS sheet 12, stylobate to architrave
	jeffPortico     = 31.0896            // 102 feet over the principal cornice
	jeffOuterRadius = 25.146             // 165 foot diameter of the exterior base
	jeffDomeRadius  = 11.59
	jeffDomeRise    = 5.47
)

// dressJefferson sets the stone finishes and panel joints used on Jefferson Memorial components.
func dressJefferson(materials looks) {
	stone := func(role slot, name string, pale, dark maths.Light, grain, vein float64, panels [2]float64, joint float64) {
		material := plain(name, pale.R, pale.G, pale.B)
		material.Texture = texture.DimensionStone{Pale: pale, Dark: dark, Grain: grain,
			Vein: vein, Panel: panels, Joint: joint, Seed: 1939 + uint64(role)}
		materials[role] = material
	}
	stone(monumentStone, "Imperial Danby exterior marble", maths.RGB(.84, .821, .775),
		maths.RGB(.58, .55, .49), .023, .27, [2]float64{}, 0)
	stone(monumentCornice, "dressed Danby marble ashlar", maths.RGB(.855, .833, .784),
		maths.RGB(.57, .536, .471), .027, .23, [2]float64{1.93, .48}, .011)
	stone(monumentBase, "tooled grey granite", maths.RGB(.56, .554, .514),
		maths.RGB(.32, .308, .29), .031, 0, [2]float64{2.45, .76}, .012)
	stone(monumentInterior, "axed white Georgia marble", maths.RGB(.819, .793, .747),
		maths.RGB(.60, .578, .542), .021, .09, [2]float64{1.25, .64}, .009)
	stone(monumentFloor, "pink Tennessee marble paving", maths.RGB(.71, .577, .506),
		maths.RGB(.465, .347, .30), .023, .29, [2]float64{1.23, 1.23}, .013)
	stone(monumentLimestone, "Indiana limestone vault", maths.RGB(.765, .724, .644),
		maths.RGB(.56, .52, .45), .037, 0, [2]float64{1.9, .81}, .008)
	stone(monumentPedestal, "black Minnesota granite pedestal", maths.RGB(.093, .089, .081),
		maths.RGB(.037, .036, .033), .019, 0, [2]float64{}, 0)
	stone(monumentApron, "warm stone plaza paving", maths.RGB(.652, .569, .465),
		maths.RGB(.434, .374, .304), .030, .03, [2]float64{3.2, 2.3}, .017)
}

// jeffersonMemorial assembles the terraces, rotunda, chamber and approach of the memorial.
func jeffersonMemorial(b *gadgetAssembly) {
	// Radial terraces meet the north flights at the same paving datum.
	monumentDisc(b, -2.83, jeffOuterRadius+1.6, 1.61, monumentBase)
	for step := range 21 {
		y := -1.22 + float64(step)*(jeffFloor+1.22)/21
		r := jeffOuterRadius + 1.4 - float64(step)*.216
		monumentDisc(b, y, r, (jeffFloor+1.22)/21, monumentBase)
	}
	monumentDisc(b, jeffFloor, 22.48, .24, monumentCornice)
	monumentDisc(b, jeffFloor+.24, 17.40, .12, monumentFloor)
	for i := range 26 {
		// Leave the width of the portico opening on its north axis.
		angle := (33 + float64(i)*294/25) * maths.Degree
		ionicColumn(b, maths.V(21.45*math.Sin(angle), jeffFloor+.36, -21.45*math.Cos(angle)), jeffColumnTop, 1)
	}
	for quarter := range 4 {
		begin := (float64(quarter)*90 + 17) * maths.Degree
		b.add(jeffersonChamberWall{begin}, maths.Local(), monumentInterior)
		for _, x := range []float64{-2.0, 2.0} {
			for _, z := range []float64{-15.65, -12.64} {
				at := maths.Rotation(maths.YAxis, float64(quarter)*math.Pi/2).Out(maths.V(x, jeffFloor+.36, z))
				ionicColumn(b, at, jeffColumnTop, .71)
			}
		}
	}
	jeffersonRoof(b)
	northPortico(b)
	jeffersonBronze(b, jeffFloor+.36)
}

// monumentAnnulus adds a ring with the supplied inner and outer radii.
func monumentAnnulus(b *gadgetAssembly, y, inner, outer, height float64, role slot) {
	monumentRound(b, maths.V(0, y, 0), role, [2]float64{inner, 0},
		[2]float64{outer, 0}, [2]float64{outer, height}, [2]float64{inner, height}, [2]float64{inner, 0})
}

// jeffersonRoof constructs the dome, attic and parapet courses around the rotunda.
func jeffersonRoof(b *gadgetAssembly) {
	// HABS sheet 12 dimensions fix the attic and both rotunda parapets.
	for _, course := range []struct{ up, out, height float64 }{
		{0, 22.80, .27}, {.27, 22.67, .35}, {.62, 22.65, 1.24}, {1.86, 22.82, .23},
		{2.09, 23.33, .29}, {2.38, 23.54, .37}, {2.75, 22.60, 1.25}, {4, 22.7, .232},
		{4.232, 16.62, 2.68}, {6.912, 16.82, .34}, {7.252, 16.97, .333},
		{7.585, 14.21, 1.43}, {9.015, 14.64, .31},
		{9.325, 13.92, .50}, {9.825, 13.41, .53}, {10.355, 12.85, .52},
		{10.875, 12.21, .57},
	} {
		monumentAnnulus(b, jeffColumnTop+course.up, 14.67-course.up*.35, course.out, course.height, monumentCornice)
	}
	const spring = jeffColumnTop + 11.719
	monumentAnnulus(b, jeffColumnTop+11.445, 10.6, jeffDomeRadius+.12, .275, monumentCornice)
	monumentAnnulus(b, jeffColumnTop-.02, 14.56, 15.65, 3.39, monumentInterior)
	const segments = 32
	outer := make([][2]float64, 0, segments+4)
	sphere := (jeffDomeRadius*jeffDomeRadius + jeffDomeRise*jeffDomeRise) / (2 * jeffDomeRise)
	for i := range segments + 1 {
		r := jeffDomeRadius * math.Sin(float64(i)*math.Pi/(2*segments))
		y := spring + jeffDomeRise - sphere + math.Sqrt(sphere*sphere-r*r)
		outer = append(outer, [2]float64{r, y})
	}
	outer = closeVault(outer, -.31)
	b.add(jeffersonCap{turnedProfile{outer}, spring + jeffDomeRise - sphere}, maths.Local(), monumentStone)
	// The chamber ceiling is a separate inward vault. Its coffer rims sit
	// slightly into its lower courses, leaving the upper cap plain.
	const inside, insideSpring, insideRise = 14.59, jeffColumnTop + 3.33, 12.59
	inner := make([][2]float64, 0, segments+4)
	for i := range segments + 1 {
		a := float64(i) * math.Pi / (2 * segments)
		inner = append(inner, [2]float64{inside * math.Sin(a), insideSpring + insideRise*math.Cos(a)})
	}
	inner = closeVault(inner, .22)
	b.add(alfaTurned{turnedProfile{inner}}, maths.Local(), monumentLimestone)
	b.add(jeffersonCoffers{inside, insideSpring, insideRise}, maths.Local(), monumentLimestone)
}

// closeVault closes a roof section by returning along its offset inner profile.
func closeVault(surface [][2]float64, thickness float64) [][2]float64 {
	for i := len(surface) - 1; i >= 0; i-- {
		ring := surface[i]
		surface = append(surface, [2]float64{ring[0], ring[1] + thickness})
	}
	return surface
}

type jeffersonCap struct {
	turnedProfile
	centre float64
}

// skin builds the turned roof shell with outward winding.
func (cap jeffersonCap) skin(fine cut) surface {
	return outwardMechanismSkin(cap.turnedProfile.skin(fine))
}

// normals reduces shading seams across the turned cap while retaining horizontal edges.
func (cap jeffersonCap) normals(skin surface) [][3]maths.Vec {
	normals := aroundAxis(skin)
	for i, triangle := range skin {
		if triangle.normal().Y <= 0 {
			continue
		}
		for j, point := range triangle {
			normals[i][j] = point.Sub(maths.V(0, cap.centre, 0)).Unit()
		}
	}
	return normals
}

type jeffersonCoffers struct{ radius, spring, rise float64 }

// skin builds the recessed panels of the coffered chamber ceiling.
func (roof jeffersonCoffers) skin(cut) surface {
	place := func(a, az, depth float64) maths.Vec {
		r := (roof.radius - depth) * math.Sin(a)
		return maths.V(r*math.Cos(az), roof.spring+(roof.rise-depth)*math.Cos(a), r*math.Sin(az))
	}
	var panels surface
	const bays = 32
	const width = fullTurn / bays
	for row := range 6 {
		bottom := .79 + float64(row)*.127
		top := bottom + .115
		for col := range bays {
			start := float64(col)*width + .006
			end := start + width - .012
			outline := [4][2]float64{{top, start}, {top, end}, {bottom, end}, {bottom, start}}
			var outer, inner [4]maths.Vec
			for j, point := range outline {
				outer[j] = place(point[0], point[1], -.038)
				inner[j] = place(.81*point[0]+.19*(top+bottom)/2, .81*point[1]+.19*(start+end)/2, .145)
			}
			up := maths.V(0, .079, 0)
			var rim surface
			for j := range outer {
				k := (j + 1) % 4
				a, b, c, d := outer[j], outer[k], inner[k], inner[j]
				rim = geometry.Quad(rim, a, b, c, d)
				rim = geometry.Quad(rim, a.Add(up), d.Add(up), c.Add(up), b.Add(up))
				rim = geometry.Quad(rim, a, a.Add(up), b.Add(up), b)
				rim = geometry.Quad(rim, d, c, c.Add(up), d.Add(up))
			}
			panels = append(panels, outwardMechanismSkin(rim)...)
		}
	}
	return panels
}

// ionicColumn places a column shaft, base and Ionic capital between two elevations.
func ionicColumn(b *gadgetAssembly, at maths.Vec, top, mass float64) {
	h := top - at.Y
	monumentRound(b, at, monumentStone, [2]float64{0, 0}, [2]float64{.98 * mass, 0},
		[2]float64{.98 * mass, .12}, [2]float64{.94 * mass, .24}, [2]float64{.82 * mass, .28},
		[2]float64{.81 * mass, .38}, [2]float64{.88 * mass, .44}, [2]float64{.81 * mass, .58},
		[2]float64{.802 * mass, .71}, [2]float64{.800 * mass, 3.17}, [2]float64{.744 * mass, 8.22},
		[2]float64{.666 * mass, h - .92}, [2]float64{.711 * mass, h - .80},
		[2]float64{.811 * mass, h - .53}, [2]float64{.861 * mass, h - .26},
		[2]float64{0, h - .19})
	b.box(1.89*mass, .20, 1.69*mass, at.Add(maths.V(-.945*mass, h-.20, -.845*mass)), monumentCornice)
	for _, hand := range []float64{-1, 1} {
		for _, face := range []float64{-1, 1} {
			centre := at.Add(maths.V(hand*.718*mass, h-.48, face*.677*mass))
			b.turned(maths.NewSubspace(centre, maths.Rotation(maths.XAxis, face*math.Pi/2), mass), monumentStone,
				[2]float64{0, -.15}, [2]float64{.30, -.15}, [2]float64{.31, .06},
				[2]float64{.268, .108}, [2]float64{.212, .091}, [2]float64{.174, .125}, [2]float64{.08, .151}, [2]float64{0, .151})
		}
	}
}

// northPortico builds the north entrance, its foundations and the connected stair flights.
func northPortico(b *gadgetAssembly) {
	// These footings extend below the falling UTM ground at each side.
	const foundation = -3.46
	landing := func(wide, north, south, level float64, role slot) {
		b.box(wide, level-foundation, south-north, maths.V(-wide/2, foundation, north), role)
	}
	landing(69, -82.6, -64.8, -2.58, monumentApron)
	graniteStairs(b, 62, 7, -64.8, -60.1, -2.58, -1.15, foundation)
	landing(63, -60.1, -51.2, -1.15, monumentApron)
	graniteStairs(b, 60, 15, -51.2, -39.7, -1.15, 1.91, foundation)
	landing(56, -39.7, -36.6, 1.91, monumentBase)
	graniteStairs(b, 38.8, 13, -36.6, -27.95, 1.91, jeffFloor+.34, foundation)
	landing(31.9, -29.8, -13.3, jeffFloor+.36, monumentCornice)
	for _, hand := range []float64{-1, 1} {
		for i := range 3 {
			width, up, north := 3.8-float64(i)*.55, 1.80+float64(i)*1.16, -50.04+float64(i)*7.34
			b.box(width, up-foundation, 7.7, maths.V(hand*28.5-width/2, foundation, north), monumentBase)
			b.box(width+.33, .19, 7.66, maths.V(hand*28.5-(width+.33)/2, up, north), monumentCornice)
		}
		archSide(b, hand*9.55, -22.4)
	}
	for i := range 8 {
		ionicColumn(b, maths.V((float64(i)-3.5)*3.89, jeffFloor+.36, -28.08), jeffColumnTop, 1)
	}
	for _, x := range []float64{-13.615, -5.75, 5.75, 13.615} {
		ionicColumn(b, maths.V(x, jeffFloor+.36, -24.38), jeffColumnTop, 1)
	}
	for i, course := range []struct{ width, thickness, z float64 }{
		{30.12, .31, -29.31}, {30.43, .34, -29.48}, {30.59, 1.21, -29.62},
		{30.86, .16, -29.79}, {jeffPortico, .24, -29.95}, {jeffPortico + .34, .29, -30.15},
	} {
		y := jeffColumnTop + []float64{0, .31, .65, 1.86, 2.02, 2.26}[i]
		b.box(course.width, course.thickness, 16.4, maths.V(-course.width/2, y, course.z), monumentCornice)
	}
	const base = jeffColumnTop + 2.55
	const rise = 3.65
	const half = jeffPortico / 2
	rake := func(z float64) []maths.Vec {
		return []maths.Vec{maths.V(-half, base, z), maths.V(half, base, z), maths.V(0, base+rise, z)}
	}
	b.add(alfaLoft{[][]maths.Vec{rake(-29.57), rake(-13.6)}}, maths.Local(), monumentCornice)
	for i := range 148 {
		x := -half + (float64(i)+.46)*jeffPortico/148
		b.box(.117, .125, .112, maths.V(x, base-.29, -30.17), monumentStone)
		y := base + rise*(1-math.Abs(x)/half) - .23
		b.box(.092, .122, .096, maths.V(x, y, -29.79), monumentStone)
	}
	for _, hand := range []float64{-1, 1} {
		const run = half + .27
		angle := -hand * math.Atan(rise/run)
		frame := maths.NewSubspace(maths.V(hand*run*.5, base+rise*.5, -29.80), maths.Rotation(maths.ZAxis, angle), 1)
		b.boxAt(math.Hypot(run, rise)+.20, .34, .44, maths.V(-math.Hypot(run, rise)/2, -.07, -.26), frame, monumentCornice)
	}
	b.add(jeffersonPediment{}, maths.NewSubspace(maths.V(0, base+.19, -29.584), maths.Identity, 1), monumentStone)
}

// graniteStairs adds one continuous granite flight between the given levels.
func graniteStairs(b *gadgetAssembly, width float64, steps int, north, south, low, high, foot float64) {
	b.add(graniteFlight{width, steps, north, south, low, high, foot}, maths.Local(), monumentBase)
}

type graniteFlight struct {
	width                         float64
	steps                         int
	north, south, low, high, foot float64
}

// skin makes the stepped treads, risers and closed sides of the stair flight.
func (flight graniteFlight) skin(cut) surface {
	const left, right = -1, 1
	x := func(hand int) float64 { return float64(hand) * flight.width / 2 }
	tread := (flight.south - flight.north) / float64(flight.steps)
	rise := (flight.high - flight.low) / float64(flight.steps)
	at := func(hand int, y, z float64) maths.Vec { return maths.V(x(hand), y, z) }
	z, y := flight.north, flight.foot
	var steps surface
	for row := range flight.steps {
		h, end := flight.low+float64(row+1)*rise, flight.north+float64(row+1)*tread
		steps = geometry.Quad(steps, at(left, h, z), at(left, h, end), at(right, h, end), at(right, h, z))
		steps = geometry.Quad(steps, at(left, y, z), at(left, h, z), at(right, h, z), at(right, y, z))
		steps = geometry.Quad(steps, at(left, flight.foot, z), at(right, flight.foot, z), at(right, flight.foot, end), at(left, flight.foot, end))
		for _, hand := range []int{left, right} {
			sideA, sideB := at(hand, flight.foot, z), at(hand, flight.foot, end)
			sideC, sideD := at(hand, h, end), at(hand, y, z)
			cap := at(hand, h, z)
			if hand == left {
				steps = geometry.Quad(steps, sideA, sideB, sideC, sideD)
				steps = geometry.Quad(steps, sideD, sideC, cap, cap)
			} else {
				steps = geometry.Quad(steps, sideA, sideD, sideC, sideB)
				steps = geometry.Quad(steps, sideD, cap, sideC, sideC)
			}
		}
		z, y = end, h
	}
	steps = geometry.Quad(steps, at(left, flight.foot, z), at(right, flight.foot, z), at(right, y, z), at(left, y, z))
	return outwardMechanismSkin(steps)
}

type jeffersonChamberWall struct{ begin float64 }

// skin closes the annular chamber wall with individually modelled panels.
func (wall jeffersonChamberWall) skin(cut) surface {
	const panels, inner, outer = 31, 14.64, 15.92
	corner := func(i int, r, y float64) maths.Vec {
		a := wall.begin + 56*maths.Degree*float64(i)/panels
		return maths.V(r*math.Sin(a), y, -r*math.Cos(a))
	}
	var solid surface
	for i := range panels {
		a, b, c, d := corner(i, inner, jeffFloor+.36), corner(i, outer, jeffFloor+.36),
			corner(i, outer, jeffColumnTop), corner(i, inner, jeffColumnTop)
		e, f, g, h := corner(i+1, inner, jeffFloor+.36), corner(i+1, outer, jeffFloor+.36),
			corner(i+1, outer, jeffColumnTop), corner(i+1, inner, jeffColumnTop)
		solid = geometry.Quad(solid, a, b, f, e)
		solid = geometry.Quad(solid, b, c, g, f)
		solid = geometry.Quad(solid, c, d, h, g)
		solid = geometry.Quad(solid, d, a, e, h)
		if i == 0 {
			solid = geometry.Quad(solid, a, d, c, b)
		}
		if i == panels-1 {
			solid = geometry.Quad(solid, e, f, g, h)
		}
	}
	return outwardMechanismSkin(solid)
}

// normals keeps the wall’s panel edges creased.
func (jeffersonChamberWall) normals(skin surface) [][3]maths.Vec { return geometry.Creased(skin) }

// archSide places the relief arch and side masonry against the chamber wall.
func archSide(b *gadgetAssembly, x, z float64) {
	const wide, spring, radius = 7.75, 10.4, 2.10
	floor := jeffFloor + .36
	pier := wide/2 - radius
	for _, side := range []float64{-1, 1} {
		b.box(pier, jeffColumnTop-floor, 4.84, maths.V(x+side*(radius+pier/2)-pier/2, floor, z), monumentInterior)
	}
	b.add(jeffersonArch{x, z, spring, radius}, maths.Local(), monumentInterior)
	// The original north bays are blind recesses with a carved stone back.
	b.box(2*radius-.012, jeffColumnTop-floor, .61, maths.V(x-radius+.006, floor, z+1.03), monumentInterior)
	b.box(2*radius, .42, 1.03, maths.V(x-radius, floor, z+.015), monumentCornice)
}

type jeffersonArch struct{ x, z, spring, radius float64 }

// skin sweeps the arch opening through its wall thickness.
func (arch jeffersonArch) skin(cut) surface {
	const sections = 44
	corner := func(i int, depth float64, top bool) maths.Vec {
		u := -arch.radius + 2*arch.radius*float64(i)/sections
		y := arch.spring + math.Sqrt(max(0, arch.radius*arch.radius-u*u))
		if top {
			y = jeffColumnTop
		}
		return maths.V(arch.x+u, y, arch.z+depth)
	}
	var archStone surface
	for i := range sections {
		a, b, c, d := corner(i, 0, false), corner(i+1, 0, false), corner(i+1, 0, true), corner(i, 0, true)
		e, f, g, h := corner(i, 4.84, false), corner(i+1, 4.84, false), corner(i+1, 4.84, true), corner(i, 4.84, true)
		archStone = geometry.Quad(archStone, a, d, c, b)
		archStone = geometry.Quad(archStone, e, f, g, h)
		archStone = geometry.Quad(archStone, a, b, f, e)
		archStone = geometry.Quad(archStone, d, h, g, c)
		if i == 0 {
			archStone = geometry.Quad(archStone, a, e, h, d)
		}
		if i == sections-1 {
			archStone = geometry.Quad(archStone, b, c, g, f)
		}
	}
	return outwardMechanismSkin(archStone)
}

type jeffersonPediment struct{}

// normals keeps the pediment relief facets distinct.
func (jeffersonPediment) normals(skin surface) [][3]maths.Vec { return geometry.Creased(skin) }

// skin samples the authored depth field over the triangular pediment.
func (jeffersonPediment) skin(cut) surface {
	const across, up = 164, 58
	const width, height = 6.36, 2.52
	point := func(i, j int) maths.Vec {
		x := width * (float64(i)/across - .5)
		y := height * float64(j) / up
		return maths.V(x, y, -pedimentDepth(x, y)-.009)
	}
	back := func(v maths.Vec) maths.Vec { return maths.V(v.X, v.Y, .07) }
	var stone surface
	for i := range across {
		for j := range up {
			a, b, c, d := point(i, j), point(i+1, j), point(i+1, j+1), point(i, j+1)
			stone = geometry.Quad(stone, a, d, c, b)
			stone = geometry.Quad(stone, back(a), back(b), back(c), back(d))
			if i == 0 {
				stone = geometry.Quad(stone, a, back(a), back(d), d)
			}
			if i == across-1 {
				stone = geometry.Quad(stone, b, c, back(c), back(b))
			}
			if j == 0 {
				stone = geometry.Quad(stone, a, b, back(b), back(a))
			}
			if j == up-1 {
				stone = geometry.Quad(stone, d, back(d), back(c), c)
			}
		}
	}
	return outwardMechanismSkin(stone)
}

// pedimentDepth combines the sculpted figures and ground into a relief depth.
func pedimentDepth(x, y float64) float64 {
	form := func(cx, cy, rx, ry float64) float64 {
		u, v := (x-cx)/rx, (y-cy)/ry
		return math.Exp(-u*u - v*v)
	}
	fold := func(x0, y0, x1, y1, r float64) float64 {
		dx, dy := x1-x0, y1-y0
		t := min(1, max(0, ((x-x0)*dx+(y-y0)*dy)/(dx*dx+dy*dy)))
		q := math.Hypot(x-x0-t*dx, y-y0-t*dy) / r
		return math.Exp(-q * q)
	}
	// The convex table apron reads as one form below the seated figures.
	table := maths.Smooth(.37, .44, y) * (1 - maths.Smooth(.95, 1.02, y)) * (1 - maths.Smooth(.98, 1.33, math.Abs(x)))
	depth := .20*table + .11*fold(-1.21, 1.04, 1.21, 1.04, .066)
	for i, centre := range []float64{-2.36, -1.43, 0, 1.42, 2.31} {
		high := []float64{1.41, 1.60, 2.00, 1.61, 1.44}[i]
		hand := math.Copysign(1, centre)
		depth += .17*form(centre, high, .154, .195) + .056*form(centre-.05*hand, high+.045, .143, .117)
		depth += .173 * form(centre+.04*hand, high-.47, .263, .452)
		depth += .14 * fold(centre+.17*hand, high-.36, centre-.29*hand, 1.04, .106)
		if i == 0 || i == 4 {
			depth += .12 * fold(centre+.08*hand, .82, centre-.24*hand, .49, .148)
			depth += .118 * fold(centre-.25*hand, .49, centre-.33*hand, .12, .102)
			depth += .09 * fold(centre-.34*hand, .13, centre-.59*hand, .14, .087)
		}
	}
	return depth
}
