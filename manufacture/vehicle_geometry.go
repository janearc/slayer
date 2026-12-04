package manufacture

import (
	"math"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

const (
	showcaseBody slot = iota
	showcaseAccent
	showcaseRubber
	showcaseMetal
	showcaseDark
	showcaseGlass
	showcaseHot
	showcaseBrass
	showcasePanelSeam
	showcaseTrimSeam
)

// vehicleFinishes maps material slots to finishes shared by the vehicle’s components.
func vehicleFinishes(paint, trim maths.Light) looks {
	return looks{
		showcaseBody:      {Name: "vehicle body", Colour: paint, Gloss: .38},
		showcaseAccent:    {Name: "vehicle trim", Colour: trim, Gloss: .37},
		showcaseRubber:    {Name: "tyre rubber", Colour: maths.RGB(.033, .037, .045), Gloss: .12},
		showcaseMetal:     {Name: "wheel and alloy fittings", Colour: maths.RGB(.63, .67, .73), Gloss: .51},
		showcaseDark:      {Name: "structure and grilles", Colour: maths.RGB(.062, .070, .082), Gloss: .2},
		showcaseGlass:     {Name: "smoked glazing", Colour: maths.RGB(.05, .135, .206), Gloss: .73},
		showcaseHot:       {Name: "exhaust metal", Colour: maths.RGB(.27, .16, .092), Gloss: .33},
		showcasePanelSeam: {Name: "vehicle panel seams", Colour: paint.Scale(.82), Gloss: .31},
		showcaseTrimSeam:  {Name: "vehicle trim seams", Colour: trim.Scale(.82), Gloss: .30},
		showcaseBrass:     {Name: "brass fittings", Colour: maths.RGB(.70, .45, .12), Gloss: .47},
	}
}

type showcaseBuild struct{ gadgetAssembly }

type bodyStation struct{ z, halfWidth, lower, upper float64 }

// body lofts circular samples scaled to the authored width and height of each body station.
func (b *showcaseBuild) body(role slot, around int, panels *vehiclePanels, profile ...bodyStation) {
	var rings [][]maths.Vec
	if around == 0 {
		around = 32
	}
	for _, s := range profile {
		ring := make([]maths.Vec, around)
		for i := range ring {
			sine, cosine := math.Sincos(fullTurn * float64(i) / float64(around))
			ring[i] = maths.V(s.halfWidth*cosine, (s.lower+s.upper)/2+sine*(s.upper-s.lower)/2, s.z)
		}
		rings = append(rings, ring)
	}
	b.panelLoft(role, rings, panels)
}

// cuboid places a box using its geometric centre instead of its base.
func (b *showcaseBuild) cuboid(role slot, centre, size maths.Vec) {
	b.add(boxShape(size.X, size.Y, size.Z),
		engineFrameAt(centre.Sub(maths.V(0, size.Y/2, 0))), role)
}

// cylindrical chooses a solid cylinder or open ring according to the requested bore.
func (b *showcaseBuild) cylindrical(role slot, pose maths.Subspace, radius, bore, length, sweep float64) {
	kind := "ring"
	if bore == 0 {
		kind = "cylinder"
	}
	b.add(mechanismSolid{Kind: kind, Radius: radius, Bore: bore, Length: length, SweepDeg: sweep}, pose, role)
}

// moving places a component under a local spin sampled at absolute scene time.
func (b *showcaseBuild) moving(at maths.Subspace, rate float64, draw func(*showcaseBuild)) {
	parts := &showcaseBuild{gadgetAssembly{instrumentAssembly{
		fine: b.fine, object: good{dressed: b.object.dressed},
	}}}
	draw(parts)
	if parts.trouble != nil {
		b.trouble = parts.trouble
		return
	}
	// Stage the moving geometry through the same absolute-time motion used
	// by the engine assemblies, keeping the host's placement outside it.
	parent := thing.PlaceMotion(assembly.Spin{Drive: assembly.Drive{Hertz: rate}, Ratio: 1}, at)
	for _, piece := range parts.object.parts {
		mesh, err := piece.shape.skin(piece.fine).shaded(nil)
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, thing.Thing{
			Shape: mesh, Material: parts.object.dressed[piece.of],
			Motion: thing.WithinMotion(thing.Still(piece.space), parent),
		})
	}
}

type foilStation struct{ span, height, nose, chord, thickness float64 }

// foil uses the shared rounded foil section for wings and tailplanes.
func (b *showcaseBuild) foil(role slot, hand float64, panels *vehiclePanels, rows ...foilStation) {
	var rings [][]maths.Vec
	for _, row := range rows {
		var ring []maths.Vec
		for _, point := range alfaFoil(row.chord, row.thickness, .08) {
			ring = append(ring, maths.V(hand*row.span, row.height+point[1], row.nose+point[0]))
		}
		rings = append(rings, ring)
	}
	b.panelLoft(role, rings, panels)
}

// wheel builds the tyre, rim, spokes and hub as one rotating assembly.
func (b *showcaseBuild) wheel(at maths.Vec, radius, width, rate float64, spokes int, period bool) {
	frame := maths.NewSubspace(at, maths.Rotation(maths.YAxis, math.Pi/2), 1)
	b.moving(frame, rate, func(rotor *showcaseBuild) {
		w, r := width/2, radius
		bore := r * .73
		rotor.axialAt(maths.Vec{}, showcaseRubber,
			[2]float64{bore, -w}, [2]float64{r * .94, -w}, [2]float64{r, -w * .66},
			[2]float64{r, w * .66}, [2]float64{r * .94, w}, [2]float64{bore, w})
		metal := showcaseMetal
		if period {
			metal = showcaseBody
		}
		rotor.cylindrical(metal, maths.Local(), bore*1.03, bore*.87, width*.91, 0)
		rotor.cylindrical(showcaseMetal, maths.Local(), r*.28, 0, width*1.02, 0)
		rotor.cylindrical(showcaseDark, maths.Local(), r*.52, 0, width*.29, 0)
		if !period {
			// A hub-mounted disc, hat and individual drive bobbins rotate
			// with the wheel. Period wheels use the enclosed drum above.
			face := engineFrameAt(maths.V(0, 0, -.56*w))
			rotor.cylindrical(showcaseMetal, face, r*.60, r*.39, width*.07, 0)
			rotor.cylindrical(showcaseDark, face, r*.40, r*.22, width*.11, 0)
			for i := range 8 {
				s, c := math.Sincos(fullTurn * float64(i) / 8)
				bobbin := engineFrameAt(maths.V(r*.395*c, r*.395*s, -.56*w))
				rotor.cylindrical(showcaseBrass, bobbin, r*.033, 0, width*.10, 0)
			}
		}
		for i := range spokes {
			s, c := math.Sincos(fullTurn * float64(i) / float64(spokes))
			rotor.rod(maths.V(c*r*.23, s*r*.23, -.22*w), maths.V(c*bore, s*bore, .48*w), r*.12/math.Sqrt(float64(spokes)), metal)
		}
		for side := -1; side <= 1; side += 2 {
			rotor.cylindrical(showcaseBrass, engineFrameAt(maths.V(0, 0, float64(side)*w*.93)), r*.17, 0, width*.15, 0)
		}
	})
}

// beam joins successive authored points with rods of the same radius.
func (b *showcaseBuild) beam(role slot, radius float64, points ...maths.Vec) {
	for i := 1; i < len(points); i++ {
		b.rod(points[i-1], points[i], radius, role)
	}
}

// draw adds the selected shape using the part’s resolved geometry and finish.
func (item vehiclePart) draw(b *showcaseBuild) {
	spec := item.spec
	x, y, z := spec.Size[0], spec.Size[1], spec.Size[2]
	switch spec.Shape {
	case "body":
		rows := make([]bodyStation, 0, len(spec.Sections))
		for _, section := range spec.Sections {
			rows = append(rows, bodyStation{section[0], section[1], section[2], section[3]})
		}
		b.body(item.finish, spec.Count, spec.Panels, rows...)
	case "tub":
		b.add(vehicleTub{sections: spec.Sections}, maths.Local(), item.finish)
	case "foil":
		rows := make([]foilStation, 0, len(spec.Sections))
		for _, section := range spec.Sections {
			rows = append(rows, foilStation{section[0], section[1], section[2], section[3], section[4]})
		}
		b.foil(item.finish, item.hand, spec.Panels, rows...)
	case "box":
		b.cuboid(item.finish, maths.Vec{}, vehicleVec(spec.Size))
	case "beam":
		points := make([]maths.Vec, 0, len(spec.Points))
		for _, point := range spec.Points {
			points = append(points, maths.V(point[0]*item.hand, point[1], point[2]))
		}
		b.beam(item.finish, spec.Radius, points...)
	case "wheel":
		b.wheel(maths.Vec{}, x, y, item.rate(.22/x), spec.Count, item.finish == showcaseBody)
	case "duct":
		b.duct(item.finish, x, y, z, spec.Count, item.rate(.63))
	case "duct-loft":
		loft := item.duct
		if item.hand < 0 {
			loft = loft.mirrored()
		}
		b.add(loft, maths.Local(), item.finish)
	case "rotor":
		b.rotor(item.finish, maths.Local(), x, y, z, spec.Count, item.rate(.37))
	}
}

// rate returns the authored spin rate when present, including explicit zero.
func (item vehiclePart) rate(defaultRate float64) float64 {
	if item.spec.Rate != nil {
		return *item.spec.Rate
	}
	return defaultRate
}

// rotor constructs a hub and tapered blades around its local +Z shaft.
func (b *showcaseBuild) rotor(role slot, at maths.Subspace,
	radius, chord, thickness float64, blades int, rate float64,
) {
	b.moving(at, rate, func(wheel *showcaseBuild) {
		root := math.Min(chord*.62, radius*.25)
		wheel.cylindrical(showcaseMetal, maths.Local(), root*1.12, 0, thickness*2.4, 0)
		for index := range blades {
			angle := fullTurn * float64(index) / float64(blades)
			clock := maths.Rotation(maths.ZAxis, angle)
			blade := mechanismSolid{Kind: "blade", Size: [3]float64{
				thickness, radius - root, chord,
			}, Taper: .71}
			orient := clock.Then(maths.Rotation(maths.YAxis, math.Pi/2))
			wheel.add(blade, maths.NewSubspace(clock.Out(maths.V(0, root, 0)), orient, 1), role)
		}
	})
}

// duct leaves a real inlet, with an optional independently driven visible face.
func (b *showcaseBuild) duct(role slot, radius, bore, length float64, blades int, rate float64) {
	lead, tail := -length/2, length/2
	lip := math.Min(length*.09, (radius-bore)*1.3)
	b.axialAt(maths.Vec{}, role,
		[2]float64{bore, lead}, [2]float64{radius * .96, lead},
		[2]float64{radius, lead + lip}, [2]float64{radius * .98, tail - lip},
		[2]float64{bore * .88, tail}, [2]float64{bore * .83, tail},
		[2]float64{bore * .83, tail - lip}, [2]float64{bore, lead})
	b.cylindrical(showcaseMetal, engineFrameAt(maths.V(0, 0, lead+lip*.35)), radius*.967, bore, lip*.76, 0)
	if blades > 0 {
		b.rotor(showcaseMetal, engineFrameAt(maths.V(0, 0, lead+lip*1.7)),
			bore*.94, bore*.18, math.Min(lip*.25, bore*.055), blades, rate)
	}
	b.cylindrical(showcaseDark, engineFrameAt(maths.V(0, 0, tail-lip*2)), bore*.83, 0, lip*.39, 0)
}

// vehicleTub lofts an open cockpit through U-shaped sections. The three
// quadrilateral cap panels close the wall thickness without sealing the cockpit.
type vehicleTub struct{ sections [][]float64 }

// skin lofts the cockpit walls and closes their ends while keeping the top open.
func (tub vehicleTub) skin(cut) surface {
	ring := func(s []float64) [8]maths.Vec {
		z, outer, low, top, inner, floor := s[0], s[1], s[2], s[3], s[4], s[5]
		return [8]maths.Vec{
			maths.V(-outer, low, z), maths.V(outer, low, z),
			maths.V(outer, top, z), maths.V(inner, top, z),
			maths.V(inner, floor, z), maths.V(-inner, floor, z),
			maths.V(-inner, top, z), maths.V(-outer, top, z),
		}
	}
	first := ring(tub.sections[0])
	prior := first
	var shell surface
	for _, section := range tub.sections[1:] {
		next := ring(section)
		for i := range prior {
			j := (i + 1) % len(prior)
			shell = geometry.Quad(shell, prior[i], prior[j], next[j], next[i])
		}
		prior = next
	}
	for _, panel := range [][4]int{{0, 1, 4, 5}, {1, 2, 3, 4}, {5, 6, 7, 0}} {
		a, b, c, d := panel[0], panel[1], panel[2], panel[3]
		shell = geometry.Quad(shell, first[d], first[c], first[b], first[a])
		shell = geometry.Quad(shell, prior[a], prior[b], prior[c], prior[d])
	}
	return outwardMechanismSkin(shell)
}
