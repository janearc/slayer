package manufacture

import (
	"math"
	"sync"

	"github.com/janearc/slayer/manufacture/plants/flowering"
	"github.com/janearc/slayer/maths"
)

// The jacaranda's sizes, in metres. Jacaranda mimosifolia grows 5 to
// 15 m tall on a short trunk that forks low into a few sinuous, spreading
// limbs, its crown broad and open, often wider than it is tall.
//
// Its leaves are twice divided (bipinnate), 20 to 45 cm long and feathery,
// of many small leaflets about 1 cm long; its blue-violet flowers are
// trumpets about 5 cm long in panicles up to about 30 cm, at and near the
// ends of the branches.
//
// Recalled, not read this session, from
// en.wikipedia.org/wiki/Jacaranda_mimosifolia and the kind's catalogue
// reference, plants.ces.ncsu.edu/plants/jacaranda-mimosifolia/. Where a
// number is picked inside those ranges, its line says so.
const (
	// jacarandaTrunk is the trunk's radius at its foot, picked, and
	// jacarandaSink how far its foot starts under the ground.
	jacarandaTrunk = .2
	jacarandaSink  = .05
	// jacarandaTop and jacarandaReach are the highest and the furthest out
	// a limb may end, within 5 to 15 m and picked to keep the crown in its
	// box: a limb that would end past them is shortened.
	jacarandaTop   = 8.8
	jacarandaReach = 5.2
	// jacarandaLeaf is a leaf's length, within 20 to 45 cm, and
	// jacarandaLeaflet a leaflet's, about 1 cm.
	jacarandaLeaf    = .36
	jacarandaLeaflet = .011
	// jacarandaFlower is a trumpet's length, about 5 cm, and
	// jacarandaPanicle a panicle's height, up to 30 cm.
	jacarandaFlower  = .045
	jacarandaPanicle = .26
)

// How the jacaranda branches, picked by eye for a crown about 8 m tall
// and 10 m across: its scaffold limbs up the trunk, from the least to the
// most, the first so high and each next so far above it; the orders of
// limbs, the scaffolds' the first and the twigs' the last; a scaffold's
// length; the share a fork's leader keeps of its parent's length, and its
// side limb's, strayed by a share.
//
// Then how many steps a limb is drawn in; how far the trunk leans; the
// least and the most share of its parent's cross-section a fork's side
// limb takes; and how far a side limb starts back inside its parent, as a
// share of the parent's radius, so it leaves through a collar.
const (
	jacarandaLeastLimbs    = 3
	jacarandaMostLimbs     = 5
	jacarandaFirstLimb     = 1.4
	jacarandaTrunkStep     = .3
	jacarandaOrders        = 6
	jacarandaLimbLength    = 2.4
	jacarandaLeaderShorter = .74
	jacarandaSideShorter   = .62
	jacarandaLengthStray   = .1
	jacarandaJoints        = 6
	jacarandaTrunkLean     = .08
	jacarandaSideLeast     = .3
	jacarandaSideMost      = .45
	jacarandaCollar        = .6
)

// How a fork divides, in radians but where said. The pipe rule: the
// children's radii, each raised to the exponent, sum to the parent's, so
// a trunk never narrows into its limbs; 2 is Leonardo's rule of areas,
// and measured trees run from about 2 to 3.
//
// Recalled, not read: en.wikipedia.org/wiki/Pipe_model_theory, and Eloy,
// "Leonardo's rule, self-similarity, and wind-induced stresses in trees",
// Physical Review Letters 107, 2011.
//
// A fork's leader carries on, turned only so far from its parent's way;
// the trunk leans so far from each scaffold that leaves it; and the
// scaffolds turn about the trunk by the golden angle, one above another.
// Picked by eye but the golden angle.
const (
	jacarandaPipeExponent = 2.0
	jacarandaLeaderAngle  = .22
	jacarandaTrunkAway    = .15
	jacarandaGoldenTurn   = 2.39996
)

// How the jacaranda's limbs lie, in radians but where said, picked by
// eye: a scaffold's rise above level and its stray; how far scaffolds'
// headings stray from the golden spiral; how far a fork's side limb turns
// from its parent's way, and the share that strays.
//
// Then how much nearer level each order leans; the lowest and the
// steepest a limb may point; how far a fork's limbs turn out from the
// trunk, a share of their level way.
const (
	jacarandaRise         = 1.0
	jacarandaRiseStray    = .15
	jacarandaHeadingStray = .3
	jacarandaForkAngle    = .5
	jacarandaForkStray    = .15
	jacarandaLevelling    = .17
	jacarandaLowest       = -.15
	jacarandaSteepest     = 1.2
	jacarandaOutward      = .6
)

// How a limb sways and thins, picked by eye: it sways once from side to
// side by at least a share of its length and up to a share more, and by a
// share of that in a wave and a half square to it, so no limb is
// straight; it keeps a share of its radius to its end, where it forks by
// the pipe rule.
//
// A limb that would end past the crown is shortened by a share, so many
// times at most. Its bark is drawn in rings so far apart, of so many sides.
const (
	jacarandaSway       = .07
	jacarandaSwayStray  = .04
	jacarandaSecondSway = .5
	jacarandaThinning   = .8
	jacarandaShrink     = .8
	jacarandaShrinks    = 5
	jacarandaBark       = .12
	jacarandaSides      = 7
)

// waveAndHalf is the phase a wave and a half passes through.
const waveAndHalf = 3 * math.Pi

// The jacaranda's leaves and flowers, by count, picked by eye for a crown
// dense with flower at peak bloom over feathery leaves: leaf sprays along
// each twig, from a share of the way along it to its end, and along each
// limb twigs fork from; panicles in a ring held up over each twig's end,
// and one over each of its last few sprays before the end; and how many
// different sprays and panicles are drawn once and shared.
const (
	jacarandaTwigSprays   = 6
	jacarandaBranchSprays = 2
	jacarandaSpraysFrom   = .3
	jacarandaPanicles     = 5
	jacarandaAxillary     = 3
	jacarandaVariants     = 3
)

// How the jacaranda's leaves and flowers are placed, picked by eye: a
// spray's turn off its limb's way, either side in turn, its stray and its
// tilt; how far out and up from a twig's end its panicles stand, the share
// of their spacing their turn strays, and their tilt.
const (
	jacarandaSprayTurn    = 1.1
	jacarandaSprayStray   = .4
	jacarandaSprayTilt    = .25
	jacarandaPanicleRing  = .09
	jacarandaPanicleLift  = .02
	jacarandaPanicleStray = .3
	jacarandaPanicleTilt  = .35
)

// The parts of the jacaranda's seeds its draws are taken from: a limb's
// own shape, a twig's sprays, its panicles, and the trunk's lengths.
const (
	jacarandaLimbDraws = 21 + iota
	jacarandaLeafDraws
	jacarandaPanicleDraws
	jacarandaTrunkDraws
)

// The places a limb's own draws are taken from in its seed, past the
// places sprouts and pieces are drawn from.
const (
	limbRoll = pieces + 1 + iota
	limbSway
	limbSwayTurn
	limbForks
	limbLonger
	limbRise
	limbHeading
	limbForkAngle
	limbLean
)

// The places a spray's or a panicle's draws are taken from, and how many
// there are for each one.
const (
	placeTurn = iota
	placeVariant
	placeTilt
	placesEach
)

// jacarandaDrawings are the jacaranda's shared leaf sprays and panicles,
// drawn once for every jacaranda.
var jacarandaDrawings = sync.OnceValues(func() ([2][]shared, error) {
	var drawings [2][]shared
	for variant := range jacarandaVariants {
		leaves, err := sharedOf(func(p *floweringPlant) {
			p.jacarandaSpray(variant)
		})
		if err != nil {
			return drawings, err
		}
		panicle, err := sharedOf(func(p *floweringPlant) {
			p.jacarandaPanicle(variant)
		})
		if err != nil {
			return drawings, err
		}
		drawings[0] = append(drawings[0], leaves)
		drawings[1] = append(drawings[1], panicle)
	}
	return drawings, nil
})

// jacarandaLimb is one limb of the jacaranda's wood: its joints from
// where it leaves the limb it forks from to its end; its order, the
// trunk's nought and the twigs' the last; and the limb it forks from,
// minus one for the trunk.
type jacarandaLimb struct {
	wood   []woodJoint
	order  int
	parent int
}

// jacaranda is a short trunk forking low into a few sinuous, spreading
// limbs that fork order by order into twigs; along each twig and each
// limb twigs fork from, twice-divided leaves, and at each twig's end and
// among its last leaves, upright panicles of trumpets.
func (p *floweringPlant) jacaranda(from seed) error {
	drawings, err := jacarandaDrawings()
	if err != nil {
		return err
	}
	limbs := jacarandaSkeleton(from)
	for index, limb := range limbs {
		p.meshes[flowerWood] = append(p.meshes[flowerWood],
			curvedCherryBough(jacarandaSides, jacarandaBark,
				woodPath(limb.wood)).skin(cut{})...)
		switch limb.order {
		case jacarandaOrders:
			p.jacarandaSprays(from, drawings, limb, index,
				jacarandaTwigSprays)
			p.jacarandaPanicles(from, drawings, limb, index)
		case jacarandaOrders - 1:
			p.jacarandaSprays(from, drawings, limb, index,
				jacarandaBranchSprays)
		}
	}
	return nil
}

// jacarandaSkeleton is the jacaranda's wood from a seed: a short, leaning
// trunk carrying its scaffold limbs one above another, each turned from
// the last by the golden angle and taking its share of the trunk's
// cross-section, the trunk's top the last of them; each scaffold forks
// order by order into a leader and a side limb, to the twigs.
func jacarandaSkeleton(from seed) []jacarandaLimb {
	count := jacarandaLeastLimbs + int(from.draw(jacarandaLimbDraws, 0,
		limbForks)*(jacarandaMostLimbs-jacarandaLeastLimbs+1))
	way := gardenDirection(fullTurn * from.draw(jacarandaLimbDraws, 0,
		limbLean)).Scale(jacarandaTrunkLean).Add(maths.YAxis).Unit()
	start := woodJoint{maths.V(0, -jacarandaSink, 0), jacarandaTrunk}
	length := jacarandaFirstLimb + jacarandaSink
	turn := fullTurn * from.draw(jacarandaLimbDraws, 0, limbRoll)
	var limbs []jacarandaLimb
	parent := -1
	for k := range count - 1 {
		wood := sinuous(from.sprout(jacarandaTrunkDraws, k), start, way,
			length)
		limbs = append(limbs, jacarandaLimb{wood: wood, parent: parent})
		parent = len(limbs) - 1
		end := wood[len(wood)-1]
		heading := scaffoldHeading(from, turn, k)
		side, kept := pipeSplit(end.radius, 1/float64(count-k))
		out := scaffoldWay(from, k, heading)
		limbs = grownLimb(limbs, from.sprout(jacarandaLimbDraws, k), parent,
			collared(end, side, out), out, 1, jacarandaLimbLength)
		start = woodJoint{end.centre, kept}
		way = way.Sub(gardenDirection(heading).Scale(jacarandaTrunkAway)).
			Unit()
		length = jacarandaTrunkStep
	}
	last := count - 1
	return grownLimb(limbs, from.sprout(jacarandaLimbDraws, last), parent,
		start, scaffoldWay(from, last, scaffoldHeading(from, turn, last)), 1,
		jacarandaLimbLength)
}

// scaffoldHeading is the heading the k'th scaffold leaves the trunk at:
// the golden angle on from the last, strayed by the seed.
func scaffoldHeading(from seed, turn float64, k int) float64 {
	return turn + jacarandaGoldenTurn*float64(k) + jacarandaHeadingStray*
		from.swing(jacarandaLimbDraws, k, limbHeading)
}

// scaffoldWay is the way the k'th scaffold leaves the trunk: out along a
// heading, risen by the scaffolds' rise and its stray.
func scaffoldWay(from seed, k int, heading float64) maths.Vec {
	rise := jacarandaRise + jacarandaRiseStray*
		from.swing(jacarandaLimbDraws, k, limbRise)
	return gardenDirection(heading).Scale(math.Cos(rise)).Add(
		maths.YAxis.Scale(math.Sin(rise)))
}

// pipeSplit is the radius of a side limb that takes a share of its
// parent's cross-section, and of the parent carrying on with the rest, by
// the pipe rule.
func pipeSplit(radius, share float64) (float64, float64) {
	return radius * math.Pow(share, 1/jacarandaPipeExponent),
		radius * math.Pow(1-share, 1/jacarandaPipeExponent)
}

// collared is where a side limb of a radius starts from its parent's end:
// back along its own way, inside the parent, by the collar's share of the
// parent's radius there, so it leaves through the bark, not from a knot.
func collared(end woodJoint, radius float64, way maths.Vec) woodJoint {
	return woodJoint{end.centre.Sub(way.Scale(end.radius * jacarandaCollar)),
		radius}
}

// grownLimb is the limbs with one more and every limb that forks from it:
// from a joint along a way, of an order and a length, shortened where it
// would end past the crown. At its end it forks in two by the pipe rule: a
// leader carrying on nearly its way, and a thinner side limb leaving
// through a collar, each shorter by its share, until the twigs.
func grownLimb(limbs []jacarandaLimb, from seed, parent int,
	start woodJoint, way maths.Vec, order int,
	length float64) []jacarandaLimb {
	wood := sinuous(from, start, way, withinCrown(start.centre, way, length))
	limbs = append(limbs, jacarandaLimb{wood: wood, order: order,
		parent: parent})
	if order == jacarandaOrders {
		return limbs
	}
	self, end := len(limbs)-1, wood[len(wood)-1]
	share := jacarandaSideLeast + (jacarandaSideMost-jacarandaSideLeast)*
		from.draw(jacarandaLimbDraws, 0, limbForks)
	side, kept := pipeSplit(end.radius, share)
	ending := end.centre.Sub(wood[len(wood)-2].centre).Unit()
	roll := fullTurn * from.draw(jacarandaLimbDraws, 0, limbRoll)
	leader := from.sprout(jacarandaLimbDraws, 0)
	limbs = grownLimb(limbs, leader, self, woodJoint{end.centre, kept},
		forked(ending, roll+math.Pi, jacarandaLeaderAngle, end.centre),
		order+1, length*jacarandaLeaderShorter*longer(leader))
	branch := from.sprout(jacarandaLimbDraws, 1)
	angle := jacarandaForkAngle * (1 + jacarandaForkStray*
		branch.swing(jacarandaLimbDraws, 0, limbForkAngle))
	out := forked(ending, roll, angle, end.centre)
	return grownLimb(limbs, branch, self, collared(end, side, out), out,
		order+1, length*jacarandaSideShorter*longer(branch))
}

// longer is the share a limb's seed makes it longer or shorter than its
// order's length.
func longer(from seed) float64 {
	return 1 + jacarandaLengthStray*from.swing(jacarandaLimbDraws, 0,
		limbLonger)
}

// withinCrown is a limb's length from a point along a way, shortened by a
// share at a time, so many times at most, while its end would stand
// further out than the crown reaches or higher than its top.
func withinCrown(at, way maths.Vec, length float64) float64 {
	for range jacarandaShrinks {
		end := at.Add(way.Scale(length))
		if math.Hypot(end.X, end.Z) <= jacarandaReach &&
			end.Y <= jacarandaTop {
			break
		}
		length *= jacarandaShrink
	}
	return length
}

// forked is the way a limb of a fork goes: turned from its parent's way
// by an angle toward a roll about it; turned out from the trunk by a share
// of its level way; and leant nearer level, between the lowest and the
// steepest a limb may point.
func forked(way maths.Vec, roll, angle float64, at maths.Vec) maths.Vec {
	first := squareTo(maths.Vec{}, way)
	second := way.Cross(first)
	sine, cosine := math.Sincos(roll)
	turned := way.Scale(math.Cos(angle)).Add(first.Scale(math.Sin(angle) *
		cosine)).Add(second.Scale(math.Sin(angle) * sine))
	level := maths.V(turned.X, 0, turned.Z)
	if out := maths.V(at.X, 0, at.Z); out.Len() > 0 {
		level = level.Add(out.Unit().Scale(jacarandaOutward * level.Len()))
	}
	if level.Len() == 0 {
		level = maths.XAxis
	}
	rise := math.Atan2(turned.Y, math.Hypot(turned.X, turned.Z)) -
		jacarandaLevelling
	rise = math.Min(jacarandaSteepest, math.Max(jacarandaLowest, rise))
	return level.Unit().Scale(math.Cos(rise)).Add(
		maths.YAxis.Scale(math.Sin(rise)))
}

// sinuous is a limb's wood from a joint along a way for a length: it
// sways once from side to side across the way, at a roll about it the
// seed turns, by a share of its length the seed picks, and by a share of
// that in a wave and a half square to it, so no limb is straight; it ends
// where the way and the length end, keeping a share of its radius.
func sinuous(from seed, start woodJoint, way maths.Vec,
	length float64) []woodJoint {
	sine, cosine := math.Sincos(fullTurn * from.draw(jacarandaLimbDraws, 0,
		limbSwayTurn))
	first := squareTo(maths.Vec{}, way)
	side := first.Scale(cosine).Add(way.Cross(first).Scale(sine))
	other := way.Cross(side)
	sway := length * (jacarandaSway + jacarandaSwayStray*
		from.draw(jacarandaLimbDraws, 0, limbSway))
	joints := make([]woodJoint, jacarandaJoints+1)
	for i := range joints {
		share := float64(i) / jacarandaJoints
		centre := start.centre.Add(way.Scale(length * share)).
			Add(side.Scale(sway * math.Sin(fullTurn*share))).
			Add(other.Scale(sway * jacarandaSecondSway *
				math.Sin(waveAndHalf*share)))
		joints[i] = woodJoint{centre,
			start.radius * (1 - (1-jacarandaThinning)*share)}
	}
	return joints
}

// alongWood is the point a share of the way along a limb's joints, and
// the way the limb runs there.
func alongWood(wood []woodJoint, share float64) (maths.Vec, maths.Vec) {
	at := share * float64(len(wood)-1)
	segment := min(int(at), len(wood)-2)
	a, b := wood[segment].centre, wood[segment+1].centre
	return a.Add(b.Sub(a).Scale(at - float64(segment))), b.Sub(a).Unit()
}

// sprayShare is how far along its limb the n'th of a count of sprays
// stands: evenly from the sprays' first share to the end, the last at it.
func sprayShare(n, count int) float64 {
	return jacarandaSpraysFrom + (1-jacarandaSpraysFrom)*
		float64(n+1)/float64(count)
}

// jacarandaSprays is a count of leaf sprays along a limb, the index'th,
// each turned off the limb's way to either side in turn, and strayed and
// tipped a little by the seed.
func (p *floweringPlant) jacarandaSprays(from seed, drawings [2][]shared,
	limb jacarandaLimb, index, count int) {
	for n := range count {
		at, way := alongWood(limb.wood, sprayShare(n, count))
		draw := func(place int) float64 {
			return from.swing(jacarandaLeafDraws, index, n*placesEach+place)
		}
		hand := float64(2*(n%2) - 1)
		turn := math.Atan2(way.Z, way.X) + hand*jacarandaSprayTurn +
			jacarandaSprayStray*draw(placeTurn)
		variant := int((draw(placeVariant) + 1) / 2 * jacarandaVariants)
		p.place(drawings[0][min(variant, jacarandaVariants-1)],
			placed(at, turn, jacarandaSprayTilt*draw(placeTilt)), nil)
	}
}

// jacarandaPanicles is a twig's panicles, the index'th twig's: a ring of
// them held up over its end, and one over each of its last few sprays
// before the end.
func (p *floweringPlant) jacarandaPanicles(from seed, drawings [2][]shared,
	limb jacarandaLimb, index int) {
	end := limb.wood[len(limb.wood)-1].centre
	for n := range jacarandaPanicles {
		stray := from.swing(jacarandaPanicleDraws, index, n*placesEach+
			placeTurn)
		turn := fullTurn * (float64(n) + jacarandaPanicleStray*stray) /
			jacarandaPanicles
		p.jacarandaPanicleAt(from, drawings, end.Add(gardenDirection(turn).
			Scale(jacarandaPanicleRing)), turn, index, n)
	}
	for n := range jacarandaAxillary {
		at, way := alongWood(limb.wood,
			sprayShare(jacarandaTwigSprays-2-n, jacarandaTwigSprays))
		p.jacarandaPanicleAt(from, drawings, at, math.Atan2(way.Z, way.X),
			index, jacarandaPanicles+n)
	}
}

// jacarandaPanicleAt is the n'th panicle of the index'th twig, one of the
// shared ones, standing a little over a point, turned and tipped by the
// seed.
func (p *floweringPlant) jacarandaPanicleAt(from seed, drawings [2][]shared,
	at maths.Vec, turn float64, index, n int) {
	draw := func(place int) float64 {
		return from.draw(jacarandaPanicleDraws, index, n*placesEach+place)
	}
	variant := min(int(draw(placeVariant)*jacarandaVariants),
		jacarandaVariants-1)
	p.place(drawings[1][variant], placed(at.Add(maths.YAxis.Scale(
		jacarandaPanicleLift)), turn,
		jacarandaPanicleTilt*(2*draw(placeTilt)-1)), nil)
}

// How the jacaranda's leaf is drawn, picked by eye inside its sizes for a
// feathery leaf that reads as a soft green mass at a distance: three
// leaves fanned so far apart, drooping as they reach, the droop growing
// with the variant; each rachis so thick.
//
// On each so many pairs of pinnae from a share of the way along it, each
// pinna so long at its foot and shorter by a share toward the tip, turned
// so far off the rachis and so thick; and on each pinna so many pairs of
// leaflets from a share along it, leaning forward by a share, each so
// wide for its length.
const (
	jacarandaFan          = 3
	jacarandaFanTurn      = .62
	jacarandaDroop        = .5
	jacarandaDroopStep    = .25
	jacarandaRachis       = .0016
	jacarandaPinnae       = 12
	jacarandaPinnaFrom    = .12
	jacarandaPinna        = .1
	jacarandaPinnaTaper   = .4
	jacarandaPinnaAngle   = 1.2
	jacarandaPinnaRachis  = .0008
	jacarandaLeaflets     = 14
	jacarandaLeafletFrom  = .08
	jacarandaLeafletLean  = .7
	jacarandaLeafletWidth = .4
)

// jacarandaSpray is three twice-divided leaves fanned out along x from
// the origin, drooping as they reach: each a rachis with pairs of pinnae,
// and each pinna a rachis with pairs of leaflets, so many and so close
// that a leaf is a feathery frond.
func (p *floweringPlant) jacarandaSpray(variant int) {
	droop := jacarandaDroop + jacarandaDroopStep*float64(variant)
	for leaf := range jacarandaFan {
		turn := jacarandaFanTurn * float64(leaf-jacarandaFan/2)
		along := gardenDirection(turn)
		point := func(share float64) maths.Vec {
			out := share * jacarandaLeaf
			return along.Scale(out).Add(maths.V(0, -droop*out*out, 0))
		}
		p.meshes[flowerLeaf] = flowering.Spindle[face](p.meshes[flowerLeaf],
			point(0), point(1), jacarandaRachis)
		for pair := range jacarandaPinnae {
			share := jacarandaPinnaFrom + (1-jacarandaPinnaFrom)*
				float64(pair)/jacarandaPinnae
			length := jacarandaPinna * (1 - jacarandaPinnaTaper*share)
			for _, hand := range []float64{-1, 1} {
				p.jacarandaPinna(point(share),
					gardenDirection(turn+hand*jacarandaPinnaAngle), length)
			}
		}
	}
}

// jacarandaPinna is one pinna: a rachis from a point and its pairs of
// leaflets, set forward along it.
func (p *floweringPlant) jacarandaPinna(at, out maths.Vec, length float64) {
	p.meshes[flowerLeaf] = flowering.Spindle[face](p.meshes[flowerLeaf], at,
		at.Add(out.Scale(length)), jacarandaPinnaRachis)
	side := maths.YAxis.Cross(out).Unit()
	for k := range jacarandaLeaflets {
		base := at.Add(out.Scale(length * (jacarandaLeafletFrom +
			(1-jacarandaLeafletFrom)*float64(k)/jacarandaLeaflets)))
		for _, hand := range []float64{-1, 1} {
			away := out.Scale(jacarandaLeafletLean).Add(side.Scale(hand))
			p.leaflet(flowerLeaf, base, away, maths.YAxis, jacarandaLeaflet,
				jacarandaLeaflet*jacarandaLeafletWidth)
		}
	}
}
