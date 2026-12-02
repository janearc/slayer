package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/plants/flowering"
	"github.com/janearc/slayer/maths"
)

// The flower parts past the three petal tints: the calyx and pedicels,
// and the anthers and filaments.
const (
	cherryCalyx  = 3
	cherryAnther = 4
)

// cherrySurfaces are a Yoshino's flower surfaces: three petal tints, the
// calyx and the anthers.
type cherrySurfaces [5]surface

// cherryFinishes are the Yoshino's bark and flower materials.
func cherryFinishes() looks {
	return looks{
		cherryBark:                 plain("Yoshino bark", .11, .073, .056),
		cherryWhite:                plain("ivory Yoshino petal", .95, .875, .865),
		cherryBlush:                plain("blush Yoshino petal", .95, .70, .75),
		cherryPink:                 plain("pink Yoshino petal base", .78, .44, .50),
		cherryWhite + cherryCalyx:  plain("Yoshino pedicels and calyx", .29, .31, .115),
		cherryWhite + cherryAnther: plain("Yoshino pollen and filaments", .86, .62, .24),
	}
}

// dress gives the plant a part for each flower surface that has faces,
// the petals and calyx creased when smooth.
func (flowers *cherrySurfaces) dress(plant *good, smooth bool) {
	for i, shapes := range flowers {
		if len(shapes) > 0 {
			var mesh form = gardenSkin(shapes)
			if smooth && i <= cherryCalyx {
				mesh = botanicalSkin(shapes)
			}
			plant.parts = append(plant.parts, part{shape: mesh, space: maths.Local(), of: cherryWhite + slot(i)})
		}
	}
}

// bloom is one flower of a diameter in a tint: a corolla, or close up
// its petals, calyx lobes and stamens one by one.
func (flowers *cherrySurfaces) bloom(f flowering.Frame, diameter float64, tint int, detailed, compact bool) {
	r := diameter * .5
	if !detailed {
		if compact {
			flowers[tint] = flowering.CompactCorolla[face](flowers[tint], f, r, 5)
		} else {
			flowers[tint] = flowering.Corolla[face](flowers[tint], f, r, 5)
		}
		return
	}
	for i := range 5 {
		a := fullTurn * float64(i) / 5
		at := flowering.At(f.Radial(.093*r, a, 0), f.Axis, 0)
		at.Across = f.Radial(1, a, 0).Sub(f.Centre)
		at.Side = at.Axis.Cross(at.Across)
		flowers[tint] = flowering.DetailedPetal[face](flowers[tint], at, .93*r, .79*r, .27*r, .16)
		// Five small calyx lobes sit below the petals.
		at.Centre = at.Centre.Sub(f.Axis.Scale(.10 * r))
		flowers[cherryCalyx] = flowering.Petal[face](flowers[cherryCalyx], at, .31*r, .16*r, -.16*r, 0)
	}
	for i := range 20 {
		a := float64(i) * 2.39996
		reach := r * (.12 + .24*float64(i%5)/4)
		height := r * (.32 + .19*float64(i%4)/3)
		start, end := f.Radial(.1*reach, a, 0), f.Radial(reach, a, height)
		flowers[cherryAnther] = flowering.Spindle[face](flowers[cherryAnther], start, end, .010*r)
		flowers[cherryAnther] = flowering.Spindle[face](flowers[cherryAnther], end, end.Add(f.Axis.Scale(.062*r)), .032*r)
	}
	flowers[cherryCalyx] = flowering.Spindle[face](flowers[cherryCalyx], f.Centre, f.Centre.Add(f.Axis.Scale(.53*r)), .031*r)
}

// umbel is one umbel of the seeded number of flowers.
func (flowers *cherrySurfaces) umbel(from seed, base, axis maths.Vec, wood, detailed bool, coverage float64) {
	flowers.umbelFlowers(from, base, axis, wood, detailed, coverage, yoshinoUmbelCount(from))
}

// yoshinoUmbelCount gives the number of flowers carried by one umbel.
func yoshinoUmbelCount(from seed) int {
	return 3 + int(from.draw(1, 0, 1)*2)
}

// crownUmbels retains the original spray and gives three surrounding
// sprays the same flower count, with independently varied petals.
func (flowers *cherrySurfaces) crownUmbels(from seed, base, axis maths.Vec, wood, detailed bool, coverage float64, stem func(maths.Vec)) {
	count := yoshinoUmbelCount(from)
	flowers.umbelFlowers(from, base, axis, wood, detailed, coverage, count)
	rotation := fullTurn * from.draw(7, 0, 0)
	for i := range 3 {
		replica := from.sprout(8, i)
		angle := rotation + fullTurn*float64(i)/3 + .32*replica.swing(0, 0, 0)
		offset := gardenDirection(angle).Scale(.085 + .083*replica.draw(0, 0, 1))
		offset = offset.Add(maths.V(0, .095*replica.swing(0, 0, 2), 0))
		tip := base.Add(offset)
		if wood {
			stem(tip)
		}
		normal := axis.Add(offset.Unit().Scale(.33)).Unit()
		flowers.umbelFlowers(replica, tip, normal, wood, false, coverage, count)
	}
}

// umbelFlowers stages the given number of flowers around one spray.
func (flowers *cherrySurfaces) umbelFlowers(from seed, base, axis maths.Vec, wood, detailed bool, coverage float64, count int) {
	f := flowering.At(base, axis, fullTurn*from.draw(1, 0, 0))
	for i := range count {
		a := fullTurn * (float64(i) + .37*from.swing(2, i, 0)) / float64(count)
		tip := f.Radial(.020+.031*from.draw(2, i, 1), a, .023+.030*from.draw(2, i, 2))
		normal := tip.Sub(base).Unit().Add(axis).Unit()
		if wood {
			flowers[cherryCalyx] = flowering.Spindle[face](flowers[cherryCalyx], base, tip, .00065)
		}
		flowers.bloom(flowering.At(tip, normal, fullTurn*from.draw(2, i, 3)), coverage*(.038+.015*from.draw(2, i, 4)),
			bloomColour(from.draw(2, i, 5)), detailed, !wood)
	}
}

// yoshinoBlossom is one close umbel of Yoshino flowers on its stem.
type yoshinoBlossom struct{}

// made is the umbel, each flower in its full anatomy.
func (yoshinoBlossom) made(from seed) (good, error) {
	plant := good{dressed: cherryFinishes()}
	var flowers cherrySurfaces
	root := maths.V(0, .018, 0)
	flowers[cherryCalyx] = flowering.Spindle[face](flowers[cherryCalyx], maths.V(-.035, 0, 0), root, .0023)
	flowers.umbel(from, root, maths.V(.12, .85, -.35).Unit(), true, true, 1)
	flowers.dress(&plant, true)
	return plant, nil
}

// fallenCherryPetals is a tile of Yoshino petals on the ground.
type fallenCherryPetals struct{}

// The fallen-petal tile's drift: its pockets, the farthest a pocket's
// middle lies from the tile's, and the widest a pocket spreads, in
// metres. Authored.
const (
	tilePetalPockets = 9   // pockets of petals on one tile
	tilePetalReach   = .62 // metres from the tile's middle
	tilePetalSpread  = .22 // metres, the widest a pocket spreads
)

// made is one tile of fallen Yoshino petals.
func (fallenCherryPetals) made(from seed) (good, error) {
	plant := good{dressed: cherryFinishes()}
	var flowers cherrySurfaces
	flowers.drift(from, tilePetalPockets, tilePetalReach, tilePetalSpread)
	flowers.dress(&plant, true)
	return plant, nil
}

// drift lays fallen petals in pockets about the middle. Seeded drifts
// have a sparse skirt, with tighter pockets of petals where wind or a
// crown overhead concentrates the fall: each pocket's middle lies within
// reach, and its petals within spread of it.
func (flowers *cherrySurfaces) drift(from seed, pockets int,
	reach, spread float64) {
	for pocket := range pockets {
		x, z := reach*from.swing(4, pocket, 0), reach*from.swing(4, pocket, 1)
		n := 49 + int(66*from.draw(4, pocket, 2))
		axis := maths.V(.11*from.swing(4, pocket, 3), 1, .11*from.swing(4, pocket, 4)).Unit()
		for i := range n {
			draw := from.sprout(pocket, i)
			spin := fullTurn * draw.draw(0, 0, 0)
			out := spread * math.Sqrt(draw.draw(0, 0, 1))
			at := maths.V(x+out*math.Cos(spin), .003+.008*draw.draw(0, 0, 2), z+out*math.Sin(spin))
			f := flowering.At(at, axis, fullTurn*draw.draw(0, 0, 3))
			i := bloomColour(draw.draw(0, 0, 4))
			flowers[i] = flowering.Petal[face](flowers[i], f, .012+.011*draw.draw(0, 0, 5), .012, .004, .18)
		}
	}
}
