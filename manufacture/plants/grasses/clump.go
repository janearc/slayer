package grasses

import (
	"errors"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/mesh"
)

// A clump is many blades or shoots from one foot, a metre tall as made: a
// tussock of grass, a rush's stems, a heath's shoots. The set says how
// many, how wide, how wide its foot, how they lean, and their colours; a
// cover scales each clump to the height it draws.

// the numbers a clump is made by
const (
	// clumpRealm is the realm a clump's draws are made in, past a sward's.
	clumpRealm = 3 // defined
	// clumpSpread is how far a blade's length strays either side of the
	// clump's, as a share of it. Picked: a tussock's ragged top.
	clumpSpread = 0.25
	// clumpDome is how much shorter a blade at the edge of the foot is than
	// one at its middle, as a share. Picked: a clump rises to a crown.
	clumpDome = 0.4
	// clumpSink is how far, as a share of the clump's metre, a blade runs
	// on into the ground under its root. Picked: a tussock's base sits in
	// the turf, so a clump on a slope leaves no blade in the air.
	clumpSink = 0.05
	// mostClumpBlades is the most blades a clump may hold. Picked: past a
	// dense tussock's few hundred leaves.
	mostClumpBlades = 2000
)

// ErrClump is the refusal of a clump that cannot be made.
var ErrClump = errors.New("grasses: a clump needs a blade or more, up to " +
	"2000, a width, a foot and a colour, a lean and a bend from none to " +
	"a whole, and a thinning of one or more")

// Clump is many blades from one foot, a metre tall as made. Widths are
// metres at that metre; shares are nought to one.
type Clump struct {
	// Blades is how many blades it holds, and Width a blade's width at
	// its foot.
	Blades int
	Width  float64
	// Foot is how far from the middle a blade roots, as a share of the
	// clump's height.
	Foot float64
	// Lean is the least a blade's tip leans out, as a share of its length,
	// and Bend how much further it may.
	Lean, Bend float64
	// Colours is how many living colours its blades are; Dry is the share
	// that are straw, drawn in the slot after them.
	Colours int
	Dry     float64
	// Seed is the number every draw is made from.
	Seed uint64
}

// Slots is how many colours a clump's blades come in: its living colours,
// then its straw.
func (clump Clump) Slots() int { return clump.Colours + 1 }

// Skins is one clump of a variant as made, a mesh for each slot, or nil
// where no blade is that colour: thinned to its blades over thin, each
// thin times as wide, so a clump seen from far off covers as much.
func (clump Clump) Skins(variant int, thin float64) ([]*mesh.Mesh, error) {
	if !clump.makeable(thin) {
		return nil, ErrClump
	}
	skins := make([][][3]maths.Vec, clump.Slots())
	count := max(1, int(math.Round(float64(clump.Blades)/thin)))
	for blade := range count {
		shape := clump.blade(variant, blade, thin)
		skins[shape.slot] = Blade(skins[shape.slot], shape.foot, shape.bend,
			shape.tip, shape.width)
	}
	made, err := meshes([]tuft{{skins: skins}})
	if err != nil {
		return nil, err
	}
	return made[0], nil
}

// makeable is whether the clump can be made thinned so.
func (clump Clump) makeable(thin float64) bool {
	return clump.Blades > 0 && clump.Blades <= mostClumpBlades &&
		clump.Width > 0 && clump.Foot > 0 && clump.Colours > 0 &&
		clump.Lean >= 0 && clump.Lean <= 1 && clump.Bend >= 0 &&
		clump.Bend <= 1 && clump.Dry >= 0 && clump.Dry <= 1 && thin >= 1
}

// blade draws one blade of a clump: where it roots, out from the middle,
// how long, how far it leans, how wide and its colour.
func (clump Clump) blade(variant, blade int, thin float64) bladeShape {
	realm := uint64(clumpRealm)
	seed := noise.Mix(clump.Seed + realm*noise.Golden)
	draw := func(which int) float64 {
		return noise.Hash3(seed, int64(variant), int64(blade), int64(which))
	}
	root := rootIn(clump.Foot, draw)
	edge := root.Len() / clump.Foot
	length := (1 - clumpDome*edge*edge) *
		(1 + clumpSpread*(2*draw(drawHeight)-1))
	heading := math.Atan2(root.Z, root.X) +
		tussockTwist*(2*draw(drawHeading)-1)
	lean := min(clump.Lean+clump.Bend*draw(drawLean), 1)
	out := maths.V(math.Cos(heading), 0, math.Sin(heading))
	rise := length * max(math.Sqrt(1-lean*lean), leastRise)
	tip := root.Add(out.Scale(length * lean)).Add(maths.YAxis.Scale(rise))
	bend := root.Add(out.Scale(length * lean * bendOut)).
		Add(maths.YAxis.Scale(rise * bendRise))
	foot := root.Sub(bend.Sub(root).Scale(clumpSink / bend.Y))
	wide := clump.Width * thin * half *
		(1 + widthStray*(2*draw(drawWidth)-1))
	return bladeShape{foot: foot, root: root, bend: bend, tip: tip,
		width: out.Cross(maths.YAxis).Unit().Scale(wide),
		slot:  clump.slotOf(draw)}
}

// slotOf is a blade's slot: the straw's where its draw falls in the dry
// share, and otherwise one of the living colours, each as often.
func (clump Clump) slotOf(draw func(int) float64) int {
	if draw(drawDry) < clump.Dry {
		return clump.Colours
	}
	return int(draw(drawColour) * float64(clump.Colours))
}
