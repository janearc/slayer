// Package grasses makes grass as blades: a sward is made once as a few
// tufts, each a shared mesh for each colour of blade, and stood on the
// ground about a camera, a tuft to a cell, where its cell and its seed
// put it and upright on the ground under it.
package grasses

//go:generate sh mocks/generate.sh

import (
	"errors"
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/mesh"
)

// the numbers a sward's tufts are made by
const (
	// bladesPerTuft is how many blades a tuft holds; the tuft is what is
	// placed, so a sward's cells are as wide as holds one tuft's blades.
	// Picked: few enough tufts that a reach of twenty metres places tens
	// of thousands, many enough blades that each cell reads as turf.
	bladesPerTuft = 24
	// tussockTufts is how many tufts' blades a tussock holds. Picked.
	tussockTufts = 3
	// tuftKinds and tussockKinds are how many different tufts and
	// tussocks are made, each from its own draws. Picked: enough that no
	// repeat reads across a field.
	tuftKinds    = 12
	tussockKinds = 4
	// footReach is the most, metres, a blade roots from its tuft's middle,
	// tuft or tussock, whatever the density: only the middle is found on
	// the drawn ground, so the reach bounds how far the ground under a
	// root can stray from the tuft's tangent. Picked: a tuft's crown.
	footReach = 0.035
	// sink is how far, metres, a blade runs on into the ground under its
	// root, so ground that bends under a tuft laid on its tangent leaves
	// no blade standing in the air. Picked over what session's
	// TestSwardStandsOnTheDrawnGround measures on made ground.
	sink = 0.02
	// MostTufts is the most tufts a sward may stand: a reach's whole disc
	// at the sward's density. It bounds the cells walked, the rays cast
	// and the members held. Picked: twice the distillery proof's disc.
	MostTufts = 600000
	// bendRise is how high up a blade its bend is, as a share of its tip's
	// height, and bendOut how far out, as a share of the tip's lean: a
	// blade rises before it arches. Picked, after the basin meadow's.
	bendRise = 0.64
	bendOut  = 0.3
	// leastRise is the least a blade's tip stands above its root, as a
	// share of its length. Picked: a blade bent all the way still stands.
	leastRise = 0.3
	// widthStray is how far a blade's width strays either side of the
	// sward's, as a share of it. Picked.
	widthStray = 0.3
	// tussockFoot is how far from its middle a tussock's blades root, as
	// a share of its height, up to footReach. Picked: a tussock's foot is
	// narrower than it is tall.
	tussockFoot = 0.25
	// tussockLean is the least a tussock's blades lean out from its
	// middle, as a share of their length. Picked: a tussock arches open.
	tussockLean = 0.3
	// tussockTwist is the most, in radians, a tussock blade's heading
	// strays from straight out of the tussock's middle. Picked.
	tussockTwist = 0.4
)

// the numbers a blade's skin is lofted by, the basin meadow's own
const (
	// bladeThickness is a blade's thickness as a share of its width.
	bladeThickness = 0.21 // picked
	// bendWidth and tipWidth are a blade's width at its bend and at its
	// tip as shares of its width at its foot.
	bendWidth = 0.69 // picked
	tipWidth  = 0.07 // picked
)

// the numbers of the arithmetic
const (
	half     = 0.5         // defined: the middle of a span
	fullTurn = 2 * math.Pi // defined: a whole turn, in radians
)

// which draw of a blade a number is for
const (
	drawAcross  = iota // where across its tuft a blade roots
	drawAlong          // where along its tuft a blade roots
	drawHeight         // how far its height strays
	drawLean           // how far it leans
	drawHeading        // which way it leans
	drawWidth          // how far its width strays
	drawDry            // whether it is straw
	drawColour         // which living colour it is
)

// the realms a sward's draws are made in, so the draws of a tuft's blades
// and of the ground's cells are not one another's
const (
	tuftRealm = 1 // defined: a tuft's blades
	cellRealm = 2 // defined: the ground's cells
)

// ErrSward is the refusal of a sward that cannot be made: one with no
// height, width, density or reach, no colour, heights that stray to
// none, or more tufts than MostTufts.
var ErrSward = errors.New("grasses: a sward needs a height, a width, " +
	"a density and a reach, each more than none, a colour, a spread " +
	"from none up to but not a whole, and no more tufts than MostTufts")

// Sward is grass as a set says it. Heights and widths are metres, shares
// nought to one.
type Sward struct {
	// Height is a blade's middle height, and Spread how far heights
	// stray either side of it, as a share of it.
	Height, Spread float64
	// Width is a blade's middle width at its foot.
	Width float64
	// Density is how many blades stand on a square metre the surface
	// wholly holds.
	Density float64
	// Bend is the most a blade's tip leans out from over its root, as a
	// share of its length.
	Bend float64
	// Colours are the living blades' colours, each as often as the rest.
	Colours []maths.Light
	// Dry is the share of blades that are straw, of colour Straw.
	Dry   float64
	Straw maths.Light
	// Tussocks is the share of tufts that are tussocks, and TussockHeight
	// a tussock's middle height.
	Tussocks, TussockHeight float64
	// Near is how far from the eye, metres, tufts stand.
	Near float64
	// Seed is the number every draw is made from.
	Seed uint64
}

// tuft is one tuft as made, in its own space: up is y, the ground is the
// plane y = 0 and the tuft's middle is over the origin. skins holds its
// faces by slot, the living colours then the straw, and roots where each
// blade meets the ground.
type tuft struct {
	skins [][][3]maths.Vec
	roots []maths.Vec
}

// bladeShape is one blade as drawn: where its skin starts under the
// ground, where it meets the ground, its bend and tip, half its width
// across it at its foot, and its slot.
type bladeShape struct {
	foot, root, bend, tip, width maths.Vec
	slot                         int
}

// Blade is one blade lofted from its foot through a bend to its tip, on a
// skin: narrowing as it goes, with a little thickness. width is half its
// breadth at the foot, across it.
func Blade[F geometry.Triangle](skin []F, foot, bend, tip,
	width maths.Vec) []F {
	thick := width.Scale(bladeThickness)
	up := width.Cross(tip.Sub(foot)).Unit().Scale(thick.Len())
	points := func(at, edge maths.Vec) []maths.Vec {
		return []maths.Vec{at.Sub(edge), at.Add(up), at.Add(edge),
			at.Sub(up)}
	}
	rings := [][]maths.Vec{points(foot, width),
		points(bend, width.Scale(bendWidth)),
		points(tip, width.Scale(tipWidth))}
	return append(skin, geometry.Loft[F](rings)...)
}

// sayable is whether the sward can be made.
func (sward Sward) sayable() bool {
	return sward.Height > 0 && sward.Width > 0 && sward.Density > 0 &&
		sward.Near > 0 && len(sward.Colours) > 0 && sward.Spread >= 0 &&
		sward.Spread < 1 && Tufts(sward.Density, sward.Near) <= MostTufts
}

// Tallest is the most a blade of the sward stands: its height, or its
// tussocks' where it has any and they are taller, strayed up as far as
// the spread lets it.
func (sward Sward) Tallest() float64 {
	tall := sward.Height
	if sward.Tussocks > 0 {
		tall = max(tall, sward.TussockHeight)
	}
	return tall * (1 + sward.Spread)
}

// Tufts is how many tufts a sward of a density, blades a square metre the
// surface wholly holds, stands within a reach in metres at most: the
// reach's whole disc of cells, each a tuft. It is what MostTufts bounds.
func Tufts(density, near float64) float64 {
	return math.Pi * near * near * density / bladesPerTuft
}

// cell is how wide a cell of the ground is, metres: as wide as holds one
// tuft's blades at the sward's density.
func (sward Sward) cell() float64 {
	return math.Sqrt(bladesPerTuft / sward.Density)
}

// slots is how many colours of blade the sward has: its living colours,
// then its straw.
func (sward Sward) slots() int { return len(sward.Colours) + 1 }

// seedOf is the sward's seed for one realm of its draws.
func (sward Sward) seedOf(realm uint64) uint64 {
	return noise.Mix(sward.Seed + realm*noise.Golden)
}

// tufts makes the sward's tufts: the plain ones, then the tussocks where
// the sward has any.
func (sward Sward) tufts() []tuft {
	made := make([]tuft, 0, tuftKinds+tussockKinds)
	for kind := range tuftKinds {
		made = append(made, sward.tuft(kind, false))
	}
	if sward.Tussocks > 0 {
		for kind := range tussockKinds {
			made = append(made, sward.tuft(tuftKinds+kind, true))
		}
	}
	return made
}

// tuft makes one tuft or tussock, its kind numbering its draws.
func (sward Sward) tuft(kind int, tussock bool) tuft {
	made := tuft{skins: make([][][3]maths.Vec, sward.slots())}
	count := bladesPerTuft
	if tussock {
		count *= tussockTufts
	}
	for blade := range count {
		shape := sward.blade(kind, blade, tussock)
		made.skins[shape.slot] = Blade(made.skins[shape.slot], shape.foot,
			shape.bend, shape.tip, shape.width)
		made.roots = append(made.roots, shape.root)
	}
	return made
}

// blade draws one blade of a tuft: where it roots, how long it is, which
// way and how far it leans, how wide it is and its colour.
func (sward Sward) blade(kind, blade int, tussock bool) bladeShape {
	seed := sward.seedOf(tuftRealm)
	draw := func(which int) float64 {
		return noise.Hash3(seed, int64(kind), int64(blade), int64(which))
	}
	tall, root, heading, lean := sward.Height, sward.plainRoot(draw),
		fullTurn*draw(drawHeading), sward.Bend*draw(drawLean)
	if tussock {
		tall, root, heading, lean = sward.tussockBlade(draw)
	}
	length := tall * (1 + sward.Spread*(2*draw(drawHeight)-1))
	lean = min(lean, 1)
	out := maths.V(math.Cos(heading), 0, math.Sin(heading))
	rise := length * max(math.Sqrt(1-lean*lean), leastRise)
	tip := root.Add(out.Scale(length * lean)).Add(maths.YAxis.Scale(rise))
	bend := root.Add(out.Scale(length * lean * bendOut)).
		Add(maths.YAxis.Scale(rise * bendRise))
	foot := root.Sub(bend.Sub(root).Scale(sink / bend.Y))
	wide := sward.Width * half * (1 + widthStray*(2*draw(drawWidth)-1))
	return bladeShape{foot: foot, root: root, bend: bend, tip: tip,
		width: out.Cross(maths.YAxis).Unit().Scale(wide),
		slot:  sward.slotOf(draw)}
}

// plainRoot is where a plain tuft's blade roots: anywhere in a disc half
// its cell wide, or footReach where that is less.
func (sward Sward) plainRoot(draw func(int) float64) maths.Vec {
	return rootIn(min(sward.cell()*half, footReach), draw)
}

// rootIn is a root drawn evenly over a disc of a radius about the middle.
func rootIn(radius float64, draw func(int) float64) maths.Vec {
	reach := radius * math.Sqrt(draw(drawAcross))
	around := fullTurn * draw(drawAlong)
	return maths.V(reach*math.Cos(around), 0, reach*math.Sin(around))
}

// tussockBlade is a tussock's blade: its middle height, where it roots
// in the tussock's foot, and its heading and lean, out from the middle.
func (sward Sward) tussockBlade(draw func(int) float64) (tall float64,
	root maths.Vec, heading, lean float64) {
	root = rootIn(min(sward.TussockHeight*tussockFoot, footReach), draw)
	around := math.Atan2(root.Z, root.X)
	heading = around + tussockTwist*(2*draw(drawHeading)-1)
	return sward.TussockHeight, root, heading,
		tussockLean + sward.Bend*draw(drawLean)
}

// slotOf is a blade's slot: the straw's where its draw falls in the dry
// share, and otherwise one of the living colours, each as often.
func (sward Sward) slotOf(draw func(int) float64) int {
	if draw(drawDry) < sward.Dry {
		return len(sward.Colours)
	}
	return int(draw(drawColour) * float64(len(sward.Colours)))
}

// meshes is each tuft's skin for each slot as a mesh, or nil where the
// tuft has no blade of that slot.
func meshes(tufts []tuft) ([][]*mesh.Mesh, error) {
	made := make([][]*mesh.Mesh, len(tufts))
	for kind, each := range tufts {
		made[kind] = make([]*mesh.Mesh, len(each.skins))
		for slot, skin := range each.skins {
			kept := withArea(skin)
			if len(kept) == 0 {
				continue
			}
			var err error
			made[kind][slot], err = geometry.FaceMesh(kept, nil)
			if err != nil {
				return nil, err
			}
		}
	}
	return made, nil
}

// withArea is a skin without its faces that have no area: they cover
// nothing, and a mesh refuses them.
func withArea(skin [][3]maths.Vec) [][3]maths.Vec {
	kept := make([][3]maths.Vec, 0, len(skin))
	for _, face := range skin {
		if geometry.HasArea(face) {
			kept = append(kept, face)
		}
	}
	return kept
}
