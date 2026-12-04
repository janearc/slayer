package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/manufacture/plants/flowering"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
)

type floweringSpecimen uint8

const (
	jacaranda floweringSpecimen = iota
	wisteria
	azalea
	brugmansia
	starMagnolia
)

const (
	flowerWood slot = iota
	flowerLeaf
	flowerPetal
	flowerThroat
	// flowerStalk is the stalks of shared racemes and panicles.
	flowerStalk
	// flowerLilac and flowerWhite are a wisteria canopy's racemes of its
	// second and third colours; its first is flowerPetal's.
	flowerLilac
	flowerWhite
	// flowerSlots is how many slots a flowering plant has.
	flowerSlots
)

// floweringPlant is a flowering plant being drawn: its looks, its own
// faces slot by slot, and the shared drawings it places, slot by slot.
type floweringPlant struct {
	good
	meshes  [flowerSlots]surface
	members map[slot][]shape.MeshMember
}

// floweringColours are the corolla colours of the specimens, in the order
// they are named.
var floweringColours = [...]maths.Light{maths.RGB(.30, .20, .66),
	maths.RGB(.52, .30, .69), maths.RGB(.92, .135, .34),
	maths.RGB(.96, .82, .56), maths.RGB(.94, .876, .81)}

// made is the specimen drawn from a seed.
func (kind floweringSpecimen) made(from seed) (good, error) {
	p := dressedFlowering(kind)
	switch kind {
	case jacaranda:
		if err := p.jacaranda(from); err != nil {
			return good{}, err
		}
	case wisteria:
		p.wisteria(from)
	case azalea:
		p.azalea(from)
	case brugmansia:
		p.brugmansia(from)
	case starMagnolia:
		p.magnolia(from)
	}
	return p.finished()
}

// dressedFlowering is a plant of a kind with its looks and no shape yet.
// Its leaves give no light of their own: lit by the sun and the sky
// alone, they pass none through, since the tracer's thin tissue takes
// neither shared meshes nor a scene with the sea's sun.
func dressedFlowering(kind floweringSpecimen) floweringPlant {
	colour := floweringColours[kind]
	p := floweringPlant{good: good{dressed: looks{
		flowerWood:   plain("wood and floral stems", .13, .092, .057),
		flowerLeaf:   plain("leaves", .092, .224, .061),
		flowerPetal:  plain("corolla and tepals", colour.R, colour.G, colour.B),
		flowerThroat: plain("throat, banner or pollen", .92, .69, .34),
		flowerStalk:  plain("racemes' and panicles' stalks", .16, .15, .07),
	}}}
	if kind == wisteria {
		p.dressed[flowerThroat] = plain("pale wisteria banners", .74, .53, .84)
	}
	return p
}

// finished is the plant as a good: its own faces as parts, and each slot
// it placed shared drawings in as one group of them.
func (p *floweringPlant) finished() (good, error) {
	for role, faces := range p.meshes {
		if len(faces) == 0 || p.members[slot(role)] != nil {
			continue
		}
		var shape form = gardenSkin(faces)
		if slot(role) != flowerThroat {
			shape = botanicalSkin(faces)
		}
		p.parts = append(p.parts, part{shape: shape, space: maths.Local(),
			of: slot(role)})
	}
	if len(p.members) == 0 {
		return p.good, nil
	}
	return p.withMeshGroups(p.members)
}

// shared is one drawing meshed once, slot by slot, to be placed many times.
type shared map[slot]*mesh.Mesh

// sharedOf meshes what draw draws into a plant of its own.
func sharedOf(draw func(*floweringPlant)) (shared, error) {
	var p floweringPlant
	draw(&p)
	made := shared{}
	for role, faces := range p.meshes {
		if len(faces) == 0 {
			continue
		}
		one, err := faces.meshed()
		if err != nil {
			return nil, err
		}
		made[slot(role)] = one
	}
	return made, nil
}

// place puts a shared drawing at a place: each slot's mesh into the slot
// recolour names for it, or into its own.
func (p *floweringPlant) place(drawing shared, at maths.Subspace,
	recolour map[slot]slot) {
	if p.members == nil {
		p.members = map[slot][]shape.MeshMember{}
	}
	for role := range flowerSlots {
		one, found := drawing[role]
		if !found {
			continue
		}
		to := role
		if other, moved := recolour[role]; moved {
			to = other
		}
		p.members[to] = append(p.members[to],
			shape.MeshMember{Mesh: one, Space: at})
	}
}

// placed is a place for a shared drawing: at a point, turned about the
// upright so that its x axis points along gardenDirection(heading), and
// then tipped about its own z axis by a tilt, up for more than nought.
func placed(at maths.Vec, heading, tilt float64) maths.Subspace {
	turn := maths.Rotation(maths.YAxis, -heading).Then(
		maths.Rotation(maths.ZAxis, tilt))
	return maths.NewSubspace(at, turn, 1)
}

// limb is wood through points, thinning to a sixth of its radius.
func (p *floweringPlant) limb(radius float64, points ...maths.Vec) {
	joints := make([]woodJoint, len(points))
	for i, point := range points {
		joints[i] = woodJoint{point, radius * (1 - .83*float64(i)/float64(len(points)-1))}
	}
	p.meshes[flowerWood] = append(p.meshes[flowerWood], cherryBough(7, joints...).skin(cut{})...)
}

// stem is a slender stalk of wood from one point to another.
func (p *floweringPlant) stem(a, b maths.Vec, radius float64) {
	p.meshes[flowerWood] = flowering.Spindle[face](p.meshes[flowerWood], a, b, radius)
}

// flat is a petal or a leaf in a slot, from a point out along a way,
// across a normal.
func (p *floweringPlant) flat(role slot, a, away, normal maths.Vec, length, width, curl, notch float64) {
	f := flowering.At(a, normal, 0)
	f.Across = away.Sub(f.Axis.Scale(away.Dot(f.Axis))).Unit()
	f.Side = f.Axis.Cross(f.Across)
	p.meshes[role] = flowering.Petal[face](p.meshes[role], f, length, width, curl, notch)
}

// cup is a fused five-lobed corolla opening along an axis.
func (p *floweringPlant) cup(at, axis maths.Vec, length, radius, spin float64) {
	f := flowering.At(at, axis, spin)
	p.meshes[flowerPetal] = flowering.Cup[face](p.meshes[flowerPetal], f, length, radius, 5)
}

// leaflet is a small closed leaf of eight faces, cheap enough to draw by
// the hundred: from its base along a direction, flat across a normal.
func (p *floweringPlant) leaflet(role slot, base, along, normal maths.Vec,
	length, width float64) {
	along = along.Unit()
	side := normal.Cross(along).Unit().Scale(width / 2)
	up := along.Cross(side).Unit().Scale(width * leafletThickness)
	middle := base.Add(along.Scale(length * leafletWidest))
	rim := [4]maths.Vec{base, middle.Add(side),
		base.Add(along.Scale(length)), middle.Sub(side)}
	start := len(p.meshes[role])
	for i := range rim {
		next := rim[(i+1)%len(rim)]
		p.meshes[role] = append(p.meshes[role],
			face{middle.Add(up), rim[i], next},
			face{middle.Sub(up), next, rim[i]})
	}
	if geometry.Volume(p.meshes[role][start:]) < 0 {
		for i := start; i < len(p.meshes[role]); i++ {
			p.meshes[role][i][1], p.meshes[role][i][2] =
				p.meshes[role][i][2], p.meshes[role][i][1]
		}
	}
}

// A leaflet's shape: how thick it is for its width, and how far along
// its length it is widest. Picked, by eye.
const (
	leafletThickness = .08
	leafletWidest    = .42
)

// jacarandaPanicle is one panicle standing up from the origin: a rachis
// whose side branches shorten toward its top, so it is a cone, each
// branch carrying trumpets that lean out and nod a little.
func (p *floweringPlant) jacarandaPanicle(variant int) {
	const nodes = 8
	top := maths.V(0, jacarandaPanicle*(.85+.15*float64(variant)), 0)
	p.meshes[flowerStalk] = flowering.Spindle[face](p.meshes[flowerStalk],
		maths.V(0, 0, 0), top, .003)
	for node := range nodes {
		share := float64(node) / nodes
		at := top.Scale(.15 + .8*share)
		for hand := range 2 {
			out := gardenDirection(2.39*float64(node) + math.Pi*float64(hand) +
				float64(variant))
			reach := .085*(1-share) + .02
			end := at.Add(out.Scale(reach)).Add(maths.V(0, .03, 0))
			p.meshes[flowerStalk] = flowering.Spindle[face](
				p.meshes[flowerStalk], at, end, .0014)
			for _, along := range []float64{.55, 1} {
				bloom := at.Add(end.Sub(at).Scale(along))
				p.cup(bloom, out.Add(maths.V(0, -.25, 0)), jacarandaFlower,
					.015, float64(node))
			}
		}
	}
	p.cup(top, maths.V(.2, 1, 0), jacarandaFlower*.8, .012, 0)
}

// wisteria is the one trained bay: two posts and a beam of its own, two
// vines twining up the posts, and racemes hanging from the beam.
func (p *floweringPlant) wisteria(from seed) {
	for _, x := range []float64{-1.56, 1.56} {
		p.limb(.072, maths.V(x, -.06, 0), maths.V(x, 2.78, 0))
	}
	p.limb(.066, maths.V(-1.64, 2.72, 0), maths.V(1.64, 2.72, 0))
	for vine := range 2 {
		x := -1.56 + float64(vine)*3.12
		var twine []maths.Vec
		for i := range 22 {
			a := float64(i) * .82
			twine = append(twine, maths.V(x+.13*math.Cos(a), float64(i)*.128, .13*math.Sin(a)))
		}
		p.limb(.025, twine...)
	}
	for i := range 53 {
		x := 3.12 * from.swing(2, i, 0) * .48
		start := maths.V(x, 2.74+.14*from.swing(2, i, 1), .39*from.swing(2, i, 2))
		length := .30 + .29*from.draw(2, i, 3)
		p.stem(maths.V(x, 2.74, 0), start, .012)
		p.stem(start, start.Sub(maths.YAxis.Scale(length)), .004)
		for j := range 13 {
			down := float64(j) / 13
			for k := range 3 {
				out := gardenDirection(float64(j)*2.39 + fullTurn*float64(k)/3)
				node := start.Sub(maths.YAxis.Scale(length * down))
				bud := node.Add(out.Scale(.062 * (1 - .66*down)))
				p.stem(node, bud, .0012)
				// A raised standard, two side wings and the keel of a pea flower.
				p.flat(flowerThroat, bud, out.Add(maths.YAxis.Scale(.5)), maths.YAxis, .022, .026, .007, .08)
				for _, hand := range []float64{-1, 1} {
					p.flat(flowerPetal, bud, out.Add(out.Cross(maths.YAxis).Scale(hand*.56)), maths.YAxis, .028, .012, -.009, 0)
				}
				p.flat(flowerPetal, bud, out, maths.YAxis, .031, .009, -.016, 0)
			}
		}
		for j := range 8 {
			at := start.Add(maths.V(.029*float64(j), .07, .08))
			p.flat(flowerLeaf, at, gardenDirection(float64(j)*2.39), maths.YAxis, .088, .030, .008, 0)
		}
	}
}

// azalea is a low shrub of radiating stems, leaves in whorls, and pink
// funnels with their stamens.
func (p *floweringPlant) azalea(from seed) {
	for i := range 27 {
		a := fullTurn * float64(i) / 27
		out := gardenDirection(a)
		middle := out.Scale(.43).Add(maths.V(0, .47, 0))
		end := out.Scale(.60 + .45*from.draw(2, i, 1)).Add(maths.V(0, .58+.55*from.draw(2, i, 2), 0))
		p.limb(.028, maths.V(0, 0, 0), middle, end)
		for j := range 15 {
			dir := gardenDirection(a + 2.39*float64(j))
			base := middle.Add(end.Sub(middle).Scale(.23 + .77*from.draw(3, i, j)))
			tip := base.Add(dir.Scale(.16)).Add(maths.V(0, .13*from.swing(4, i, j), 0))
			p.stem(base, tip, .002)
			for k := range 6 {
				vec := gardenDirection(a + fullTurn*float64(k)/6)
				p.flat(flowerLeaf, tip, vec, maths.YAxis, .063, .025, .009, 0)
			}
			if j%2 == 0 {
				axis := dir.Add(maths.YAxis.Scale(.83)).Unit()
				p.cup(tip, axis, .027, .029, a)
				for k := range 5 {
					f := flowering.At(tip, axis, a)
					stamen := f.Radial(.010, fullTurn*float64(k)/5, .036)
					p.meshes[flowerThroat] = flowering.Spindle[face](p.meshes[flowerThroat], tip, stamen, .00074)
				}
			}
		}
	}
}

// brugmansia is a small tree of broad leaves and long trumpets hanging.
func (p *floweringPlant) brugmansia(from seed) {
	fork := maths.V(0, 1.30, 0)
	p.limb(.085, maths.V(0, 0, 0), maths.V(-.12, .61, .04), fork)
	for i := range 10 {
		a := fullTurn * float64(i) / 10
		out := gardenDirection(a)
		top := fork.Add(out.Scale(.76 + .42*from.draw(1, i, 0))).Add(maths.V(0, .91+.68*from.draw(1, i, 1), 0))
		mid := fork.Add(out.Scale(.49)).Add(maths.V(0, .65, 0))
		p.limb(.048, fork, mid, top)
		for j := range 8 {
			at := mid.Add(top.Sub(mid).Scale(float64(j+1) / 9))
			side := gardenDirection(a + float64(j)*2.39)
			for k := range 4 {
				dir := gardenDirection(a + float64(j)*2.39 + .83*float64(k))
				p.flat(flowerLeaf, at, dir, maths.YAxis, .16+.085*from.draw(j, i, k), .104, .027, 0)
			}
			if j%2 == 0 {
				neck := at.Add(side.Scale(.10)).Sub(maths.YAxis.Scale(.11))
				p.stem(at, neck, .008)
				p.cup(neck, maths.YAxis.Scale(-1).Add(side.Scale(.33)), .28+.039*from.draw(2, i, j), .077, a)
			}
		}
	}
}

// magnolia is a many-stemmed star magnolia, its spurs ending in flowers
// of many strap tepals.
func (p *floweringPlant) magnolia(from seed) {
	for i := range 12 {
		a := fullTurn * float64(i) / 12
		out := gardenDirection(a)
		root := out.Scale(.11 + .10*from.draw(1, i, 4))
		middle := out.Scale(.51).Add(maths.V(0, 1.27, 0))
		end := out.Scale(.9 + 1.35*from.draw(1, i, 0)).Add(maths.V(0, 2.55+1.76*from.draw(1, i, 1), 0))
		p.limb(.054, root, middle, end)
		for j := range 13 {
			at := middle.Add(end.Sub(middle).Scale(.12 + .88*float64(j)/13))
			dir := gardenDirection(a + 2.39996*float64(j))
			fork := at.Add(dir.Scale(.17 + .17*from.draw(2, i, j))).Add(maths.V(0, .10, 0))
			p.stem(at, fork, .005)
			for spur := range 3 {
				side := gardenDirection(a + 2.40*float64(j) + .87*float64(spur-1))
				tip := fork.Add(side.Scale(.18 + .19*from.draw(i, j, spur))).Add(maths.V(0, .09+.16*from.draw(3, j, spur), 0))
				p.stem(fork, tip, .0027)
				f := flowering.At(tip, maths.YAxis.Add(side.Scale(.71)), a)
				n := 14 + int(4*from.draw(3, i, j))
				for k := range n {
					ang := fullTurn * float64(k) / float64(n)
					p.flat(flowerPetal, f.Radial(.004, ang, 0), f.Radial(1, ang, 0).Sub(f.Centre), f.Axis,
						.040+.010*from.draw(4, j, k), .013, .013+.009*float64(k%2), 0)
				}
				p.meshes[flowerThroat] = flowering.Spindle[face](p.meshes[flowerThroat], tip, tip.Add(f.Axis.Scale(.018)), .0043)
			}
		}
	}
}
