package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/plants/flowering"
	"github.com/janearc/slayer/maths"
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
)

type floweringPlant struct {
	good
	meshes [4]surface
}

func (kind floweringSpecimen) made(from seed) (good, error) {
	colours := [5]maths.Light{maths.RGB(.30, .20, .66), maths.RGB(.52, .30, .69), maths.RGB(.92, .135, .34),
		maths.RGB(.96, .82, .56), maths.RGB(.94, .876, .81)}
	colour := colours[kind]
	p := floweringPlant{good: good{dressed: looks{
		flowerWood:   plain("wood and floral stems", .13, .092, .057),
		flowerLeaf:   plain("leaves", .092, .224, .061),
		flowerPetal:  plain("corolla and tepals", colour.R, colour.G, colour.B),
		flowerThroat: plain("throat, banner or pollen", .92, .69, .34),
	}}}
	switch kind {
	case jacaranda:
		p.jacaranda(from)
	case wisteria:
		p.dressed[flowerThroat] = plain("pale wisteria banners", .74, .53, .84)
		p.wisteria(from)
	case azalea:
		p.azalea(from)
	case brugmansia:
		p.brugmansia(from)
	case starMagnolia:
		p.magnolia(from)
	}
	for role, faces := range p.meshes {
		if len(faces) > 0 {
			var shape form = gardenSkin(faces)
			if slot(role) != flowerThroat {
				shape = botanicalSkin(faces)
			}
			p.parts = append(p.parts, part{shape: shape, space: maths.Local(), of: slot(role)})
		}
	}
	return p.good, nil
}

func (p *floweringPlant) limb(radius float64, points ...maths.Vec) {
	joints := make([]woodJoint, len(points))
	for i, point := range points {
		joints[i] = woodJoint{point, radius * (1 - .83*float64(i)/float64(len(points)-1))}
	}
	p.meshes[flowerWood] = append(p.meshes[flowerWood], cherryBough(7, joints...).skin(cut{})...)
}

func (p *floweringPlant) stem(a, b maths.Vec, radius float64) {
	p.meshes[flowerWood] = flowering.Spindle[face](p.meshes[flowerWood], a, b, radius)
}

func (p *floweringPlant) flat(role slot, a, away, normal maths.Vec, length, width, curl, notch float64) {
	f := flowering.At(a, normal, 0)
	f.Across = away.Sub(f.Axis.Scale(away.Dot(f.Axis))).Unit()
	f.Side = f.Axis.Cross(f.Across)
	p.meshes[role] = flowering.Petal[face](p.meshes[role], f, length, width, curl, notch)
}

func (p *floweringPlant) cup(at, axis maths.Vec, length, radius, spin float64) {
	f := flowering.At(at, axis, spin)
	p.meshes[flowerPetal] = flowering.Cup[face](p.meshes[flowerPetal], f, length, radius, 5)
}

func (p *floweringPlant) jacaranda(from seed) {
	fork := maths.V(.21, 2.44, 0)
	p.limb(.27, maths.V(0, -.05, 0), maths.V(-.2, 1.5, .1), fork)
	for i := range 11 {
		a := fullTurn * (float64(i) + .36*from.swing(1, i, 0)) / 11
		out := gardenDirection(a)
		bend := fork.Add(out.Scale(1.46)).Add(maths.V(0, 1.71, 0))
		top := bend.Add(out.Scale(.78 + 1.44*from.draw(1, i, 1))).Add(maths.V(0, 1.3+2.02*from.draw(1, i, 2), 0))
		p.limb(.11, fork, bend, top)
		for j := range 10 {
			at := bend.Add(top.Sub(bend).Scale(.20 + .80*float64(j)/10))
			dir := gardenDirection(a + 2.4*float64(j))
			twig := at.Add(dir.Scale(.68)).Add(maths.V(0, .40, 0))
			p.stem(at, twig, .0105)
			p.stem(twig, twig.Add(dir.Scale(.56)).Add(maths.V(0, .43, 0)), .0041)
			for k := range 5 {
				rachis := twig.Add(dir.Scale(.13 * float64(k))).Add(maths.V(0, .095*float64(k), 0))
				for n := range 4 {
					side := gardenDirection(a + float64(n)*math.Pi*.5 + .4)
					bloom := rachis.Add(side.Scale(.096 + .06*from.draw(j, k, n)))
					p.stem(rachis, bloom, .0011)
					for flower := range 3 {
						tip := bloom.Add(side.Cross(maths.YAxis).Scale(.023 * float64(flower-1)))
						if flower != 1 {
							p.stem(bloom, tip, .0009)
						}
						p.cup(tip, side.Add(maths.YAxis.Scale(.45+.16*float64(flower))), .046, .019, float64(n))
					}
				}
			}
			if j%3 == 0 {
				for s := range 6 {
					leaflet := twig.Add(dir.Scale(.036 * float64(s)))
					for _, hand := range []float64{-1, 1} {
						p.flat(flowerLeaf, leaflet, dir.Cross(maths.YAxis).Scale(hand).Add(dir.Scale(.35)), maths.YAxis, .059, .015, .005, 0)
					}
				}
			}
		}
	}
}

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
