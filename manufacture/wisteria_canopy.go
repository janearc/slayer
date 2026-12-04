package manufacture

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/janearc/slayer/manufacture/plants/flowering"
	"github.com/janearc/slayer/maths"
)

// A wisteria canopy is the kind japanese-wisteria grown over a span, the
// way a trained wisteria covers a pergola: trunks twining up from the
// ground along both sides, vines along both sides and across the top,
// a closed roof of leaves over it, and racemes hanging the whole length.
//
// It runs along the thing's own x axis, from its origin to the span's
// length, across z from minus half its width to plus half, and its top is
// at the span's height over the origin. Hung, it brings nothing to hang
// from; otherwise it brings a post at each trunk and a beam along each side.

// WisteriaCanopy is what a set says of a wisteria grown over a span: its
// length, width and height in metres; how many trunks stand along each
// side, from end to end, two (the ends) when it says none; and whether it
// hangs from a structure the set builds, and so brings no posts.
type WisteriaCanopy struct {
	Length, Width, Height float64
	Trunks                int
	Hung                  bool
}

// wisteriaCanopy is the kind japanese-wisteria over a span.
type wisteriaCanopy struct{ canopy WisteriaCanopy }

// The spans a canopy may have, in metres, and how many trunks a side may
// have. Picked: from a single bay to a long walk, and few enough that the
// wood stays affordable.
const (
	wisteriaLeastLength = 1.0
	wisteriaMostLength  = 100.0
	wisteriaLeastWidth  = .5
	wisteriaMostWidth   = 8.0
	wisteriaLeastHeight = 1.5
	wisteriaMostHeight  = 6.0
	wisteriaLeastTrunks = 2
	wisteriaMostTrunks  = 64
)

// The wisteria's sizes, in metres. Wisteria floribunda, the Japanese
// wisteria, twines clockwise and grows woody trunks that, trained on a
// pergola, cover it; its pinnate leaves are 25 to 35 cm long, of 11 to 19
// leaflets each 4 to 8 cm; its pea flowers, about 2 cm, hang in racemes
// 15 to 50 cm long that open from the base.
//
// Recalled, not read this session, from
// en.wikipedia.org/wiki/Wisteria_floribunda and the kind's catalogue
// reference, plants.ces.ncsu.edu/plants/wisteria-floribunda/.
const (
	// wisteriaShortest and wisteriaLongest are a raceme's length.
	wisteriaShortest = .15
	wisteriaLongest  = .50
	// wisteriaFlower is a flower's spread, about 2 cm.
	wisteriaFlower = .02
	// wisteriaLeaf is a leaf's length and wisteriaLeaflet a leaflet's.
	wisteriaLeaf    = .30
	wisteriaLeaflet = .06
	// wisteriaTrunkRadius is a trunk's radius over its flared foot, picked
	// by eye for an old vine's trunk of about 14 cm across.
	wisteriaTrunkRadius = .07
)

// How an old trunk wanders, picked by eye: it is two or three stems
// braided round its post, each a share as thick as a lone trunk, each
// wandering from the even twine by shares of its radius about the post,
// its pitch and its thickness, the strays changing smoothly between knots
// evenly up its height; and it keeps clear of a 0.15 m square post, whose
// half diagonal is 0.106 m (the arbor's post, read from its gadget file).
const (
	wisteriaLeastStems  = 2
	wisteriaMostStems   = 3
	wisteriaStemShare   = .75
	wisteriaTwineStray  = .3
	wisteriaPitchStray  = .85
	wisteriaGirthStray  = .3
	wisteriaKnots       = 5
	wisteriaTrunkJoints = 44
	wisteriaPostClear   = .11
	// wisteriaTrunkThinning is the share of its radius a stem loses from
	// its foot to its top.
	wisteriaTrunkThinning = .45
	// wisteriaTrunkSink is how far a stem's foot starts under the ground.
	wisteriaTrunkSink = .06
)

// How an old trunk's stems fuse, picked by eye: each stem flares at its
// foot to twice its girth, easing to none a share of the way up; below a
// share of the height the stems are one foot, their turns about the post
// drawn together to a small share of their braided spacing, and they part
// over a further share; once, at a seeded share of the height between the
// lowest and the highest, they come together again over a half width.
const (
	wisteriaFootFlare   = 1.0
	wisteriaFootHeight  = .14
	wisteriaFusedSpread = .08
	wisteriaFusedBelow  = .12
	wisteriaParting     = .14
	wisteriaJoinLowest  = .4
	wisteriaJoinHighest = .8
	wisteriaJoinWidth   = .08
	// wisteriaJoinSwell is the share each stem swells by where the stems
	// join, as old fused wood does.
	wisteriaJoinSwell = .25
)

// joining is how near a share of a trunk's height is to where its stems
// join, eased: one there, none a half width away or further.
func joining(share, join float64) float64 {
	near := math.Max(0, 1-math.Abs(share-join)/wisteriaJoinWidth)
	return (1 - math.Cos(math.Pi*near)) / 2
}

// The strays of a stem of a trunk, each drawn from its own place in the
// seed.
const (
	strayTwine = iota
	strayPitch
	strayGirth
	// strays is how many strays a stem has.
	strays
)

// How the canopy is laid out, in metres, picked by eye: how far below
// its top a raceme hangs from, and how far that strays; how far the
// racemes and leaves reach past each side; how far a trunk twines from
// its line and how often it turns; how far apart the vines across the top
// lie; how far a raceme sways from hanging straight.
const (
	wisteriaHang      = .20
	wisteriaHangStray = .04
	wisteriaOverhang  = .12
	wisteriaTwine     = .17
	wisteriaTwists    = 3.5
	wisteriaCrossStep = .25
	wisteriaSway      = .06
)

// The canopy's density, per square metre of its top, and its caps. The
// single bay hangs about 22 racemes a square metre; a canopy hangs three
// times that, so that from under it the roof reads as one hanging sheet
// of flower. Leaves lie over the top, densely enough to close it, and a
// third as many hang among the racemes. Picked, by eye.
const (
	wisteriaRacemeDensity = 64
	wisteriaSprayDensity  = 36
	wisteriaUnderDensity  = 12
	// wisteriaMostRacemes, wisteriaMostSprays and wisteriaMostUnder are
	// the caps: a longer or wider span spreads as many, further apart.
	wisteriaMostRacemes = 16000
	wisteriaMostSprays  = 12000
	wisteriaMostUnder   = 4000
)

// wisteriaRacemeShapes and wisteriaSprayShapes are how many different
// racemes and leaf sprays are drawn once and shared by every canopy.
const (
	wisteriaRacemeShapes = 8
	wisteriaSprayShapes  = 3
)

// The parts of the seed a canopy draws from: where each raceme hangs and
// how; where each leaf spray lies and how; where the leaves among the
// racemes hang; the trunks' turns; the vines' strays.
const (
	racemeDraws = 10 + iota*2
	sprayDraws
	underDraws
	trunkDraws
	vineDraws
)

// The colours of the racemes, as linear reflectances: pale violet, lilac
// (the colour lilac, #C8A2C8) and a lilac white, from W. floribunda's
// violet, lilac and white forms. The hexes but lilac's are picked by eye;
// each is converted from sRGB. The shares of each are picked by eye.
var (
	wisteriaPaleViolet = plain("pale violet wisteria", .485, .366, .768)
	wisteriaLilac      = plain("lilac wisteria", .578, .361, .578)
	wisteriaWhite      = plain("white wisteria", .807, .761, .872)
	// wisteriaShares are where each colour's share ends, in order.
	wisteriaShares = [...]float64{.45, .80, 1}
	// wisteriaRecolour is where each colour's raceme draws its flowers:
	// pale violet in the petals' own slot, lilac in its own, and white,
	// banners and all, in its own.
	wisteriaRecolour = [...]map[slot]slot{nil, {flowerPetal: flowerLilac},
		{flowerPetal: flowerWhite, flowerThroat: flowerWhite}}
)

// Wisteria is the kind japanese-wisteria grown over a span. It refuses a
// length, width, height or count of trunks outside the canopy's least and
// most.
func Wisteria(canopy WisteriaCanopy) (Kind, error) {
	if canopy.Trunks == 0 {
		canopy.Trunks = wisteriaLeastTrunks
	}
	for _, check := range []struct {
		what               string
		value, least, most float64
	}{
		{"length", canopy.Length, wisteriaLeastLength, wisteriaMostLength},
		{"width", canopy.Width, wisteriaLeastWidth, wisteriaMostWidth},
		{"height", canopy.Height, wisteriaLeastHeight, wisteriaMostHeight},
		{"trunks", float64(canopy.Trunks), wisteriaLeastTrunks,
			wisteriaMostTrunks},
	} {
		if !(check.value >= check.least && check.value <= check.most) {
			return Kind{}, fmt.Errorf("manufacture: a wisteria canopy's %s "+
				"is from %g to %g, not %g", check.what, check.least,
				check.most, check.value)
		}
	}
	return Kind{name: "japanese-wisteria", how: wisteriaCanopy{canopy}}, nil
}

// canopyLayout is where a canopy's parts stand in the thing's own frame:
// the feet of its trunks and of the posts it brings, its racemes and its
// leaf sprays.
type canopyLayout struct {
	trunks, posts []maths.Vec
	racemes       []canopyRaceme
	sprays        []canopySpray
}

// canopyRaceme is one raceme: where its top hangs, which of the shared
// racemes it is, and which colour.
type canopyRaceme struct {
	at            maths.Subspace
	shape, colour int
}

// canopySpray is one leaf spray: where it lies and which of the shared
// sprays it is.
type canopySpray struct {
	at    maths.Subspace
	shape int
}

// layout is where everything of the canopy stands, from a seed.
func (row wisteriaCanopy) layout(from seed) canopyLayout {
	c := row.canopy
	var made canopyLayout
	for i := range c.Trunks {
		x := c.Length * float64(i) / float64(c.Trunks-1)
		for _, side := range []float64{-1, 1} {
			made.trunks = append(made.trunks, maths.V(x, 0, side*c.Width/2))
		}
	}
	if !c.Hung {
		made.posts = slices.Clone(made.trunks)
	}
	made.racemes = row.racemes(from)
	made.sprays = append(row.sprays(from, sprayDraws, wisteriaSprayDensity,
		wisteriaMostSprays), row.sprays(from, underDraws,
		wisteriaUnderDensity, wisteriaMostUnder)...)
	return made
}

// canopyGrid is how many cells along and across cover a length and a
// width at a density per square metre: fewer and larger, in proportion,
// when that many would pass a cap.
func canopyGrid(length, width, density float64, most int) (int, int) {
	along := max(1, int(math.Round(length*math.Sqrt(density))))
	across := max(1, int(math.Round(width*math.Sqrt(density))))
	if along*across > most {
		shrink := math.Sqrt(float64(most) / float64(along*across))
		along = max(1, int(float64(along)*shrink))
		across = max(1, int(float64(across)*shrink))
	}
	return along, across
}

// scatter is one point in each cell of a grid over the canopy's top, from
// its start to its length and across its width and an overhang either
// side, each moved within its cell by the seed, at no height.
func (row wisteriaCanopy) scatter(from seed, part int, density float64,
	most int) []maths.Vec {
	c := row.canopy
	wide := c.Width + 2*wisteriaOverhang
	along, across := canopyGrid(c.Length, wide, density, most)
	points := make([]maths.Vec, 0, along*across)
	for i := range along {
		for k := range across {
			cell := i*across + k
			x := c.Length * (float64(i) + from.draw(part, cell, 0)) /
				float64(along)
			z := wide * ((float64(k)+from.draw(part, cell, 1))/
				float64(across) - .5)
			points = append(points, maths.V(x, 0, z))
		}
	}
	return points
}

// racemes are the canopy's racemes, hanging from just under its top.
func (row wisteriaCanopy) racemes(from seed) []canopyRaceme {
	points := row.scatter(from, racemeDraws, wisteriaRacemeDensity,
		wisteriaMostRacemes)
	made := make([]canopyRaceme, len(points))
	for i, at := range points {
		at.Y = row.canopy.Height - wisteriaHang +
			wisteriaHangStray*from.swing(racemeDraws+1, i, 0)
		heading := fullTurn * from.draw(racemeDraws+1, i, 1)
		shape := int(from.draw(racemeDraws+1, i, 2) * wisteriaRacemeShapes)
		colour := 0
		for wisteriaShares[colour] <= from.draw(racemeDraws, i, 2) {
			colour++
		}
		made[i] = canopyRaceme{at: placed(at, heading,
			wisteriaSway*from.swing(racemeDraws, i, 3)), shape: shape,
			colour: colour}
	}
	return made
}

// sprays are a layer of leaf sprays: over the top for the sprays' own
// draws, lying a little tipped, and for the under draws hanging among
// the racemes, drooping.
func (row wisteriaCanopy) sprays(from seed, part int, density float64,
	most int) []canopySpray {
	points := row.scatter(from, part, density, most)
	made := make([]canopySpray, len(points))
	for i, at := range points {
		height, tilt := .03+.10*from.draw(part+1, i, 0),
			.3*from.swing(part+1, i, 1)
		if part == underDraws {
			height, tilt = -.05-.15*from.draw(part+1, i, 0),
				-.2-.3*from.draw(part+1, i, 1)
		}
		at.Y = row.canopy.Height + height
		made[i] = canopySpray{at: placed(at, fullTurn*from.draw(part, i, 2),
			tilt), shape: int(from.draw(part+1, i, 2) * wisteriaSprayShapes)}
	}
	return made
}

// wisteriaShared is the racemes and leaf sprays every canopy shares.
type wisteriaShared struct{ racemes, sprays []shared }

// wisteriaDrawings are the shared racemes and sprays, drawn once.
var wisteriaDrawings = sync.OnceValues(func() (wisteriaShared, error) {
	var made wisteriaShared
	for shape := range wisteriaRacemeShapes {
		one, err := sharedOf(func(p *floweringPlant) { p.wisteriaRaceme(shape) })
		if err != nil {
			return made, err
		}
		made.racemes = append(made.racemes, one)
	}
	for shape := range wisteriaSprayShapes {
		one, err := sharedOf(func(p *floweringPlant) { p.wisteriaSpray(shape) })
		if err != nil {
			return made, err
		}
		made.sprays = append(made.sprays, one)
	}
	return made, nil
})

// made is the canopy from a seed: its wood drawn whole, its racemes and
// leaves placed from the shared drawings.
func (row wisteriaCanopy) made(from seed) (good, error) {
	drawings, err := wisteriaDrawings()
	if err != nil {
		return good{}, err
	}
	p := dressedFlowering(wisteria)
	p.dressed[flowerPetal] = wisteriaPaleViolet
	p.dressed[flowerLilac] = wisteriaLilac
	p.dressed[flowerWhite] = wisteriaWhite
	layout := row.layout(from)
	row.wood(&p, layout, from)
	for _, one := range layout.racemes {
		p.place(drawings.racemes[one.shape], one.at,
			wisteriaRecolour[one.colour])
	}
	for _, one := range layout.sprays {
		p.place(drawings.sprays[one.shape], one.at, nil)
	}
	return p.finished()
}

// extent is the box of the canopy: its span, and the leaves, racemes and
// trunks that reach past it.
func (row wisteriaCanopy) extent(seed) (maths.Box, error) {
	c := row.canopy
	reach := c.Width/2 + wisteriaOverhang + wisteriaLeaf + .1
	return basinBox(-wisteriaLeaf-.2, -.1, -reach,
		c.Length+wisteriaLeaf+.2, c.Height+wisteriaLeaf, reach), nil
}

// wood is the canopy's trunks, the posts and beams it brings when it is
// not hung, the vines along both sides and the vines across the top.
func (row wisteriaCanopy) wood(p *floweringPlant, layout canopyLayout,
	from seed) {
	c := row.canopy
	for i, foot := range layout.trunks {
		for _, stem := range trunkStems(foot, c.Height, from, i) {
			p.meshes[flowerWood] = append(p.meshes[flowerWood],
				cherryBough(7, stem...).skin(cut{})...)
		}
	}
	for _, foot := range layout.posts {
		p.beam(.06, foot.Sub(maths.V(0, .06, 0)), foot.Add(
			maths.V(0, c.Height, 0)))
	}
	for _, side := range []float64{-1, 1} {
		z := side * c.Width / 2
		if !c.Hung {
			p.beam(.05, maths.V(-.1, c.Height-wisteriaHang, z),
				maths.V(c.Length+.1, c.Height-wisteriaHang, z))
		}
		for strand := range 2 {
			p.beamVine(c, z, float64(strand)*math.Pi+
				fullTurn*from.draw(vineDraws, int(side+1), strand))
		}
	}
	for k := range int(c.Length/wisteriaCrossStep) + 1 {
		p.crossVine(c, float64(k)*wisteriaCrossStep, from, k)
	}
}

// beam is a straight round length of wood between two points.
func (p *floweringPlant) beam(radius float64, a, b maths.Vec) {
	p.meshes[flowerWood] = append(p.meshes[flowerWood], cherryBough(7,
		woodJoint{a, radius}, woodJoint{b, radius}).skin(cut{})...)
}

// vine is wood through points, thinning by a share from its first to
// its last.
func (p *floweringPlant) vine(radius, thinning float64, points []maths.Vec) {
	joints := make([]woodJoint, len(points))
	for i, point := range points {
		share := float64(i) / float64(len(points)-1)
		joints[i] = woodJoint{point, radius * (1 - thinning*share)}
	}
	p.meshes[flowerWood] = append(p.meshes[flowerWood],
		cherryBough(7, joints...).skin(cut{})...)
}

// trunkStems are the stems of the trunk at a foot, the index'th, each its
// joints from just under the ground up to just under the canopy's top:
// two or three by the seed, one fused foot that parts into stems braided
// about the post, each starting its twine at its own share of a turn
// after the trunk's own start, that come together again once higher up.
func trunkStems(foot maths.Vec, height float64, from seed,
	index int) [][]woodJoint {
	count := wisteriaLeastStems + int(from.draw(trunkDraws, index, 1)*
		(wisteriaMostStems-wisteriaLeastStems+1))
	start := from.draw(trunkDraws, index, 0)
	join := wisteriaJoinLowest + (wisteriaJoinHighest-wisteriaJoinLowest)*
		from.draw(trunkDraws, index, 2)
	free := make([][]float64, count)
	for stem := range free {
		free[stem] = stemTurns(from, index*wisteriaMostStems+stem,
			start+float64(stem)/float64(count))
	}
	stems := make([][]woodJoint, count)
	for stem := range stems {
		stems[stem] = trunkStem(foot, height, from,
			index*wisteriaMostStems+stem, braided(free, stem, join), join)
	}
	return stems
}

// stemTurns are the turns about its post's line a stem would twine
// through alone, joint by joint, clockwise seen from above from a share of
// a turn: each step round the even twist's share, and more or less by its
// pitch's stray.
func stemTurns(from seed, stem int, start float64) []float64 {
	turns := make([]float64, wisteriaTrunkJoints+1)
	turn := -fullTurn * start
	step := fullTurn * wisteriaTwists / wisteriaTrunkJoints
	for i := range turns {
		turns[i] = turn
		share := float64(i) / wisteriaTrunkJoints
		turn -= step * (1 + wisteriaPitchStray*
			wander(from, stem*strays+strayPitch, share))
	}
	return turns
}

// braided is the turns a trunk's stem twines through among its fellows:
// at each joint the stems' mean turn, and the stem's own way from it as
// far as together lets it stray there.
func braided(free [][]float64, stem int, join float64) []float64 {
	turns := make([]float64, len(free[stem]))
	for i := range turns {
		mean := 0.0
		for _, each := range free {
			mean += each[i] / float64(len(free))
		}
		share := float64(i) / float64(len(turns)-1)
		turns[i] = mean + together(share, join)*(free[stem][i]-mean)
	}
	return turns
}

// together is how far a trunk's stems stray from their mean turn at a
// share of its height, from the fused spread to all of their own way: the
// fused spread at the foot, parting above it, and fused again about the
// share where they join.
func together(share, join float64) float64 {
	parted := math.Min(1, math.Max(0,
		(share-wisteriaFusedBelow)/wisteriaParting))
	apart := (1 - math.Cos(math.Pi*parted)) / 2 * (1 - joining(share, join))
	return wisteriaFusedSpread + (1-wisteriaFusedSpread)*apart
}

// trunkStem is one stem of a trunk, through the turns it twines about its
// post's line: it lies out from the line by the twine and its stray but
// never inside the post's clearance, and it thins from its flared foot,
// thicker or thinner by its girth's stray, swelling where the stems join.
func trunkStem(foot maths.Vec, height float64, from seed, stem int,
	turns []float64, join float64) []woodJoint {
	rise := height - wisteriaHang/2
	joints := make([]woodJoint, len(turns))
	for i, turn := range turns {
		share := float64(i) / float64(len(turns)-1)
		stray := func(what int) float64 {
			return wander(from, stem*strays+what, share)
		}
		flare := math.Max(0, 1-share/wisteriaFootHeight)
		girth := wisteriaTrunkRadius * wisteriaStemShare *
			(1 - wisteriaTrunkThinning*share) *
			(1 + wisteriaGirthStray*stray(strayGirth)) *
			(1 + wisteriaFootFlare*flare*flare) *
			(1 + wisteriaJoinSwell*joining(share, join))
		out := math.Max(wisteriaPostClear+girth,
			wisteriaTwine*(1+wisteriaTwineStray*stray(strayTwine)))
		joints[i] = woodJoint{foot.Add(maths.V(out*math.Cos(turn),
			rise*share-wisteriaTrunkSink, out*math.Sin(turn))), girth}
	}
	return joints
}

// wander is a smooth stray from minus one to one at a share of a stem's
// height: the seed's swings at evenly spaced knots, eased from each to
// the next.
func wander(from seed, index int, share float64) float64 {
	at := share * wisteriaKnots
	knot := min(int(at), wisteriaKnots-1)
	ease := (1 - math.Cos(math.Pi*(at-float64(knot)))) / 2
	low := from.swing(trunkDraws+1, index, knot+knotPlace)
	high := from.swing(trunkDraws+1, index, knot+knotPlace+1)
	return low + (high-low)*ease
}

// knotPlace is the first place a stem's knots are drawn from in the seed,
// past the places sprouts and pieces are drawn from.
const knotPlace = pieces + 1

// beamVine is a vine along one side of the canopy, end to end, twisting
// about the side's line where the racemes hang from, from a phase.
func (p *floweringPlant) beamVine(c WisteriaCanopy, z, phase float64) {
	const step, twist, around = .15, .9, .07
	var points []maths.Vec
	for x := -.1; x <= c.Length+.1; x += step {
		a := phase + fullTurn*x/twist
		points = append(points, maths.V(x,
			c.Height-wisteriaHang+around*math.Sin(a), z+around*math.Cos(a)))
	}
	p.vine(.03, .3, points)
}

// crossVine is a vine across the top of the canopy, side to side, near a
// point along it, wandering a little over the top.
func (p *floweringPlant) crossVine(c WisteriaCanopy, x float64, from seed,
	index int) {
	const joints = 9
	x = math.Min(math.Max(x+.05*from.swing(vineDraws+1, index, 0), 0),
		c.Length)
	points := make([]maths.Vec, joints)
	for i := range points {
		share := float64(i) / (joints - 1)
		points[i] = maths.V(x+.04*from.swing(vineDraws+1, index, i%3+1),
			c.Height+.025+.02*math.Sin(fullTurn*share+float64(index)),
			(c.Width+.16)*(share-.5))
	}
	p.vine(.016, .3, points)
}

// wisteriaRaceme is one raceme of a length between the shortest and the
// longest by its shape, its top at the origin and its stalk running up
// to where it hangs from: its flowers in threes at nodes down its axis,
// open at the top and smaller toward the tip, where they open last.
func (p *floweringPlant) wisteriaRaceme(shape int) {
	length := wisteriaShortest + (wisteriaLongest-wisteriaShortest)*
		float64(shape)/(wisteriaRacemeShapes-1)
	nodes := 10 + int(length*44)
	p.meshes[flowerStalk] = flowering.Spindle[face](p.meshes[flowerStalk],
		maths.V(0, wisteriaHang, 0), maths.V(0, -length, 0), .004)
	for j := range nodes {
		down := float64(j) / float64(nodes)
		size := (1 - .5*down) * wisteriaFlower / .02
		node := maths.V(0, -length*down, 0)
		for k := range 3 {
			out := gardenDirection(float64(j)*2.39 + fullTurn*float64(k)/3 +
				float64(shape))
			bud := node.Add(out.Scale(.05 * size)).Add(maths.V(0, -.008, 0))
			p.meshes[flowerStalk] = flowering.Spindle[face](
				p.meshes[flowerStalk], node, bud, .0011)
			p.peaFlower(bud, out, size)
		}
	}
}

// peaFlower is a raised standard, two side wings and the keel of a pea
// flower, facing out, at a size.
func (p *floweringPlant) peaFlower(at, out maths.Vec, size float64) {
	p.flat(flowerThroat, at, out.Add(maths.YAxis.Scale(.5)), maths.YAxis,
		.022*size, .026*size, .007*size, .08)
	for _, hand := range []float64{-1, 1} {
		p.flat(flowerPetal, at, out.Add(out.Cross(maths.YAxis).Scale(hand*.56)),
			maths.YAxis, .028*size, .012*size, -.009*size, 0)
	}
	p.flat(flowerPetal, at, out, maths.YAxis, .031*size, .009*size,
		-.016*size, 0)
}

// wisteriaSpray is three pinnate leaves fanned out along x from the
// origin, drooping as they reach, each a rachis with six pairs of
// leaflets and one at its tip.
func (p *floweringPlant) wisteriaSpray(shape int) {
	const pairs = 6
	droop := .8 + .3*float64(shape)
	for leaf := range 3 {
		turn := .9*float64(leaf-1) + .3*float64(shape)
		along := gardenDirection(turn)
		side := along.Cross(maths.YAxis)
		point := func(share float64) maths.Vec {
			out := share * wisteriaLeaf
			return along.Scale(out).Add(maths.V(0, -droop*out*out, 0))
		}
		p.meshes[flowerLeaf] = flowering.Spindle[face](p.meshes[flowerLeaf],
			point(0), point(1), .0018)
		for pair := range pairs {
			at := point(.2 + .75*float64(pair)/pairs)
			for _, hand := range []float64{-1, 1} {
				p.flat(flowerLeaf, at, along.Add(side.Scale(hand*1.3)),
					maths.YAxis, wisteriaLeaflet, .022, .006, 0)
			}
		}
		p.flat(flowerLeaf, point(1), along, maths.YAxis, wisteriaLeaflet,
			.022, .006, 0)
	}
}
