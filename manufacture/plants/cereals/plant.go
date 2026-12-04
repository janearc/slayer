package cereals

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

// A plant is made in its own space: up is y, the ground the plane y = 0,
// and its stalk rises from the origin, running on under the ground so it
// stands in ground that slopes or bends under it. Its leaves alternate in
// two ranks along x; a field turns each plant as its row says.

// the slots of colour a plant's skin is cut into, each a colour of its
// profile
const (
	SlotStalk = iota
	SlotDryStalk
	SlotLeaf
	SlotGoldLeaf
	SlotBrownLeaf
	SlotTassel
	SlotDryTassel
	SlotHusk
	SlotDryHusk
	SlotSilk
	SlotDrySilk
	SlotStubble
	Slots
)

// SlotNames is each slot's name, as a profile's colours say it.
var SlotNames = [Slots]string{"stalk", "dry-stalk", "leaf", "gold-leaf",
	"brown-leaf", "tassel", "dry-tassel", "husk", "dry-husk", "silk",
	"dry-silk", "stubble"}

// the levels a plant is drawn at, nearest first
const (
	// Demo draws every part: nodes on the stalk, leaves folded along the
	// midrib and waved at the edge, every tassel branch and silk.
	Demo = iota
	// Quick draws fewer sides and steps, leaves folded and unwaved, a
	// few tassel branches and silks.
	Quick
	// Hull draws the fewest: three-sided stalks and husks, flat leaves of
	// three steps, the tassel's spike alone.
	Hull
	levels
)

// LevelNames is each level's name, as the other kinds name theirs.
var LevelNames = [levels]string{"demo", "quick", "hull"}

// the numbers each level draws a plant with. Picked: demo for a plant a
// few metres off, hull for one past a pixel's worth of its leaves.
const (
	demoSides, quickSides, hullSides       = 8, 5, 3
	demoSteps, quickSteps, hullSteps       = 10, 5, 3
	demoAcross, quickAcross, hullAcross    = 5, 3, 2
	demoBranches, quickBranches, noneDrawn = 1, 0.35, 0
	demoSilks, quickSilks                  = 1, 0.5
	demoSpikelets, quickSpikelets          = 1, 0.35
	demoFlags, quickFlags                  = 1, 1
)

// the points across a leaf, by what they draw
const (
	// flatAcross is a flat strap's two edges; foldedAcross adds the
	// midrib. Defined.
	flatAcross   = 2
	foldedAcross = 3
)

// the numbers of a plant's drawing, not its botany
const (
	// sink is how far, metres, a stalk runs on under the ground below its
	// foot. Picked: a stalk's foot stands under ground sloping 1 in 0.3
	// across it, and under made ground's bends across a few centimetres.
	sink = 0.05
	// shankShare is a shank's radius as a share of its ear's, and
	// silkDroop how far, degrees, a silk bends down by its end. Picked.
	shankShare = 0.3
	silkDroop  = 70
	// flagBend is how far, degrees, a flag bends on down by its tip,
	// flagWidest the share of its length at which it is widest, its foot
	// as wide, and flagDraws the first draw of a flag, past every silk's.
	// Picked.
	flagBend   = 40
	flagWidest = 0.1
	flagDraws  = drawSilk + mostCount
	// flagFurthest is the most, degrees from straight up, a flag leaves
	// the husk at: short of straight down, so the flags of a hanging ear,
	// splayed past it, do not run down one line through the same points
	// and share their edges. Picked.
	flagFurthest = 170
	// spikeletMiddle is where along a spikelet it is thickest and
	// spikeletFoot how thick its foot is, as shares; branchBare the share
	// of a branch, from its foot, that bears no spikelet. Picked.
	spikeletFoot   = 0.5
	spikeletMiddle = 0.5
	branchBare     = 0.1
	// silkSpread is the most, degrees, a silk turns aside from its ear,
	// and drySilk the share of its length a dry silk keeps. Picked.
	silkSpread = 50
	drySilk    = 0.5
	// spikeLean is the most a tassel's spike leans, degrees, spikeTip its
	// tip's radius as a share of its foot's, and spikeSteps the steps it
	// is drawn in. Picked.
	spikeLean  = 6
	spikeTip   = 0.3
	spikeSteps = 3
	// branchFoot is the share of the spike up which its branches stand,
	// branchShare a branch's radius as a share of the spike's, and
	// branchSteps the steps a branch is drawn in. Picked.
	branchFoot  = 0.3
	branchShare = 0.5
	branchSteps = 3
	// bendStray is how far a leaf's bend strays either side of its
	// profile's, as a share, and colourStray how far a ripe leaf's place
	// strays as it browns. Picked.
	bendStray   = 0.1
	colourStray = 0.15
	// stubbleRise is how far from straight up a stubble's leaf leaves its
	// stalk, degrees, and stubbleWidth its width as a share of a grown
	// leaf's. Picked: a dry leaf hanging off a cut stalk.
	stubbleRise  = 70
	stubbleWidth = 0.5
	// silkSteps is the steps a silk is drawn in, and silkSides its sides.
	silkSteps = 3
	silkSides = 3
	// arcPower is how a tassel branch's or a silk's bend gathers along
	// it: toward its end. Picked.
	arcPower = 2
)

// the arithmetic of a plant
const (
	half        = 0.5         // defined: the middle of a span
	twice       = 2           // defined: a span either side of its middle
	fullTurn    = 2 * math.Pi // defined: a whole turn, radians
	quarterTurn = math.Pi / 2 // defined: a quarter turn, radians
	// goldenTurn is the turn between one tassel branch and the next, the
	// golden angle, so no two line up. Defined.
	goldenTurn = math.Pi * (3 - 2.23606797749979)
	// nearlyAlong is how near a way may come to the x axis before a ring
	// about it is laid square to z instead. Picked.
	nearlyAlong = 0.9
)

// huskAt and huskWidth are where along an ear in its husk its rings stand,
// as shares of its length, and how wide each is as a share of its radius:
// a husk wrapped about its shank at its foot, full most of its length and
// drawn in to a blunt twist at its tip, where the flags and silks come
// out. Picked by eye.
var (
	huskAt    = []float64{0, 0.12, 0.45, 0.75, 0.92, 1}
	huskWidth = []float64{0.7, 0.95, 1, 0.92, 0.6, 0.22}
)

// the parts of a plant whose draws are their own
const (
	stalkPart = iota
	tasselPart
	earPart
	firstLeafPart
)

// which draw of a part a number is for
const (
	drawHeight = iota // how far its height strays
	drawTwist         // how far a leaf strays from its rank
	drawBend          // how far a leaf's bend strays
	drawColour        // how far a ripe leaf's browning strays
	drawSecond        // whether a plant has a second ear
	drawPhase         // where along it a leaf's edge waves start
	drawLean          // how far a spike leans
	drawRoll          // which way and how far a leaf twists
	drawSilk          // which way a silk turns, the last: one a silk
)

// detail is how finely a level draws a plant: the sides round a stalk or
// husk, the steps along a leaf, the points across one, the shares of the
// tassel's branches and spikelets and the ear's silks and flags drawn,
// and whether nodes show.
type detail struct {
	sides, steps, across              int
	branches, spikelets, silks, flags float64
	nodes                             bool
}

// details is each level's detail.
var details = [levels]detail{
	Demo: {sides: demoSides, steps: demoSteps, across: demoAcross,
		branches: demoBranches, spikelets: demoSpikelets, silks: demoSilks,
		flags: demoFlags, nodes: true},
	Quick: {sides: quickSides, steps: quickSteps, across: quickAcross,
		branches: quickBranches, spikelets: quickSpikelets, silks: quickSilks,
		flags: quickFlags},
	Hull: {sides: hullSides, steps: hullSteps, across: hullAcross,
		branches: noneDrawn, spikelets: noneDrawn, silks: noneDrawn,
		flags: noneDrawn},
}

// maker draws the plants of one profile at one growth and one level, each
// of a variant, from a seed.
type maker struct {
	profile Profile
	growth  Growth
	detail  detail
	seed    uint64
}

// plant is one plant as made, in its own space: its faces by slot, and
// the ring its stalk's foot is, under the ground.
type plant struct {
	skins [Slots][][3]maths.Vec
	feet  []maths.Vec
}

// stalkShape is a plant's stalk as grown: how tall it stands, how thick
// at its foot, its top's thickness as a share of that, and how many
// leaves show on it.
type stalkShape struct {
	tall, radius, top float64
	shown             int
}

// leafShape is one leaf as drawn: where it leaves the stalk and which way
// out, how far from straight up it rises and bends by its tip, radians,
// how the bend gathers along it, how far it twists about its midrib by
// its tip, radians, its length and greatest width, its shape across, and
// its slot.
type leafShape struct {
	base, out                  maths.Vec
	rise, bend, power, roll    float64
	length, width              float64
	collar, widest, fold, wave float64
	waves, phase               float64
	slot                       int
}

// plant makes one plant of a variant: stubble, or a stalk with its leaves
// and, once tasselled, its tassel and ears.
func (making maker) plant(variant int) plant {
	if making.growth.Stage == Stubble {
		return making.stubble(variant)
	}
	var made plant
	stalk := making.stalkOf(variant)
	slot := making.dried(SlotStalk, SlotDryStalk)
	made.skins[slot], made.feet = making.stalk(made.skins[slot], stalk)
	for node := range stalk.shown {
		shape := making.leafOf(variant, node, stalk)
		made.skins[shape.slot] = making.leaf(made.skins[shape.slot], shape)
	}
	if making.growth.Grown >= whole {
		making.tassel(&made, variant, stalk)
		making.ears(&made, variant, stalk)
	}
	return made
}

// draws is the draws of one part of a variant.
func (making maker) draws(variant, part int) func(int) float64 {
	return func(which int) float64 {
		return noise.Hash3(making.seed, int64(variant), int64(part),
			int64(which))
	}
}

// dried is the slot of a part green, or dry once the plant is ripe.
func (making maker) dried(green, dry int) int {
	if making.growth.Stage == Ripe {
		return dry
	}
	return green
}

// stalkOf is a variant's stalk as grown: from a seedling's height and
// thickness to the grown plant's, less its tassel, as its growth says.
func (making maker) stalkOf(variant int) stalkShape {
	profile, grown := making.profile, making.growth.Grown
	stalk, leaves := profile.Stalk, profile.Leaves
	draw := making.draws(variant, stalkPart)
	full := (profile.Height - profile.Tassel.Length) *
		(whole + profile.Spread*(twice*draw(drawHeight)-whole))
	tall := stalk.SeedlingHeight + (full-stalk.SeedlingHeight)*
		math.Pow(grown, stalk.HeightPower)
	radius := stalk.Radius * (stalk.SeedlingRadius +
		(whole-stalk.SeedlingRadius)*grown)
	shown := leaves.Seedling + int(math.Round(float64(leaves.Count-
		leaves.Seedling)*grown))
	return stalkShape{tall: max(tall, stalk.SeedlingHeight), radius: radius,
		top: stalk.Top, shown: min(shown, leaves.Count)}
}

// nodeAt is how high a leaf's node stands on a stalk: the top leaf's at a
// share of the stalk's height, the lower ones closer together.
func (profile Profile) nodeAt(node int, stalk stalkShape) float64 {
	return stalk.tall * profile.Stalk.TopNode *
		math.Pow(float64(node+1)/float64(stalk.shown), profile.Stalk.NodePower)
}

// radiusAt is how thick a stalk is at a height, tapering from its foot to
// its top.
func radiusAt(stalk stalkShape, height float64) float64 {
	return stalk.radius * (whole - (whole-stalk.top)*max(height, 0)/stalk.tall)
}

// stalk lofts a stalk from under the ground to its top, a ring bulged at
// each node where the level shows nodes, capped at both ends as every
// loft is, and is the ring its foot is.
func (making maker) stalk(skin [][3]maths.Vec,
	stalk stalkShape) ([][3]maths.Vec, []maths.Vec) {
	heights, radii := []float64{-sink}, []float64{stalk.radius}
	if making.detail.nodes {
		for node := range stalk.shown {
			height := making.profile.nodeAt(node, stalk)
			heights = append(heights, height)
			radii = append(radii, radiusAt(stalk, height)*
				(whole+making.profile.Stalk.NodeBulge))
		}
	}
	heights = append(heights, stalk.tall)
	radii = append(radii, radiusAt(stalk, stalk.tall))
	path := make([]maths.Vec, len(heights))
	for at, height := range heights {
		path[at] = maths.V(0, height, 0)
	}
	sides := making.detail.sides
	return tube(skin, path, radii, sides),
		ring(path[0], maths.YAxis, radii[0], sides)
}

// leafShare is a leaf's length as a share of the longest: from the lowest
// leaf's up to the ear leaf's whole, and on down to the top leaf's.
func (profile Profile) leafShare(node int) float64 {
	leaves := profile.Leaves
	last := float64(leaves.Count - 1)
	if last <= 0 {
		return whole
	}
	at, ear := float64(node)/last, float64(profile.Ears.Node)/last
	if at <= ear && ear > 0 {
		return leaves.Lowest + (whole-leaves.Lowest)*
			math.Sin(quarterTurn*at/ear)
	}
	if ear >= whole {
		return whole
	}
	return whole - (whole-leaves.Topmost)*(at-ear)/(whole-ear)
}

// azimuth is the way out from the stalk a node's leaf, and its ear, look:
// one rank or the other, alternately, strayed by the leaf's twist.
func (making maker) azimuth(variant, node int) maths.Vec {
	draw := making.draws(variant, firstLeafPart+node)
	turn := math.Pi*float64(node%twice) + making.profile.Leaves.Twist*
		maths.Degree*(twice*draw(drawTwist)-whole)
	return maths.V(math.Cos(turn), 0, math.Sin(turn))
}

// leafOf is the shape of a variant's leaf at a node of its stalk, as long
// and wide as the plant has grown to and bent as far as it has ripened.
func (making maker) leafOf(variant, node int, stalk stalkShape) leafShape {
	profile, leaves := making.profile, making.profile.Leaves
	draw := making.draws(variant, firstLeafPart+node)
	grown := leaves.SeedlingLength + (whole-leaves.SeedlingLength)*
		making.growth.Grown
	length, height := profile.leafShare(node), profile.nodeAt(node, stalk)
	up := float64(node) / float64(max(leaves.Count-1, 1))
	out := making.azimuth(variant, node)
	bend := (leaves.Bend + leaves.RipeBend*making.growth.Ripened) *
		(whole + bendStray*(twice*draw(drawBend)-whole))
	rise := leaves.RiseLow + (leaves.RiseHigh-leaves.RiseLow)*up
	base := out.Scale(radiusAt(stalk, height)).Add(maths.YAxis.Scale(height))
	return leafShape{out: out, base: base, rise: rise * maths.Degree,
		bend: bend * maths.Degree, power: leaves.BendPower,
		roll:   leaves.Roll * maths.Degree * (twice*draw(drawRoll) - whole),
		length: leaves.Length * length * grown,
		width:  leaves.Width * (half + half*length) * grown,
		collar: leaves.Collar, widest: leaves.WidestAt, fold: leaves.Fold,
		wave: leaves.Wave, waves: float64(leaves.Waves),
		phase: fullTurn * draw(drawPhase), slot: making.leafSlot(up, draw)}
}

// leafSlot is a leaf's slot: green, or once ripe brown low on the plant
// and gold above, the brown climbing as the plant dries.
func (making maker) leafSlot(up float64, draw func(int) float64) int {
	if making.growth.Stage != Ripe {
		return SlotLeaf
	}
	if up+colourStray*(twice*draw(drawColour)-whole) < making.growth.Ripened {
		return SlotBrownLeaf
	}
	return SlotGoldLeaf
}

// angleAt is how far from straight up a leaf runs at a share of the way
// along it, radians: its rise, and its bend gathered as its power says,
// evenly for one, toward the tip for more.
func (shape leafShape) angleAt(along float64) float64 {
	return shape.rise + shape.bend*math.Pow(along, shape.power)
}

// sideAt is the way across a leaf at a share of the way along it: level
// and square to the way out at its base, turned about the way the leaf
// runs there by its share of the leaf's twist.
func (shape leafShape) sideAt(way maths.Vec, along float64) maths.Vec {
	level := shape.out.Cross(maths.YAxis).Unit()
	return maths.Rotation(way, shape.roll*along).Out(level)
}

// widthAt is a leaf's width along it: from its collar to its widest, then
// narrowing to a point at its tip.
func (shape leafShape) widthAt(along float64) float64 {
	if along < shape.widest {
		return shape.width * (shape.collar + (whole-shape.collar)*
			along/shape.widest)
	}
	past := (along - shape.widest) / (whole - shape.widest)
	return shape.width * (whole - past*past)
}

// leaf lays a leaf along an arc from its base: a strap across it at each
// step, twisting about its midrib as it goes, folded along the midrib and
// waved at its edge as the level draws.
func (making maker) leaf(skin [][3]maths.Vec, shape leafShape) [][3]maths.Vec {
	steps := making.detail.steps
	path := arc(shape.base, shape.out, shape.rise, shape.bend, shape.power,
		shape.length, steps)
	var before []maths.Vec
	for step, centre := range path {
		along := float64(step) / float64(steps)
		way := bearing(shape.out, shape.angleAt(along))
		points := making.across(centre, way, shape.sideAt(way, along),
			shape, along)
		if before != nil {
			skin = strip(skin, before, points)
		}
		before = points
	}
	return skin
}

// across is the points across a leaf at a place along it: its edges, and
// its midrib below them where the level folds it, the edges waved where
// it waves them.
func (making maker) across(centre, way, side maths.Vec, shape leafShape,
	along float64) []maths.Vec {
	count := making.detail.across
	wide := shape.widthAt(along)
	normal := side.Cross(way).Unit()
	points := make([]maths.Vec, count)
	for at := range count {
		share := twice*float64(at)/float64(count-1) - whole
		lift := 0.0
		if count > flatAcross {
			lift = shape.fold * math.Abs(share)
		}
		if count > foldedAcross && math.Abs(share) == whole {
			lift += shape.wave * math.Sin(fullTurn*shape.waves*along+shape.phase)
		}
		points[at] = centre.Add(side.Scale(share * wide * half)).
			Add(normal.Scale(lift * wide))
	}
	return points
}

// tassel lofts a tassel on the stalk's top: its spike, beaded with
// spikelets above its branches, and its branches about the spike's foot
// as many as the level draws, each beaded with spikelets past its foot.
func (making maker) tassel(made *plant, variant int, stalk stalkShape) {
	tassel, sides := making.profile.Tassel, making.detail.sides
	slot := making.dried(SlotTassel, SlotDryTassel)
	draw := making.draws(variant, tasselPart)
	foot := maths.V(0, stalk.tall, 0)
	spike := arc(foot, making.azimuth(variant, 0),
		spikeLean*maths.Degree*draw(drawLean), 0, arcPower, tassel.Length,
		spikeSteps)
	made.skins[slot] = tube(made.skins[slot], spike,
		tapered(tassel.Radius, spikeTip, len(spike)), sides)
	made.skins[slot] = making.spikelets(made.skins[slot], spike, branchFoot)
	count := int(math.Round(float64(tassel.Branches) * making.detail.branches))
	tip := spike[len(spike)-1]
	for branch := range count {
		up := branchFoot * float64(branch) / float64(count)
		turn := goldenTurn * float64(branch)
		out := maths.V(math.Cos(turn), 0, math.Sin(turn))
		path := arc(foot.Add(tip.Sub(foot).Scale(up)), out,
			tassel.BranchRise*maths.Degree, tassel.BranchBend*maths.Degree,
			arcPower, tassel.BranchLength, branchSteps)
		made.skins[slot] = tube(made.skins[slot], path,
			tapered(tassel.Radius*branchShare, spikeTip, len(path)), hullSides)
		made.skins[slot] = making.spikelets(made.skins[slot], path, branchBare)
	}
}

// spikelets beads a spike or a branch with as many of the profile's
// spikelets as the level draws, evenly from a share of the way along it
// to its tip, turning round it by the golden angle so no two line up.
func (making maker) spikelets(skin [][3]maths.Vec, path []maths.Vec,
	from float64) [][3]maths.Vec {
	tassel := making.profile.Tassel
	count := int(math.Round(float64(tassel.Spikelets) *
		making.detail.spikelets))
	for spikelet := range count {
		along := from + (whole-from)*(float64(spikelet)+half)/float64(count)
		at, way := pointAlong(path, along)
		skin = making.spikelet(skin, at, way, goldenTurn*float64(spikelet))
	}
	return skin
}

// spikelet lofts one spikelet: a spindle from the side of its branch at a
// point, turned round the branch's way by an angle, radians, pointing on
// toward the branch's tip and leaning out from it by the profile's rise.
func (making maker) spikelet(skin [][3]maths.Vec, at, way maths.Vec,
	turn float64) [][3]maths.Vec {
	tassel := making.profile.Tassel
	first, second := squareTo(way)
	out := first.Scale(math.Cos(turn)).Add(second.Scale(math.Sin(turn)))
	rise := tassel.SpikeletRise * maths.Degree
	toward := way.Scale(math.Cos(rise)).Add(out.Scale(math.Sin(rise)))
	foot := at.Add(out.Scale(tassel.Radius * branchShare))
	path := []maths.Vec{foot,
		foot.Add(toward.Scale(tassel.SpikeletLength * spikeletMiddle)),
		foot.Add(toward.Scale(tassel.SpikeletLength))}
	radius := tassel.SpikeletRadius
	return tube(skin, path, []float64{radius * spikeletFoot, radius,
		radius * spikeTip}, hullSides)
}

// pointAlong is the point a share of the way along a path of even steps,
// and the way the path runs there.
func pointAlong(path []maths.Vec, along float64) (maths.Vec, maths.Vec) {
	last := len(path) - 1
	place := min(max(along, 0), whole) * float64(last)
	step := min(int(place), last-1)
	way := path[step+1].Sub(path[step])
	return path[step].Add(way.Scale(place - float64(step))), way.Unit()
}

// ears stands a plant's ear at its ear node, and a second a node below on
// as many plants as the profile says.
func (making maker) ears(made *plant, variant int, stalk stalkShape) {
	ears := making.profile.Ears
	count := 1
	if making.draws(variant, earPart)(drawSecond) < ears.Second &&
		ears.Node > 0 {
		count++
	}
	for ear := range count {
		making.ear(made, variant, ears.Node-ear, stalk)
	}
}

// ear lofts one ear at a node: in its husk close along the stalk while
// green, its husk leaves wrapping its shank, and hanging as it ripens on
// its shank, shown as far as it has hung; then its flags and its silks
// out of the husk's tip.
func (making maker) ear(made *plant, variant, node int, stalk stalkShape) {
	ears, sides := making.profile.Ears, making.detail.sides
	slot := making.dried(SlotHusk, SlotDryHusk)
	height := making.profile.nodeAt(node, stalk)
	out := making.azimuth(variant, node)
	hung := maths.Smooth(0, ears.HangBy, making.growth.Ripened)
	angle := (ears.Rise + (ears.Hung-ears.Rise)*hung) * maths.Degree
	way := bearing(out, angle)
	foot := out.Scale(radiusAt(stalk, height)).Add(maths.YAxis.Scale(height))
	husk := foot.Add(way.Scale(ears.Shank * hung))
	if hung > 0 {
		shank := ears.Radius * shankShare
		made.skins[slot] = tube(made.skins[slot], []maths.Vec{foot, husk},
			[]float64{shank, shank}, sides)
	}
	var tip maths.Vec
	made.skins[slot], tip = making.husk(made.skins[slot], husk, way)
	making.flags(made, variant, node, tip, out, angle)
	making.silks(made, variant, node, tip, out, angle)
}

// husk lofts an ear in its husk from its foot along a way, and is the
// husk's tip.
func (making maker) husk(skin [][3]maths.Vec, foot,
	way maths.Vec) ([][3]maths.Vec, maths.Vec) {
	ears := making.profile.Ears
	path, radii := make([]maths.Vec, len(huskAt)), make([]float64, len(huskAt))
	for at, along := range huskAt {
		path[at] = foot.Add(way.Scale(ears.Length * along))
		radii[at] = ears.Radius * huskWidth[at]
	}
	return tube(skin, path, radii, making.detail.sides), path[len(path)-1]
}

// flags lays an ear's flags out of its husk's tip, as many as the level
// draws: short narrow blades carrying on the way the ear points, each
// splayed from it by up to the profile's spread up or down and to either
// side, and bending on down, of the husk's colour.
func (making maker) flags(made *plant, variant, node int, tip,
	out maths.Vec, angle float64) {
	ears := making.profile.Ears
	slot := making.dried(SlotHusk, SlotDryHusk)
	count := int(math.Round(float64(ears.Flags) * making.detail.flags))
	draw := making.draws(variant, earPart+node)
	spread := func(which int) float64 {
		return ears.FlagSpread * maths.Degree * (twice*draw(which) - whole)
	}
	for flag := range count {
		first := flagDraws + twice*flag
		made.skins[slot] = making.leaf(made.skins[slot], leafShape{
			out:  maths.Rotation(maths.YAxis, spread(first)).Out(out),
			base: tip,
			rise: min(angle+spread(first+1), flagFurthest*maths.Degree),
			bend: flagBend * maths.Degree, power: whole,
			length: ears.FlagLength, width: ears.FlagWidth, collar: whole,
			widest: flagWidest, slot: slot})
	}
}

// silks lays an ear's silks out of its husk's tip, carrying on the way
// the ear points and drooping, fresh while the tassel sheds and brown
// after, and short once dry.
func (making maker) silks(made *plant, variant, node int, tip,
	out maths.Vec, angle float64) {
	ears := making.profile.Ears
	slot, length := SlotSilk, ears.Silk
	if making.growth.Flowered >= ears.SilkBrown {
		slot = SlotDrySilk
	}
	if making.growth.Stage == Ripe {
		length *= drySilk
	}
	count := int(math.Round(float64(ears.Silks) * making.detail.silks))
	draw := making.draws(variant, earPart+node)
	for silk := range count {
		turn := silkSpread * maths.Degree * (twice*draw(drawSilk+silk) - whole)
		way := maths.Rotation(maths.YAxis, turn).Out(out)
		path := arc(tip, way, angle, silkDroop*maths.Degree, arcPower, length,
			silkSteps)
		made.skins[slot] = tube(made.skins[slot], path,
			tapered(ears.SilkRadius, spikeTip, len(path)), silkSides)
	}
}

// stubble is a cut plant: its stalk to the stubble's height, capped where
// it was cut, and a few short dry leaves hanging off it.
func (making maker) stubble(variant int) plant {
	profile := making.profile
	draw := making.draws(variant, stalkPart)
	stalk := stalkShape{tall: profile.Stubble.Height *
		(whole + profile.Spread*(twice*draw(drawHeight)-whole)),
		radius: profile.Stalk.Radius, top: whole, shown: profile.Stubble.Leaves}
	var made plant
	made.skins[SlotStubble], made.feet = making.stalk(nil, stalk)
	for node := range stalk.shown {
		out := making.azimuth(variant, node)
		height := profile.nodeAt(node, stalk)
		made.skins[SlotStubble] = making.leaf(made.skins[SlotStubble],
			leafShape{out: out, base: out.Scale(stalk.radius).
				Add(maths.YAxis.Scale(height)), rise: stubbleRise * maths.Degree,
				bend: (profile.Leaves.Bend + profile.Leaves.RipeBend) *
					maths.Degree, power: profile.Leaves.BendPower,
				length: profile.Stubble.LeafLength,
				width:  profile.Leaves.Width * stubbleWidth,
				collar: profile.Leaves.Collar, widest: profile.Leaves.WidestAt})
	}
	return made
}

// arc is a path from a start, out along a way as it rises at an angle from
// straight up and bends on down by another by its end, radians, the bend
// gathered along it as a power says, of a length, in steps.
func arc(start, out maths.Vec, rise, bend, power, length float64,
	steps int) []maths.Vec {
	path := make([]maths.Vec, 0, steps+1)
	path = append(path, start)
	at := start
	for step := range steps {
		along := (float64(step) + half) / float64(steps)
		at = at.Add(bearing(out, rise+bend*math.Pow(along, power)).
			Scale(length / float64(steps)))
		path = append(path, at)
	}
	return path
}

// bearing is the way at an angle from straight up toward out, radians, and
// no further round than straight down.
func bearing(out maths.Vec, angle float64) maths.Vec {
	angle = min(angle, math.Pi)
	return maths.YAxis.Scale(math.Cos(angle)).Add(out.Scale(math.Sin(angle)))
}

// tapered is radii along a path of a count of points, from a radius at
// its start to a share of it at its end.
func tapered(radius, end float64, count int) []float64 {
	radii := make([]float64, count)
	for at := range count {
		along := float64(at) / float64(max(count-1, 1))
		radii[at] = radius * (whole - (whole-end)*along)
	}
	return radii
}

// tube lofts a skin round a path, a ring at each point of it square to
// the path there and as wide as the radius there, capped at both ends.
func tube(skin [][3]maths.Vec, path []maths.Vec, radii []float64,
	sides int) [][3]maths.Vec {
	rings := make([][]maths.Vec, len(path))
	for at, point := range path {
		rings[at] = ring(point, wayAt(path, at), radii[at], sides)
	}
	return append(skin, geometry.Loft[[3]maths.Vec](rings)...)
}

// wayAt is the way a path runs at one of its points: from the point
// before it to the point after it.
func wayAt(path []maths.Vec, at int) maths.Vec {
	before, after := max(at-1, 0), min(at+1, len(path)-1)
	return path[after].Sub(path[before]).Unit()
}

// ring is the points round a circle about a centre, square to a way.
func ring(centre, way maths.Vec, radius float64, sides int) []maths.Vec {
	first, second := squareTo(way)
	points := make([]maths.Vec, sides)
	for side := range sides {
		around := fullTurn * float64(side) / float64(sides)
		points[side] = centre.Add(first.Scale(radius * math.Cos(around))).
			Add(second.Scale(radius * math.Sin(around)))
	}
	return points
}

// squareTo is two unit ways square to a way and to each other.
func squareTo(way maths.Vec) (maths.Vec, maths.Vec) {
	reference := maths.XAxis
	if math.Abs(way.Unit().Dot(reference)) > nearlyAlong {
		reference = maths.ZAxis
	}
	first := way.Cross(reference).Unit()
	return first, way.Cross(first).Unit()
}

// strip lays the faces between two rows of points across a leaf.
func strip(skin [][3]maths.Vec, low, high []maths.Vec) [][3]maths.Vec {
	for at := 0; at+1 < len(low); at++ {
		skin = geometry.Quad(skin, low[at], low[at+1], high[at+1], high[at])
	}
	return skin
}
