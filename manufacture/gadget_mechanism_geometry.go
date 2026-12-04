package manufacture

import (
	"fmt"
	"math"
	"time"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/texture"
	"github.com/janearc/slayer/scene/thing"
)

// validate is why a solid cannot be made: an unknown finish, a field its
// kind does not take, or sizes its kind cannot have; or nothing.
func (solid mechanismSolid) validate() error {
	_, known := mechanismFinishes[solid.Finish]
	if _, wooden := oaks[solid.Finish]; !known && !wooden {
		return fmt.Errorf("unknown finish %q", solid.Finish)
	}
	if err := solid.drawnRefusal(); err != nil {
		return err
	}
	positive := func(v float64) bool { return v >= .00001 && v <= 1000 }
	if solid.Kind != "gear" && (solid.Teeth != 0 || solid.Rim != 0) {
		return fmt.Errorf("tooth count and rim require a gear")
	}
	if solid.Kind != "helix" && (solid.Wire != 0 || solid.Turns != 0) {
		return fmt.Errorf("wire and turns require a helix")
	}
	if solid.Kind != "rotary-housing" && (solid.Eccentric != 0 || solid.Wall != 0) {
		return fmt.Errorf("eccentricity and wall require a rotary housing")
	}
	switch solid.Kind {
	case "rotary-housing", "rotary-rotor":
		if positive(solid.Radius) && positive(solid.Length) && solid.Taper == 0 && solid.Size == [3]float64{} &&
			(solid.Kind == "rotary-rotor" && solid.SweepDeg == 0 && positive(solid.Bore) && solid.Bore < solid.Radius/2 ||
				solid.Kind == "rotary-housing" && solid.Bore == 0 && positive(solid.Eccentric) && positive(solid.Wall) &&
					solid.Radius > 3*solid.Eccentric && (solid.SweepDeg == 0 || solid.SweepDeg >= 1 && solid.SweepDeg <= 359)) {
			return nil
		}
	case "gear":
		if solid.validGear() {
			return nil
		}
	case "helix":
		if positive(solid.Radius) && positive(solid.Wire) && positive(solid.Length) && solid.Wire < solid.Radius &&
			solid.Turns >= .25 && solid.Turns <= 80 && solid.Length/solid.Turns > 2*solid.Wire &&
			solid.Size == [3]float64{} && solid.Bore == 0 && solid.Taper == 0 && solid.SweepDeg == 0 {
			return nil
		}
	case "box", "blade":
		if positive(solid.Size[0]) && positive(solid.Size[1]) && positive(solid.Size[2]) &&
			solid.Radius == 0 && solid.Bore == 0 && solid.Length == 0 && solid.SweepDeg == 0 {
			if solid.Kind == "box" && solid.Taper == 0 || solid.Kind == "blade" && solid.Taper >= .1 && solid.Taper <= 1 {
				return nil
			}
		}
	case "cylinder", "ring", "dome":
		if positive(solid.Radius) && positive(solid.Length) && solid.Size == [3]float64{} && solid.Taper == 0 {
			if solid.Kind == "cylinder" && solid.Bore == 0 && solid.SweepDeg == 0 ||
				(solid.Kind == "ring" || solid.Kind == "dome") && positive(solid.Bore) && solid.Bore < solid.Radius-.00001 &&
					(solid.SweepDeg == 0 || solid.Kind == "ring" && solid.SweepDeg >= 1 && solid.SweepDeg <= 359) {
				return nil
			}
		}
	case "bulb":
		if solid.validBulb() {
			return nil
		}
	case "turned", "tube":
		if solid.validDrawn() {
			return nil
		}
	}
	return fmt.Errorf("invalid %q dimensions", solid.Kind)
}

// skin is the solid's surface in its own space, cut so finely.
func (solid mechanismSolid) skin(fine cut) surface {
	switch solid.Kind {
	case "rotary-rotor":
		return solid.rotaryRotor(fine)
	case "rotary-housing":
		return solid.rotaryHousing(fine)
	case "gear":
		return solid.gear(fine)
	case "helix":
		return solid.helix()
	case "box":
		x, y, z := solid.Size[0], solid.Size[1], solid.Size[2]
		return boxShape(x, y, z).skin(fine).placed(gadgetAt(0, -y/2, 0))
	case "blade":
		// The blade spans local +Y. Two closed foil sections allow taper
		// without introducing a separate constructor for a fan or prop.
		thick, span, chord := solid.Size[0], solid.Size[1], solid.Size[2]
		profile := [][2]float64{{0, -.5}, {.40, -.34}, {.5, -.10}, {.28, .28}, {0, .5}, {-.28, .28}, {-.5, -.10}, {-.40, -.34}}
		rings := make([][]maths.Vec, 2)
		for _, pt := range profile {
			rings[0] = append(rings[0], maths.V(pt[0]*thick, 0, pt[1]*chord))
			rings[1] = append(rings[1], maths.V(pt[0]*thick*solid.Taper, span, pt[1]*chord*solid.Taper))
		}
		return outwardMechanismSkin(geometry.Loft[face](rings))
	case "cylinder":
		r, z := solid.Radius, solid.Length/2
		profile := [][2]float64{{0, -z}, {r, -z}, {r, z}, {0, z}}
		return (roundProfile{turnedProfile{points: profile}}).skin(fine).
			placed(maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, math.Pi/2), 1))
	case "dome":
		return solid.dome(fine)
	case "bulb":
		return solid.bulb(fine)
	case "turned":
		return solid.turned(fine)
	case "tube":
		return solid.tube(fine)
	default:
		return solid.ring(fine)
	}
}

// dome revolves inner and outer elliptical meridians into a closed shell.
// Its axis is local Z, as for the other round mechanism solids.
func (solid mechanismSolid) dome(fine cut) surface {
	const levels = 24
	profile := make([][2]float64, 0, 2*(levels+1))
	for i := 0; i <= levels; i++ {
		angle := math.Pi * float64(i) / (2 * levels)
		radius := solid.Radius * math.Cos(angle)
		if i == levels {
			radius = 0
		}
		profile = append(profile, [2]float64{radius, solid.Length * math.Sin(angle)})
	}
	innerHeight := solid.Length * solid.Bore / solid.Radius
	for i := levels; i >= 0; i-- {
		angle := math.Pi * float64(i) / (2 * levels)
		radius := solid.Bore * math.Cos(angle)
		if i == levels {
			radius = 0
		}
		profile = append(profile, [2]float64{radius, innerHeight * math.Sin(angle)})
	}
	fine.around = max(fine.around, 32)
	skin := (roundProfile{turnedProfile{points: profile}}).skin(fine)
	return outwardMechanismSkin(skin.placed(maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, math.Pi/2), 1)))
}

// ring builds a closed annular prism. A full ring shares its seam vertices;
// a cutaway sector has two independently closed radial ends.
func (solid mechanismSolid) ring(fine cut) surface {
	var skin surface
	count, sweep := fine.around, fullTurn
	cutaway := solid.SweepDeg != 0
	if cutaway {
		sweep = solid.SweepDeg * maths.Degree
	}
	if count < 12 {
		count = 12
	}
	corners := func(i int) [4]maths.Vec {
		if !cutaway && i == count {
			i = 0
		}
		angle := sweep * float64(i) / float64(count)
		sin, cos := math.Sincos(angle)
		outer := maths.V(solid.Radius*cos, solid.Radius*sin, -solid.Length/2)
		inner := maths.V(solid.Bore*cos, solid.Bore*sin, -solid.Length/2)
		deep := maths.V(0, 0, solid.Length)
		return [4]maths.Vec{outer, inner, inner.Add(deep), outer.Add(deep)}
	}
	for i := range count {
		p, q := corners(i), corners(i+1)
		for j := range p {
			next := (j + 1) % len(p)
			skin = geometry.Quad(skin, p[j], q[j], q[next], p[next])
		}
	}
	if cutaway {
		a, b := corners(0), corners(count)
		skin = geometry.Quad(skin, a[0], a[1], a[2], a[3])
		skin = geometry.Quad(skin, b[3], b[2], b[1], b[0])
	}
	return outwardMechanismSkin(skin)
}

// outwardMechanismSkin is a closed skin with its faces turned to face out.
func outwardMechanismSkin(skin surface) surface {
	if geometry.Volume(skin) < 0 {
		for i := range skin {
			skin[i][1], skin[i][2] = skin[i][2], skin[i][1]
		}
	}
	return skin
}

// mechanismBoxCorners is a box's eight corners.
func mechanismBoxCorners(box maths.Box) [8]maths.Vec {
	var corners [8]maths.Vec
	for i := range corners {
		c := box.Min
		if i&1 != 0 {
			c.X = box.Max.X
		}
		if i&2 != 0 {
			c.Y = box.Max.Y
		}
		if i&4 != 0 {
			c.Z = box.Max.Z
		}
		corners[i] = c
	}
	return corners
}

// swept is the box a part fills through all its motion, in the
// assembly's space: its solid's box, widened by each joint above it.
func (part mechanismPart) swept() maths.Box {
	solid := part.solid
	radius := maths.V(solid.Radius, solid.Radius, solid.Length/2)
	switch solid.Kind {
	case "box", "blade":
		radius = mechanismVec(solid.Size).Scale(.5)
	case "gear":
		r := solid.gearOuter()
		radius.X, radius.Y = r, r
	case "helix":
		radius = radius.Add(maths.V(solid.Wire, solid.Wire, solid.Wire))
	case "rotary-housing":
		radial := solid.Eccentric + solid.Wall
		radius = radius.Add(maths.V(radial, radial, 0))
	}
	box := maths.NewBox(radius.Scale(-1), radius)
	if solid.Kind == "turned" || solid.Kind == "tube" {
		box = solid.drawnBounds()
	}
	if solid.Kind == "blade" {
		box.Min.Y = 0
		box.Max.Y *= 2
	}
	if solid.Kind == "dome" || solid.Kind == "bulb" {
		box.Min.Z = 0
		box.Max.Z = solid.Length
	}
	for i := len(part.frames) - 1; i >= 0; i-- {
		placement := part.frames[i]
		switch joint := placement.joint.(type) {
		case assembly.Spin:
			// A local +Z spin preserves the axial interval.
			x := max(math.Abs(box.Min.X), math.Abs(box.Max.X))
			y := max(math.Abs(box.Min.Y), math.Abs(box.Max.Y))
			radius := math.Hypot(x, y)
			box = maths.NewBox(maths.V(-radius, -radius, box.Min.Z),
				maths.V(radius, radius, box.Max.Z))
		case assembly.Pulse:
			box.Min.Z += min(joint.TravelM, 0)
			box.Max.Z += max(joint.TravelM, 0)
		case assembly.SliderCrank, assembly.RadialLinkage:
			var radius float64
			for _, corner := range mechanismBoxCorners(box) {
				radius = max(radius, corner.Len())
			}
			radius += placement.travel
			high := maths.V(radius, radius, radius)
			box = maths.NewBox(high.Scale(-1), high)
		}
		box = transformed(box, placement.trans)
	}
	return box
}

// extent is the box the view's parts sweep, whatever the seed.
func (view mechanismView) extent(seed) (maths.Box, error) { return view.bounds, nil }

// made is the view made quick.
func (view mechanismView) made(from seed) (good, error) { return view.madeAt(from, "quick") }

// madeAt is the view made at a detail: a thing for each part in its
// finish, sharing meshes and materials, and the lights of its lamps.
func (view mechanismView) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	fine := cut{around: int(spacecraftValue("sides-" + detail))}
	finishes := gadgetFinishes()
	finishes[mechanismCopper] = &thing.Material{Name: "copper winding", Colour: maths.RGB(.62, .245, .109), Gloss: .46}
	if err := dressCopper(finishes); err != nil {
		return good{}, fmt.Errorf("%s: %w", view.name, err)
	}
	if err := dressGlass(finishes); err != nil {
		return good{}, fmt.Errorf("%s: %w", view.name, err)
	}
	dressPaper(finishes)
	finishes[mechanismBoard] = &thing.Material{Name: "circuit board solder mask", Colour: maths.RGB(.065, .30, .235), Gloss: .29}
	finishes[mechanismCeramic] = &thing.Material{Name: "ceramic insulator", Colour: maths.RGB(.76, .76, .70), Gloss: .32}
	finishes[mechanismConcrete] = &thing.Material{Name: "weathered concrete", Texture: texture.DimensionStone{Pale: maths.RGB(.69, .68, .63), Dark: maths.RGB(.38, .38, .35), Grain: .15, Seed: 27}, Gloss: .03}
	finishes[mechanismAsphalt] = &thing.Material{Name: "asphalt", Texture: texture.DimensionStone{Pale: maths.RGB(.18, .18, .17), Dark: maths.RGB(.07, .075, .075), Grain: .035, Seed: 31}, Gloss: .02}
	finishes[mechanismSand] = &thing.Material{Name: "dry sand", Texture: texture.DimensionStone{Pale: maths.RGB(.64, .54, .38), Dark: maths.RGB(.37, .31, .21), Grain: .06, Seed: 39}, Gloss: .01}
	finishes[mechanismSea] = &thing.Material{Name: "sea colour proxy", Colour: maths.RGB(.035, .19, .20), Gloss: .25}
	// A dark, granular shop finish. Exposed edges and bearing patches
	// take a separate bright steel finish in the assembly.
	finishes[mechanismOxideSteel] = &thing.Material{
		Name: "oxide-darkened steel", Source: "authored shop finish, linear RGB and grain scale picked by eye",
		Colour: maths.RGB(.082, .075, .067),
		Texture: texture.DimensionStone{
			Pale: maths.RGB(.083, .080, .075), Dark: maths.RGB(.106, .047, .024),
			Grain: .012, Seed: 417,
		},
		Gloss: .12, Bumps: .21,
	}
	prototypes := map[string]shape.Shape{}
	glasses := map[lampGlassKey]*thing.Material{}
	made := good{extent: &view.bounds, native: make([]thing.Thing, 0, len(view.parts))}
	for index, part := range view.parts {
		key := part.solid.key()
		mesh := prototypes[key]
		if mesh == nil {
			skin := part.solid.skin(fine)
			formed, err := skin.shaded(geometry.Creased(skin))
			if err != nil {
				return good{}, fmt.Errorf("%s/%s: %w", view.name, part.path, err)
			}
			mesh = formed
			prototypes[key] = mesh
		}
		worn := finishes[mechanismFinishes[part.solid.Finish]]
		if grown, wooden := oaks[part.solid.Finish]; wooden {
			// each board its own: its tone and its runs of years
			worn = grown.board(from, index).sawn(part.solid)
		}
		if part.lamp != nil {
			var err error
			made, worn, err = part.lighting(made, glasses)
			if err != nil {
				return good{}, fmt.Errorf("%s/%s: %w", view.name, part.path, err)
			}
		}
		made.native = append(made.native, thing.Thing{Shape: mesh, Material: worn, Motion: part.motion})
	}
	return made, nil
}

// PoseAt yields the same leaf poses used by the normal staging path.
func (view mechanismView) PoseAt(t time.Duration) (assembly.SolvedPose, error) {
	solved := assembly.SolvedPose{Time: t, Parts: make([]assembly.PosedPart, 0, len(view.parts))}
	for _, part := range view.parts {
		solved.Parts = append(solved.Parts, assembly.PosedPart{MeshID: part.path, Pose: part.motion.At(t)})
	}
	return solved, nil
}

// MountsAndBounds is the view's mounting frames where they stand at the
// start of an interval, and the box its parts sweep.
func (view mechanismView) MountsAndBounds(t0, t1 time.Duration) (assembly.MountAndBounds, error) {
	if t0 > t1 {
		return assembly.MountAndBounds{}, fmt.Errorf("reversed assembly interval")
	}
	mounts := make(map[string]maths.Subspace, len(view.mounts))
	for name, motion := range view.mounts {
		frame := motion.At(t0)
		frame.Scale = 1
		mounts[name] = frame
	}
	return assembly.MountAndBounds{Mounts: mounts,
		Bounds: view.bounds, BoundKnown: true}, nil
}

// helix forms one contiguous wire. Turns are geometry of the same part.
func (solid mechanismSolid) helix() surface {
	const stepsPerTurn, sectionSides = 16, 8
	steps := int(math.Ceil(stepsPerTurn * solid.Turns))
	rings := make([][]maths.Vec, steps+1)
	for i := range rings {
		u := float64(i) / float64(steps)
		sin, cos := math.Sincos(fullTurn * solid.Turns * u)
		radial := maths.V(cos, sin, 0)
		tangent := maths.V(-sin, cos, solid.Length/(fullTurn*solid.Turns*solid.Radius))
		normal := tangent.Cross(radial).Unit()
		center := radial.Scale(solid.Radius).Add(maths.V(0, 0, solid.Length*(u-.5)))
		for j := range sectionSides {
			sn, cs := math.Sincos(fullTurn * float64(j) / sectionSides)
			rings[i] = append(rings[i], center.Add(radial.Scale(cs*solid.Wire)).Add(normal.Scale(sn*solid.Wire)))
		}
	}
	return outwardMechanismSkin(geometry.Loft[face](rings))
}

// gearModule is a gear's pitch diameter over its teeth.
func (solid mechanismSolid) gearModule() float64 { return 2 * solid.Radius / float64(solid.Teeth) }

// gearOuter is the furthest a gear reaches from its axis: its rim, or the
// tips of its teeth.
func (solid mechanismSolid) gearOuter() float64 {
	if solid.Rim != 0 {
		return solid.Rim
	}
	return solid.Radius + .8*solid.gearModule()
}

// validGear is whether a gear's teeth, radius, length and bore or rim
// make one.
func (solid mechanismSolid) validGear() bool {
	positive := func(v float64) bool { return v >= .00001 && v <= 1000 }
	if solid.Teeth < 6 || solid.Teeth > 160 || !positive(solid.Length) || !positive(solid.Radius) ||
		solid.Size != [3]float64{} || solid.Taper != 0 || solid.SweepDeg != 0 {
		return false
	}
	module := solid.gearModule()
	if solid.Rim != 0 {
		return positive(solid.Rim) && solid.Rim > solid.Radius+module && solid.Bore == 0
	}
	return positive(solid.Bore) && solid.Bore < solid.Radius-module
}

// gear uses a trapezoidal display tooth around each pitch station. The
// shape describes wheel type and tooth count independently of the drive.
func (solid mechanismSolid) gear(fine cut) surface {
	inside, outside := make([]maths.Vec, 0, solid.Teeth*5), make([]maths.Vec, 0, solid.Teeth*5)
	module := solid.gearModule()
	for i := range solid.Teeth {
		for j, fraction := range []float64{-.5, -.27, -.13, .13, .27} {
			root, tip := solid.Radius-module, solid.Radius+.8*module
			if solid.Rim != 0 {
				root, tip = solid.Radius+module, solid.Radius-.8*module
			}
			tooth := root
			if j == 2 || j == 3 {
				tooth = tip
			}
			sin, cos := math.Sincos(fullTurn * (float64(i) + fraction) / float64(solid.Teeth))
			direction := maths.V(cos, sin, 0)
			inner, outer := solid.Bore, tooth
			if solid.Rim != 0 {
				inner, outer = tooth, solid.Rim
			}
			inside = append(inside, direction.Scale(inner))
			outside = append(outside, direction.Scale(outer))
		}
	}
	plate := engineRingPlate{outside: outside, inside: inside, thickness: solid.Length}
	return plate.skin(fine).placed(gadgetAt(0, 0, -solid.Length/2))
}
