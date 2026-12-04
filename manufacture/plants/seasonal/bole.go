package seasonal

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/manufacture/branching"
	"github.com/janearc/slayer/maths"
)

// Bole is how a tree's trunk stands, an optional block of a profile: how
// far the tops of its stems stand off their feet, all one way, as a share
// of the tree's scale; how many burls each stem carries, from the least
// to the most; and how wide a burl is for the stem where it stands, as a
// share of the stem's radius there. It is made of the same round wood as
// every other axis: a burl is a short stub out through the bark.
type Bole struct {
	Lean  float64
	Burls struct{ Minimum, Maximum int }
	Burl  float64
}

// boleRow is the seed row a bole's lean and burls are drawn from: beyond
// the rows of the stems and their roots.
const boleRow = 120

// the places a burl's own draws are taken from in its stem's seed.
const (
	burlHeight = iota
	burlTurn
	burlWide
)

// validBole refuses a bole that cannot stand: a lean that is not a
// number, is less than none or passes the trunk's own height; a count of
// burls less than none, falling, or past its cap; a burl of no width or
// as wide as its stem. A profile without one is valid.
func (profile Profile) validBole() error {
	bole := profile.Bole
	if bole == nil {
		return nil
	}
	switch {
	case math.IsNaN(bole.Lean) || bole.Lean < spaceZero ||
		bole.Lean > profile.Trunk:
		return fmt.Errorf("manufacture: the bole of %s leans %g, from none "+
			"to its trunk's %g", profile.Kind, bole.Lean, profile.Trunk)
	case bole.Burls.Minimum < spaceZero ||
		bole.Burls.Maximum < bole.Burls.Minimum ||
		bole.Burls.Maximum > int(profile.value("maximum-burls")):
		return fmt.Errorf("manufacture: invalid burl count for %s",
			profile.Kind)
	case !positive(bole.Burl) || bole.Burl >= spaceOne:
		return fmt.Errorf("manufacture: a burl of %s is %g of its stem, "+
			"more than none and less than all", profile.Kind, bole.Burl)
	}
	return nil
}

// leaning is how far a bole's stems stand off their feet at their tops,
// all one way, the way the seed turns: none for a profile with no bole.
func (profile Profile) leaning(from branching.Seed, scale float64) maths.Vec {
	if profile.Bole == nil {
		return maths.V(spaceZero, spaceZero, spaceZero)
	}
	turn := fullTurn * from.Draw(picking, boleRow, spaceZero)
	sine, cosine := math.Sincos(turn)
	far := scale * profile.Bole.Lean
	return maths.V(far*cosine, spaceZero, far*sine)
}

// burls are the knobs a bole's stems carry, an even chance of each count
// from the least to the most on each stem: none for a profile with no
// bole.
func (profile Profile) burls(stems []plantAxis, from branching.Seed) []plantAxis {
	bole := profile.Bole
	if bole == nil {
		return nil
	}
	counts := span{least: float64(bole.Burls.Minimum),
		most: float64(bole.Burls.Maximum)}
	var knobs []plantAxis
	for index, stem := range stems {
		grown := from.Sprout(boleRow, index)
		for knob := range counts.count(grown.Draw(picking, spaceZero, spaceZero)) {
			knobs = append(knobs, profile.burl(stem, grown, knob))
		}
	}
	return knobs
}

// burl is one knob on a stem: from the stem's middle at a height between
// the lowest and highest a burl stands, out through its bark at a turn,
// rising a little, as wide as the burl share of the stem there, and
// standing proud of the bark by its reach.
func (profile Profile) burl(stem plantAxis, grown branching.Seed,
	knob int) plantAxis {
	run := stem.end.Sub(stem.root)
	heights := span{least: profile.value("burl-lowest"),
		most: profile.value("burl-highest")}
	share := heights.pick(grown.Draw(growing, knob, burlHeight))
	girth := stem.radius + (stem.tip-stem.radius)*share
	rise := profile.value("burl-rise-deg") * maths.Degree
	sine, cosine := math.Sincos(fullTurn * grown.Draw(growing, knob, burlTurn))
	level, up := math.Cos(rise), math.Sin(rise)
	out := maths.Upright(run).Out(maths.V(cosine*level, up, sine*level))
	wide := girth * profile.Bole.Burl * (spaceOne +
		profile.value("root-variation")*grown.Swing(growing, knob, burlWide))
	root := stem.root.Add(run.Scale(share))
	end := root.Add(out.Scale(girth + wide*profile.value("burl-reach")))
	return plantAxis{root: root, end: end, radius: wide,
		tip: wide * profile.value("burl-tip"), seed: grown}
}
