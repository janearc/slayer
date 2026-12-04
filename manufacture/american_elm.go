package manufacture

import (
	"github.com/janearc/slayer/maths"
)

// americanElm is the open-grown American elm in summer leaf, in autumn
// colour, or bare. A staged elm keeps the look of its leaf stage too; one
// with none is drawn as these three always were.
type americanElm struct {
	autumn, bare bool
	look         *stageLook
}

// elmReused is the elm drawn at each leaf stage the elm rows already
// draw: american-elm-bare, american-elm and american-elm-autumn.
var elmReused = map[string]americanElm{LeafDormant: {bare: true},
	LeafFull: {}, LeafColouring: {autumn: true}}

// elmBud is the authored colour of the elm's swelling buds, a chestnut
// brown picked by eye.
var elmBud = leafColour{"swelling elm buds", .29, .19, .11}

// The elm's authored litter: the row of its seed the fallen leaves are
// drawn from, past the rows its limbs draw, and their full length, that
// of its crown's leaves.
const (
	elmLitterRow    = 90  // the seed row of the fallen leaves
	elmLitterLength = .14 // metres, a fallen leaf's full length
	elmKeepDraw     = 7   // the draw that keeps a leaf on a thinning crown
)

// at is the elm at a leaf stage: a stage an elm row draws is that row;
// another keeps its look, in autumn colours if its palette is. The
// elm's flowers are not drawn.
func (americanElm) at(stage TreeStage) (maker, error) {
	if err := flowerless(stage); err != nil {
		return nil, err
	}
	if reused, found := elmReused[stage.Leaves]; found {
		return reused, nil
	}
	look := lookAt(stage)
	return americanElm{autumn: look.palette == paletteAutumn, look: look}, nil
}

// foliage is the American elm's: deciduous, its flowers not drawn.
func (americanElm) foliage() Foliage {
	return Foliage{Species: elmSpecies, Deciduous: true}
}

// elmRole is the colour role of an elm leaf of a tone: three greens
// evenly, or in autumn mostly gold, some copper and the last few russet.
func elmRole(autumn bool, tone float64) int {
	role := int(tone * 3)
	if autumn {
		role = int(tone * 1.55)
		if tone >= .86 {
			role = 2
		}
	}
	return role
}

// holds is whether a leaf, by its seed and its number, is on the elm's
// crown: every leaf of an unstaged elm, a share of a staged one's.
func (elm americanElm) holds(leafSeed seed, leaf int) bool {
	return elm.look.keeps(leafSeed.draw(1, leaf, elmKeepDraw))
}

// role is the colour role of one of the elm's leaves by its tone; a
// staged elm in bud has the one role, its bud colour.
func (elm americanElm) role(tone float64) int {
	if elm.look.budding() {
		return 0
	}
	return elmRole(elm.autumn, tone)
}

// made is the elm at the quick detail.
func (elm americanElm) made(from seed) (good, error) {
	return elm.madeAt(from, "quick")
}

// Open-grown American elms carry several arching limbs above a short bole.
func (elm americanElm) madeAt(from seed, detail string) (good, error) {
	object := good{framing: &elmBox, dressed: looks{
		0: plain("ridged gray elm bark", .174, .154, .124),
		1: plain("spring elm leaves", .131, .301, .051),
		2: plain("new elm leaves", .177, .356, .083),
		3: plain("dark elm leaves", .083, .213, .038),
	}}
	if elm.autumn {
		object.dressed[1] = plain("golden elm leaves", .64, .423, .065)
		object.dressed[2] = plain("copper red elm leaves", .52, .119, .038)
		object.dressed[3] = plain("russet elm leaves", .30, .138, .045)
	}
	if elm.look.budding() {
		object.dressed[1] = elmBud.look()
	}
	var wood cherryWoodSkin
	add := func(sides int, path woodPath) {
		wood = append(wood, curvedCherryBough(sides, .35, path))
	}
	height := 12.4 + 3.5*from.draw(0, 0, 0)
	reach := height * (.62 + .083*from.draw(0, 0, 1))
	lean := maths.V(.6*from.swing(0, 0, 2), 0, .6*from.swing(0, 0, 3))
	bole := woodPath{
		{maths.V(0, -.17, 0), .72},
		{maths.V(0, .54, 0).Add(lean.Scale(.05)), .55},
		{maths.V(0, 2.75, 0).Add(lean.Scale(.58)), .435},
		{maths.V(0, 4.46, 0).Add(lean), .265},
		{maths.V(0, 6.15, 0).Add(lean.Scale(1.38)), .091},
	}
	add(15, bole)
	var leaves [3]surface
	branches, leafCount := 10, 43
	if detail == "hull" {
		branches, leafCount = 6, 26
	}
	for limb := range branches {
		pick := from.sprout(1, limb)
		root := bole.at(1+limb%3, .54+.40*pick.draw(0, 0, 0))
		angle := float64(limb)*2.39996 + .32*pick.swing(0, 0, 1)
		out := gardenDirection(angle)
		side := out.Cross(maths.YAxis).Scale(pick.swing(0, 0, 2))
		length := reach * (1.08 - .14*float64(limb%3) - .24*pick.draw(0, 0, 3))
		rise := (height - root.centre.Y) * (.62 + .28*pick.draw(0, 0, 4))
		at := func(x, y, z float64) maths.Vec {
			return root.centre.Add(out.Scale(x * length)).Add(side.Scale(z)).Add(maths.YAxis.Scale(y * rise))
		}
		radius := root.radius * .57
		scaffold := woodPath{
			{root.centre, radius}, {at(.19, .37, .12), radius * .77},
			{at(.46, .68, .67), radius * .49}, {at(.74, .87, .48), radius * .26},
			{at(1, .85, -.23), radius * .077},
		}
		add(11, scaffold)
		for lateral := range 9 {
			branch := pick.sprout(2, lateral)
			root := scaffold.at(lateral/3, .54+.17*float64(lateral%3))
			sign := float64(2*(lateral%2) - 1)
			swing := gardenDirection(angle + sign*(.48+.79*branch.draw(0, 0, 0)))
			run := swing.Scale(1.1 + .95*branch.draw(0, 0, 1))
			penultimate := root.centre.Add(run.Scale(.54)).Add(maths.YAxis.Scale(.54 + .73*branch.draw(0, 0, 2)))
			tip := root.centre.Add(run).Add(maths.YAxis.Scale(.75 + 1.18*branch.draw(0, 0, 3)))
			twig := woodPath{{root.centre, root.radius * .56}, {penultimate, .013}, {tip, .0031}}
			add(7, twig)
			for spray := range 10 {
				leafSeed := branch.sprout(3, spray)
				base := twig.at(spray/5, .13+.18*float64(spray%5)).centre
				aim := gardenDirection(angle + float64(spray)*2.39996).Scale(.42 + .56*leafSeed.draw(0, 0, 0))
				end := base.Add(aim).Add(maths.YAxis.Scale(.42 * leafSeed.swing(0, 0, 1)))
				add(4, woodPath{{base, .0030}, {end, .0008}})
				if elm.bare {
					continue
				}
				for leaf := range leafCount {
					if !elm.holds(leafSeed, leaf) {
						continue
					}
					spin := angle + float64(leaf)*2.39996 + .36*leafSeed.swing(1, leaf, 0)
					dir := gardenDirection(spin)
					share := (float64(leaf) + .36*leafSeed.draw(1, leaf, 1)) / float64(leafCount)
					root := base.Add(end.Sub(base).Scale(share)).Add(dir.Scale(.16 + .39*leafSeed.draw(1, leaf, 2))).
						Add(maths.YAxis.Scale(.48 * leafSeed.swing(1, leaf, 3)))
					length := elm.look.grown(.136 + .016*leafSeed.draw(1, leaf, 4))
					forward := dir.Add(maths.YAxis.Scale(.67 * leafSeed.swing(1, leaf, 5))).Unit()
					role := elm.role(leafSeed.draw(1, leaf, 6))
					leaves[role] = elmLeaf(leaves[role], root, forward, length)
				}
			}
		}
	}
	if elm.look.littered() {
		groundLeaves(leaves[:], from.sprout(elmLitterRow, 0),
			litterReach*reach, elmLitterLength, litterCount(detail),
			func(tone float64) int { return elmRole(true, tone) })
	}
	object.parts = append(object.parts, part{shape: wood, space: maths.Local(), of: 0})
	for i, skin := range leaves {
		if len(skin) > 0 {
			object.parts = append(object.parts, part{shape: gardenSkin(skin), space: maths.Local(), of: slot(i + 1)})
		}
	}
	return object, nil
}

// Elm leaves are pointed, subtly cupped, and wider on one side at the base.
func elmLeaf(skin surface, root, forward maths.Vec, length float64) surface {
	edge := forward.Cross(maths.YAxis).Unit()
	up := edge.Cross(forward)
	point := func(t, breadth, lift float64) maths.Vec {
		return root.Add(forward.Scale(t * length)).Add(edge.Scale(breadth * length)).Add(up.Scale(lift * length))
	}
	tip := point(1, .024, -.11)
	ridge := point(.42, 0, .043)
	rim := [...]maths.Vec{root, point(.20, -.21, 0), point(.34, -.29, -.022),
		point(.55, -.245, -.03), point(.72, -.17, -.06), tip, point(.75, .13, -.06),
		point(.57, .23, -.03), point(.38, .27, -.014), point(.27, .19, 0)}
	for i, vertex := range rim {
		skin = append(skin, face{ridge, vertex, rim[(i+1)%len(rim)]})
	}
	return skin
}
