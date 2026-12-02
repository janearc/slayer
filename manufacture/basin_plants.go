package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

// A gardenSkin batches closed botanical surfaces that share a material.
type gardenSkin surface

// skin is the batched surfaces as they are, at any cut.
func (skin gardenSkin) skin(cut) surface { return surface(skin) }

// A botanicalSkin is a gardenSkin whose normals are creased, so a petal's
// fold reads as a fold and its face stays smooth.
type botanicalSkin surface

// skin is the batched surfaces as they are, at any cut.
func (skin botanicalSkin) skin(cut) surface { return surface(skin) }

// normals are the surfaces' creased normals.
func (botanicalSkin) normals(skin surface) [][3]maths.Vec {
	return geometry.Creased(skin)
}

// yoshinoCherry is the Yoshino cherry in bloom on bare wood, in autumn
// leaf, or bare. A staged Yoshino keeps the look of its leaf stage and
// its bloom too; one with no look is drawn as these three always were.
type yoshinoCherry struct {
	autumn, bare bool
	look         *stageLook
	bloom        string
	hull         bool // made as a hull, seen from afar
}

// The Yoshino's material slots: its bark, and its petals' three tints,
// which the autumn row dresses as its three leaf colours.
const (
	cherryBark slot = iota
	cherryWhite
	cherryBlush
	cherryPink
)

// cherryFoliage is the first of a staged Yoshino's three leaf slots, past
// the slots of its flowers' parts.
const cherryFoliage = cherryWhite + cherryAnther + 1

// yoshinoReused is the Yoshino drawn at each stage a Yoshino row already
// draws: yoshino-cherry-bare and yoshino-cherry. Colouring is drawn by
// the staged path, which the autumn row's leaves lacked twigs for.
var yoshinoReused = map[TreeStage]yoshinoCherry{
	{Leaves: LeafDormant, Bloom: BloomNone}: {bare: true},
	{Leaves: LeafDormant, Bloom: BloomOpen}: {},
}

// cherryPalettes are a staged Yoshino's leaf colours, at most three to a
// palette. The autumn three are the autumn row's; the greens, the bud and
// the opening leaves are authored, by eye. Opening leaves run from olive
// bronze through fresh green to yellow-green, lighter than the summer
// greens, and glow, by cherryGlow, so that seen from below they stay soft
// and lit. The bronze is kept near green: redder, it read as autumn.
var cherryPalettes = map[string][]leafColour{
	paletteBud: {{"swelling Yoshino buds", .30, .17, .11}},
	paletteLeafOut: {{"olive bronze Yoshino leaves", .27, .25, .06},
		{"fresh green Yoshino leaves", .19, .32, .06},
		{"yellow green Yoshino leaves", .31, .42, .08}},
	paletteGreen: {{"Yoshino summer leaves", .135, .27, .06},
		{"light Yoshino leaves", .20, .34, .085},
		{"dark Yoshino leaves", .085, .19, .045}},
	paletteAutumn: {{"amber cherry leaves", .43, .234, .046},
		{"copper cherry leaves", .37, .131, .031},
		{"late green cherry leaves", .175, .226, .041}},
}

// The Yoshino's authored litter: the row of its seed it is drawn from,
// past the rows its boughs draw; how far out its fallen petals and
// leaves lie; how many pockets of petals near and far, and how widely
// each spreads. Picked by eye: the crown reaches about five metres.
const (
	cherryLitterRow       = 90  // the seed row of the litter
	cherryLitterRadius    = 4   // metres from the trunk
	cherryLitterLength    = .11 // metres, a fallen leaf's full length
	cherryPetalPockets    = 22  // pockets of petals under a near tree
	cherryPetalPocketsFar = 8   // pockets of petals under a hull
	cherryPetalReach      = 3.4 // metres, the farthest a pocket's middle lies
	cherryPetalSpread     = .85 // metres, the widest a pocket spreads
	cherrySprayLeaves     = 9   // leaves on one spray
	cherryKeepDraw        = 6   // the draw that keeps a leaf on a staged spray
	// leafOutGlow is the share of an opening leaf's colour it gives back
	// as light of its own, so a crown seen from below stays soft and lit.
	// Authored, by eye.
	leafOutGlow = .25
	// summerGlow and autumnGlow are the same for a crown in full leaf and
	// one in its autumn colours. Authored, by eye.
	summerGlow = .3
	autumnGlow = .32
)

// cherryGlow is the share of its colour a leaf of each palette gives
// back as light; the bud gives none.
var cherryGlow = map[string]float64{paletteLeafOut: leafOutGlow,
	paletteGreen: summerGlow, paletteAutumn: autumnGlow}

// at is the Yoshino at a stage: a stage a Yoshino row draws is that row;
// another keeps its leaf stage's look and its bloom.
func (yoshinoCherry) at(stage TreeStage) (maker, error) {
	if reused, found := yoshinoReused[stage]; found {
		return reused, nil
	}
	return yoshinoCherry{look: lookAt(stage), bloom: stage.Bloom}, nil
}

// foliage is the Yoshino's: deciduous, and it flowers.
func (yoshinoCherry) foliage() Foliage {
	return Foliage{Species: yoshinoSpecies, Deciduous: true, Flowers: true}
}

// role is the colour role of a Yoshino's leaf by its tone: the one bud
// colour, three greens evenly, or the autumn row's three, which is what
// a Yoshino with no stage that draws leaves draws.
func (tree yoshinoCherry) role(tone float64) int {
	palette := paletteAutumn
	if tree.look != nil {
		palette = tree.look.palette
	}
	switch palette {
	case paletteBud:
		return 0
	case paletteGreen, paletteLeafOut:
		return int(tone * leafRoles)
	}
	return bloomColour(tone)
}

// stagedSpray is one spray of a staged Yoshino: its flowers when in
// bloom, as the bloom row draws them, and its leaves at their stage.
func (tree yoshinoCherry) stagedSpray(flowers *cherrySurfaces,
	leaves []surface, from seed, pivot, normal maths.Vec, wood, detailed bool,
	coverage float64, stem func(maths.Vec)) {
	if tree.bloom == BloomOpen {
		flowers.crownUmbels(from, pivot, normal, wood, detailed, coverage,
			stem)
	}
	if !wood {
		stem = nil
	}
	cherryLeafSpray(leaves, from, pivot, tree, stem)
}

// litter is what lies under a staged Yoshino: its petals after the
// bloom, and its leaves while they fall.
func (tree yoshinoCherry) litter(flowers *cherrySurfaces, leaves []surface,
	from seed, detail string) {
	if tree.bloom == BloomFallen {
		pockets := cherryPetalPockets
		if detail == "hull" {
			pockets = cherryPetalPocketsFar
		}
		flowers.drift(from.sprout(cherryLitterRow, 0), pockets,
			cherryPetalReach, cherryPetalSpread)
	}
	if tree.look.littered() {
		groundLeaves(leaves, from.sprout(cherryLitterRow, 1),
			cherryLitterRadius, cherryLitterLength, litterCount(detail),
			tree.role)
	}
}

// dressLeaves gives a staged Yoshino its leaf colours, and a part for
// each leaf slot that has leaves.
func (tree yoshinoCherry) dressLeaves(plant *good, leaves []surface) {
	for index, colour := range cherryPalettes[tree.look.palette] {
		look := colour.look()
		look.Glow = look.Colour.Scale(cherryGlow[tree.look.palette])
		plant.dressed[cherryFoliage+slot(index)] = look
	}
	for index, shapes := range leaves {
		if len(shapes) > 0 {
			plant.parts = append(plant.parts, part{shape: gardenSkin(shapes),
				space: maths.Local(), of: cherryFoliage + slot(index)})
		}
	}
}

// made is the Yoshino at the quick detail.
func (tree yoshinoCherry) made(from seed) (good, error) {
	return tree.madeAt(from, "quick")
}

// madeAt is the Yoshino at a detail: its bark, a leader with laterals and
// their sprays, and on each spray what its row or stage carries.
func (tree yoshinoCherry) madeAt(from seed, detail string) (good, error) {
	plant := good{dressed: cherryFinishes()}
	bark := yoshinoBark{from.number}
	plant.dressed[cherryBark].Texture = bark
	plant.dressed[cherryBark].Finish = bark
	if tree.autumn {
		for index, colour := range cherryPalettes[paletteAutumn] {
			plant.dressed[cherryWhite+slot(index)] = colour.look()
		}
	}
	var wood cherryWoodSkin
	far := detail == "hull"
	tree.hull = far
	trunkSides, woodStep := 20, .14
	if far {
		trunkSides, woodStep = 13, .29
	}
	addBough := func(sides int, path woodPath) {
		wood = append(wood, curvedCherryBough(sides, woodStep, path))
	}
	lean := maths.V(.35*from.swing(0, 0, 0), 0, .35*from.swing(0, 0, 1))
	drift := maths.V(.67*from.swing(4, 0, 0), 0, .68*from.swing(4, 0, 1))
	collar := maths.V(0, .68, 0).Add(lean.Scale(.08))
	trunkBend := maths.V(0, 1.39, 0).Add(lean.Scale(.45))
	fork := maths.V(0, 1.85+from.draw(0, 0, 2)*.38, 0).Add(lean.Scale(.94))
	// Carry one dominant leader through the crown. Laterals leave
	// different elevations instead of sharing a single heavy fork.
	leader := woodPath{
		{maths.V(0, -.10, 0), .204}, {collar, .174}, {trunkBend, .149}, {fork, .124},
		{maths.V(0, 2.87, 0).Add(lean.Scale(1.30)).Add(drift.Scale(.11)), .101},
		{maths.V(0, 3.91, 0).Add(lean.Scale(1.37)).Add(drift.Scale(.39)), .074},
		{maths.V(0, 4.94, 0).Add(lean.Scale(1.31)).Add(drift.Scale(.79)), .048},
		{maths.V(0, 6.10, 0).Add(lean.Scale(1.17)).Add(drift.Scale(1.19)), .014},
	}
	addBough(trunkSides, leader)
	for i := range 5 {
		a := gardenDirection(fullTurn * float64(i) / 5)
		addBough(9, woodPath{
			{collar.Scale(.15), .064},
			{a.Scale(.24).Add(maths.V(0, .025, 0)), .045},
			{a.Scale(.46).Add(maths.V(0, -.13, 0)), .016},
		})
	}

	var flowers cherrySurfaces
	var leaves [leafRoles]surface
	girth := tree.look.girth()
	const branches = 11
	for i := range branches {
		level := 2 + i/3
		t := .11 + .72*from.draw(1, i, 5)
		root := leader.at(level, t)
		start := root.centre
		heading := float64(i)*2.39996 + .37*from.swing(1, i, 0)
		out := gardenDirection(heading)
		rise := .44 + .74*from.draw(1, i, 1)
		spread := (1.58 + .75*from.draw(1, i, 2)) * (1 - .048*float64(i))
		sway := out.Cross(maths.YAxis).Scale(.38 * from.swing(1, i, 6))
		knee := start.Add(out.Scale(spread * .55)).Add(sway.Scale(.26)).Add(maths.V(0, rise*.35, 0))
		elbow := start.Add(out.Scale(spread)).Add(sway).Add(maths.V(0, rise*.61, 0))
		endPath := gardenDirection(heading + .49*from.swing(1, i, 4)).Scale((2.29 + 1.12*from.draw(1, i, 3)) * (1 - .053*float64(i)))
		upper := elbow.Add(endPath.Scale(.56)).Add(sway.Scale(.40)).Add(maths.V(0, rise*.41, 0))
		end := elbow.Add(endPath).Add(maths.V(0, rise*.56-.48*from.draw(1, i, 7), 0))
		radius := root.radius * (.60 - .017*float64(i))
		primary := woodPath{{start, radius}, {knee, .73 * radius}, {elbow, .54 * radius},
			{upper, .33 * radius}, {end, .14 * radius}}
		addBough(trunkSides-3, primary)
		for j := range 6 {
			base := primary.at(2, .12+float64(j)*.29).centre
			if j >= 3 {
				base = primary.at(3, .16+float64(j-3)*.36).centre
			}
			hand := float64(2*(j%2) - 1)
			direction := gardenDirection(heading + hand*(.53+.19*float64(j)) + .28*from.swing(i+2, j, 0))
			mid := base.Add(direction.Scale(.42 + .27*from.draw(i+2, j, 1))).Add(maths.V(0, .35+from.draw(i+2, j, 2)*.25, 0))
			tip := mid.Add(direction.Scale(.34 + .49*from.draw(i+2, j, 3))).Add(maths.V(0, .44+from.draw(i+2, j, 4)*.52, 0))
			secondary := woodPath{{base, .30 * radius}, {mid, .16 * radius}, {tip, .066 * radius}}
			addBough(9, secondary)
			for k := range 6 {
				sub := from.sprout(i*6+j, k)
				base := secondary.at(1, float64(k)/5.5).centre
				splay := gardenDirection(heading + float64(k)*2.40).Scale(.27 + .37*sub.draw(0, 0, 0))
				bud := base.Add(splay).Add(maths.V(0, -.16+.50*sub.draw(0, 0, 1), 0))

				join := base.Add(bud.Sub(base).Scale(.58)).Add(maths.V(0, .039*sub.swing(0, 0, 2), 0))
				addBough(5, woodPath{{base, .0036 * girth}, {join, .0022 * girth}, {bud, .0009 * girth}})
				for spray := range 5 {
					spin := fullTurn * sub.draw(3, spray, 0)
					reach := .048 + .24*sub.draw(3, spray, 1)
					shoot := gardenDirection(spin).Scale(reach).Add(maths.V(0, .14*sub.swing(3, spray, 2), 0))
					pivot := bud.Add(shoot)
					normal := gardenDirection(spin).Scale(.48).Add(maths.V(0, .66+sub.swing(3, spray, 3), 0)).Unit()
					if !far {
						addBough(4, woodPath{{bud, .0026 * girth}, {pivot, .0011 * girth}})
					}
					if tree.bare {
						continue
					}
					detailed := detail == "demo" && k == 4 && spray == 1
					// Screen-scale corollas take up the area of neighboring
					// blooms between stageable umbels. Close anatomy keeps
					// the measured flower diameter.
					coverage := 2.24
					if far {
						coverage = 2.65
					}
					if detailed {
						coverage = 1
					}
					if tree.look != nil {
						tree.stagedSpray(&flowers, leaves[:], sub.sprout(5, spray),
							pivot, normal, !far, detailed, coverage, func(tip maths.Vec) {
								addBough(4, woodPath{{pivot, .0011 * girth}, {tip, .00065 * girth}})
							})
						continue
					}
					if tree.autumn {
						cherryLeafSpray(flowers[:], sub.sprout(5, spray), pivot, tree, nil)
						continue
					}
					flowers.crownUmbels(sub.sprout(5, spray), pivot, normal, !far, detailed, coverage, func(tip maths.Vec) {
						addBough(4, woodPath{{pivot, .0011}, {tip, .00065}})
					})
				}
			}
		}
	}
	plant.parts = append(plant.parts, part{shape: wood, space: maths.Local(), of: cherryBark})
	if tree.look != nil {
		tree.litter(&flowers, leaves[:], from, detail)
	}
	flowers.dress(&plant, false)
	if tree.look != nil {
		tree.dressLeaves(&plant, leaves[:])
	}
	return plant, nil
}

// cherryLeafSpray is the leaves of one spray of a Yoshino, each in the
// role its tone gives: all nine on an autumn crown, as the autumn row
// draws them, or on a staged one the share its stage keeps, as long as
// its stage grows them.
//
// A leaf lies up to .4 m from the pivot. A twigged stage keeps them
// within a hand of it, at the twig's tip, and stem draws a twig from the
// pivot to each leaf's root; a nil stem draws none.
func cherryLeafSpray(leaves []surface, from seed, pivot maths.Vec,
	tree yoshinoCherry, stem func(maths.Vec)) {
	reach := tree.look.reach()
	for i := range tree.look.sprayLeaves() {
		if !tree.look.keeps(from.draw(1, i, cherryKeepDraw)) {
			continue
		}
		dir := gardenDirection(fullTurn * from.draw(1, i, 0))
		start := pivot.Add(dir.Scale((.10 + .31*from.draw(1, i, 1)) * reach)).Add(maths.YAxis.Scale(.22 * from.swing(1, i, 2) * reach))
		forward := dir.Add(maths.YAxis.Scale(.42 * from.swing(1, i, 3))).Unit()
		if stem != nil && tree.look.twigs() {
			stem(start)
		}
		slot := tree.role(from.draw(1, i, 4))
		length := tree.look.bulky(.081 + .060*from.draw(1, i, 5))
		if tree.hull {
			length = tree.look.grownFar(length)
		} else {
			length = tree.look.grown(length)
		}
		leaves[slot] = elmLeaf(leaves[slot], start, forward, length)
	}
}

// bloomColour is the tint of a petal, or the colour of an autumn leaf, by
// its draw: mostly the first, some the second, a few the third.
func bloomColour(draw float64) int {
	switch {
	case draw < .64:
		return 0
	case draw < .94:
		return 1
	default:
		return 2
	}
}

// woodJoint is one control joint of a stem: its centre and its radius.
type woodJoint struct {
	centre maths.Vec
	radius float64
}

// woodPath carries a round stem through its control joints. Attachments and
// the loft both sample this path so smaller limbs emerge from the curved wood.
type woodPath []woodJoint

// at is the joint a share t of the way along a segment of the path, on
// the curve through its joints, its radius kept between the segment's.
func (path woodPath) at(segment int, t float64) woodJoint {
	a, b := path[segment], path[segment+1]
	if len(path) == 2 {
		return woodJoint{a.centre.Add(b.centre.Sub(a.centre).Scale(t)), a.radius + t*(b.radius-a.radius)}
	}
	before := path[max(0, segment-1)]
	after := path[min(len(path)-1, segment+2)]
	curve := func(p0, p1, p2, p3 float64) float64 { return geometry.CatmullRom(p0, p1, p2, p3, t) }
	centre := maths.V(
		curve(before.centre.X, a.centre.X, b.centre.X, after.centre.X),
		curve(before.centre.Y, a.centre.Y, b.centre.Y, after.centre.Y),
		curve(before.centre.Z, a.centre.Z, b.centre.Z, after.centre.Z),
	)
	radius := curve(before.radius, a.radius, b.radius, after.radius)
	return woodJoint{centre, min(max(a.radius, b.radius), max(min(a.radius, b.radius), radius))}
}

// samples is the path's joints about a step apart along it; a straight
// path of two joints is its own samples.
func (path woodPath) samples(step float64) []woodJoint {
	if len(path) == 2 {
		return path
	}
	joints := make([]woodJoint, 0, len(path)*4)
	for segment := range len(path) - 1 {
		length := path[segment+1].centre.Sub(path[segment].centre).Len()
		count := max(2, int(math.Ceil(length/step)))
		for j := range count {
			joints = append(joints, path.at(segment, float64(j)/float64(count)))
		}
	}
	return append(joints, path[len(path)-1])
}

// Carry the radial frame along the sampled stem so the bark does not twist
// at a bend. The ring's slight lobing varies gradually along the wood.
func curvedCherryBough(sides int, step float64, path woodPath) alfaLoft {
	return woodLoft(sides, path.samples(step), true)
}

// cherryBough lofts a stem through the joints given, as they are.
func cherryBough(sides int, joints ...woodJoint) alfaLoft {
	return woodLoft(sides, joints, false)
}

// woodLoft is a ring of sides about each joint, its frame carried along
// the stem, slightly lobed in a phase that follows the joint's number or,
// with followDistance, the distance along the stem.
func woodLoft(sides int, joints []woodJoint, followDistance bool) alfaLoft {
	rings := make([][]maths.Vec, len(joints))
	radial := maths.XAxis
	distance := 0.0
	for i, joint := range joints {
		before := joints[max(0, i-1)].centre
		after := joints[min(len(joints)-1, i+1)].centre
		tangent := after.Sub(before).Unit()
		across := radial.Sub(tangent.Scale(radial.Dot(tangent)))
		if across.Len() < .1 {
			across = tangent.Cross(maths.ZAxis)
		}
		radial = across.Unit()
		side := tangent.Cross(radial)
		phase := .2 * float64(i)
		if followDistance {
			distance += joint.centre.Sub(before).Len()
			phase = .91 * distance
		}
		ring := make([]maths.Vec, sides)
		for j := range ring {
			angle := fullTurn * float64(j) / float64(sides)
			sine, cosine := math.Sincos(angle)
			radius := joint.radius * (1 + .034*math.Sin(3*angle+phase))
			ring[j] = joint.centre.Add(radial.Scale(radius * cosine)).Add(side.Scale(radius * sine))
		}
		rings[i] = ring
	}
	return alfaLoft{rings}
}

// One mesh per seed holds all bark, so a surveyed grove can share a
// small family of tree meshes and instance each tree cheaply.
type cherryWoodSkin []alfaLoft

// skin is every bough's surface at the cut, in one batch.
func (wood cherryWoodSkin) skin(fine cut) surface {
	var all surface
	for _, bough := range wood {
		all = append(all, bough.skin(fine)...)
	}
	return all
}

// normals are the bark's creased normals.
func (cherryWoodSkin) normals(skin surface) [][3]maths.Vec {
	return geometry.Creased(skin)
}

// gardenDirection is the level unit direction at an angle about the
// vertical, from the x axis toward z.
func gardenDirection(angle float64) maths.Vec {
	sin, cos := math.Sincos(angle)
	return maths.V(cos, 0, sin)
}

// The petal tips form a shallow cup. The narrow waist between each pair
// of tips keeps individual flowers legible in the near tree.
func gardenFlower(dst surface, centre, normal maths.Vec, radius float64, petals int, phase float64) surface {
	u := normal.Cross(maths.YAxis)
	if u.Len() < .1 {
		u = normal.Cross(maths.XAxis)
	}
	u = u.Unit()
	v := normal.Cross(u)
	radii := [4]float64{.57, .885, 1, .885}
	n := petals * len(radii)
	rings := make([][]maths.Vec, 2)
	for i := range n {
		az := phase + fullTurn*float64(i)/float64(n)
		r := radius * radii[i%len(radii)]
		loc := centre.Add(u.Scale(r * math.Cos(az))).Add(v.Scale(r * math.Sin(az)))
		rings[0] = append(rings[0], loc.Add(normal.Scale(r*.12)))
		rings[1] = append(rings[1], loc.Add(normal.Scale(r*.12-radius*.045)))
	}
	return append(dst, geometry.Loft[face](rings)...)
}

// basinMeadow is a tile of the basin's lawn: bladed grass with scattered
// dandelions and clover.
type basinMeadow struct{}

// The meadow's material slots: three grass tones, the dandelion leaves,
// the dandelions' rays and disks, and the clover.
const (
	grassBright slot = iota
	grassShade
	grassStraw
	grassLeaves
	dandelionYellow
	dandelionGold
	cloverBloom
)

// made is the meadow tile at the quick detail.
func (basinMeadow) made(from seed) (good, error) {
	return basinMeadow{}.madeAt(from, "quick")
}

// madeAt is the meadow tile at a detail: more cells close, fewer and
// wider as a hull, and flowers on all but the hull.
func (basinMeadow) madeAt(from seed, detail string) (good, error) {
	plant := good{dressed: basinGrassColours()}
	plant.dressed[grassLeaves] = plain("dandelion leaves and stems", .077, .168, .035)
	plant.dressed[dandelionYellow] = plain("golden ray florets", .90, .56, .026)
	plant.dressed[dandelionGold] = plain("orange disk florets", .73, .30, .016)
	plant.dressed[cloverBloom] = plain("pale clover florets", .63, .60, .51)
	cells, width := 20, 2.4
	if detail == "demo" {
		cells = 34
	}
	if detail == "hull" {
		cells, width = 13, 5.4
	}
	spacing := width / float64(cells)
	var sides [7]surface
	for x := range cells {
		for z := range cells {
			index := x*cells + z
			centre := maths.V(spacing*(float64(x)+from.draw(0, index, 0))-width/2,
				-.056, spacing*(float64(z)+from.draw(0, index, 1))-width/2)
			angle := fullTurn * from.draw(0, index, 2)
			length := .089 + .106*from.draw(0, index, 3)
			for blade := range 4 {
				dir := gardenDirection(angle + float64(blade)*1.81)
				base := centre.Add(dir.Scale(float64(blade) * min(.019, spacing*.24)))
				edge := dir.Cross(maths.YAxis).Scale(.0041)
				mid := base.Add(dir.Scale(.026)).Add(maths.V(0, length*.64, 0))
				tip := mid.Add(dir.Scale(.044 + .050*from.draw(2, index, blade+4))).Add(maths.V(0, length*.36, 0))
				slot := min(2, int(from.draw(2, index, blade)*2.42))
				sides[slot] = grassBlade(sides[slot], base, mid, tip, edge)
			}
		}
	}
	// A low number of dispersed parent plants produces local flower patches.
	// A quarter of the tiles have no flowering plants at all.
	if detail != "hull" && from.draw(6, 0, 0) > .25 {
		count := 1 + int(6*math.Pow(from.draw(6, 0, 1), 2))
		centre := maths.V(.8*from.swing(6, 0, 2), 0, .8*from.swing(6, 0, 3))
		for i := range count {
			root := centre.Add(gardenDirection(fullTurn * from.draw(7, i, 0)).Scale(.39 * from.draw(7, i, 1)))
			head := root.Add(maths.V(.014, .116+.085*from.draw(7, i, 2), .012))
			for j := range 8 {
				out := gardenDirection(fullTurn * (float64(j) + .26*from.swing(8, i, j)) / 8)
				sides[grassLeaves] = grassBlade(sides[grassLeaves], root,
					root.Add(out.Scale(.047)).Add(maths.V(0, .028, 0)),
					root.Add(out.Scale(.105)).Add(maths.V(0, .055, 0)), out.Cross(maths.YAxis).Scale(.011))
			}
			sides[grassLeaves] = grassBlade(sides[grassLeaves], root, root.Add(head).Scale(.5), head, maths.XAxis.Scale(.0027))
			tilt := gardenDirection(fullTurn * from.draw(7, i, 3)).Scale(.45).Add(maths.YAxis).Unit()
			sides[dandelionYellow] = gardenFlower(sides[dandelionYellow], head, tilt, .023, 13, 0)
			sides[dandelionGold] = gardenFlower(sides[dandelionGold], head.Add(tilt.Scale(.003)), tilt, .010, 9, .25)
		}
	}
	if detail != "hull" && from.draw(10, 0, 0) > .58 {
		centre := maths.V(.83*from.swing(10, 0, 1), 0, .83*from.swing(10, 0, 2))
		for i := range 4 {
			root := centre.Add(gardenDirection(fullTurn * from.draw(10, i, 3)).Scale(.21 * from.draw(10, i, 4)))
			head := root.Add(maths.V(.003, .077+.04*from.draw(10, i, 5), 0))
			sides[grassLeaves] = grassBlade(sides[grassLeaves], root, root.Add(head).Scale(.5), head, maths.XAxis.Scale(.002))
			sides[cloverBloom] = gardenFlower(sides[cloverBloom], head, maths.YAxis, .011, 7, .12*float64(i))
		}
	}
	for i, shapes := range sides {
		if len(shapes) > 0 {
			plant.parts = append(plant.parts, part{shape: gardenSkin(shapes), space: maths.Local(), of: slot(i)})
		}
	}
	return plant, nil
}

// grassBlade is one blade lofted from its root through a bend to its
// tip, narrowing as it goes, with a little thickness.
func grassBlade(shapes surface, root, bend, tip, width maths.Vec) surface {
	thick := width.Scale(.21)
	up := width.Cross(tip.Sub(root)).Unit().Scale(thick.Len())
	points := func(at, edge maths.Vec) []maths.Vec {
		return []maths.Vec{at.Sub(edge), at.Add(up), at.Add(edge), at.Sub(up)}
	}
	rings := [][]maths.Vec{points(root, width), points(bend, width.Scale(.69)), points(tip, width.Scale(.07))}
	return append(shapes, geometry.Loft[face](rings)...)
}
