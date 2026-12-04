package seasonal

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/manufacture/branching"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// Weeping is the shoots a tree lets hang from the tips of its crown, an
// optional block of a profile: how many hang from each tip; how much of a
// shoot's length arches out before it falls; how far above the ground the
// longest end; the shortest and the longest drawn; how far apart its
// leaves are along it; and its radius where it leaves the tip.
//
// Lengths are physical metres and do not grow with the tree. A shoot's
// leaves are the profile's own blade. The shoots are drawn once, a few
// lengths of them, and placed at every tip: a tree hangs many and keeps
// one copy of each length.
type Weeping struct {
	Shoots    int
	Arch      float64
	Clearance float64
	Shortest  float64
	Longest   float64
	Spacing   float64
	Radius    float64
}

// shootsRow is the seed row a tip's hanging shoots are drawn from: beyond
// the rows its children and cells are drawn from.
const shootsRow = 110

// the places a shoot's own draws are taken from in its tip's seed, and
// the place its clump's share is.
const (
	shootAlong = iota
	shootLength
	shootHeading
	shootClump
)

// shootKey is what changes one shared shoot: the leaf it bears, how it
// weeps, the detail and which of the lengths it is.
type shootKey struct {
	leaf    plantCellShape
	weeping Weeping
	detail  string
	variant int
}

// hangingShoot is one shared shoot: its wood, its leaves and its box.
type hangingShoot struct {
	wood, green *mesh.Mesh
	bounds      maths.Box
}

// validWeeping refuses a weeping block that cannot hang: a length that is
// not a number; fewer shoots than one, or more over the whole crown than
// the cap; an arch, a shoot or a radius of nothing, a shortest longer
// than the longest, a clearance under the ground; or a shoot with more
// leaves than its cap. A profile without one is valid.
func (profile Profile) validWeeping() error {
	weeping := profile.Weeping
	if weeping == nil {
		return nil
	}
	for _, value := range []float64{weeping.Arch, weeping.Clearance,
		weeping.Shortest, weeping.Longest, weeping.Spacing, weeping.Radius} {
		if math.IsNaN(value) || math.IsInf(value, spaceZero) ||
			math.Abs(value) > MaximumFigure {
			return fmt.Errorf("manufacture: non-finite weeping for %s",
				profile.Kind)
		}
	}
	tips := float64(profile.Stems) *
		math.Pow(float64(profile.Children), float64(profile.Orders))
	most := profile.value("maximum-shoots")
	switch {
	case weeping.Shoots < spaceOne || float64(weeping.Shoots)*tips > most:
		return fmt.Errorf("manufacture: %s hangs %d shoots from each of up "+
			"to %g tips, past the cap of %g", profile.Kind, weeping.Shoots,
			tips, most)
	case !positive(weeping.Arch) || weeping.Clearance < spaceZero ||
		!positive(weeping.Shortest) || weeping.Longest < weeping.Shortest ||
		!positive(weeping.Radius):
		return fmt.Errorf("manufacture: invalid weeping dimensions for %s",
			profile.Kind)
	case !positive(weeping.Spacing) || weeping.Longest/weeping.Spacing >
		profile.value("maximum-shoot-leaves"):
		return fmt.Errorf("manufacture: a shoot of %s bears more leaves "+
			"than its cap", profile.Kind)
	}
	return nil
}

// Shoots are the shoots a weeping tree hangs from the tips of its crown,
// each one of the shared shoots placed, stopping its clearance over the
// ground the plan was grown on. A tree that does not weep hangs none.
func (profile Profile) Shoots(plan Plan, detail string) ([]Attachment, error) {
	if profile.Weeping == nil {
		return nil, nil
	}
	ground := plan.ground
	if ground == nil {
		ground = flat
	}
	var hung []Attachment
	for _, index := range plan.tips {
		clump, err := profile.clumpAt(plan.axes[index], detail, ground)
		if err != nil {
			return nil, err
		}
		hung = append(hung, clump...)
	}
	return hung, nil
}

// clumpAt is the clump of shoots a tip hangs: all from its outer share,
// all hanging the clump's share of the drop under them, which the tip's
// seed picks from the least to all of it, each shoot a little shorter by
// its own.
func (profile Profile) clumpAt(axis plantAxis, detail string,
	ground Ground) ([]Attachment, error) {
	grown := axis.seed.Sprout(shootsRow, spaceZero)
	least := profile.value("shoot-clump-least")
	share := least + (spaceOne-least)*grown.Draw(picking, spaceZero,
		shootClump)
	var clump []Attachment
	for each := range profile.Weeping.Shoots {
		one, hangs, err := profile.hang(axis, grown, each, detail, ground,
			share)
		if err != nil {
			return nil, err
		}
		if hangs {
			clump = append(clump, one)
		}
	}
	return clump, nil
}

// hang is one shoot from a tip: from a point along the outer share of it,
// arching out the way the tip runs across the ground, strayed by the
// seed, and the longest of the shared lengths whose end hangs within the
// clump's share of the drop to the clearance over the ground, less by the
// seed. Where that is shorter than the shortest shoot it hangs none.
func (profile Profile) hang(axis plantAxis, grown branching.Seed, each int,
	detail string, ground Ground, clump float64) (Attachment, bool, error) {
	weeping := profile.Weeping
	run := axis.end.Sub(axis.root)
	back := profile.value("shoot-reach-share") *
		grown.Draw(growing, each, shootAlong)
	at := axis.end.Sub(run.Scale(back))
	stray := profile.value("shoot-heading-variation-deg") * maths.Degree *
		grown.Swing(growing, each, shootHeading)
	turn := outward(run, stray)
	shorter := profile.value("shoot-length-variation") *
		grown.Draw(growing, each, shootLength)
	want := math.Min(weeping.Longest, profile.shootFor(
		profile.dropUnder(at, turn, ground)*clump*(spaceOne-shorter)))
	if want < weeping.Shortest {
		return Attachment{}, false, nil
	}
	shared, err := profile.shoot(detail, profile.shootVariant(want))
	if err != nil {
		return Attachment{}, false, err
	}
	pose := maths.NewSubspace(at, turn, spaceOne)
	return Attachment{Wood: shared.wood, Green: shared.green,
		Bounds: shared.bounds, Pose: pose}, true, nil
}

// dropUnder is how far a shoot from a point, arching out along a turn,
// may fall to its clearance over the ground: over the higher of the
// ground under the point and under its arch's end, so neither where it
// leaves nor where it hangs straight is nearer the ground than that.
func (profile Profile) dropUnder(at maths.Vec, turn maths.Orientation,
	ground Ground) float64 {
	reach := at.Add(turn.Out(profile.archEnd()))
	under := math.Max(ground(at.X, at.Z), ground(reach.X, reach.Z))
	return at.Y - under - profile.Weeping.Clearance
}

// archEnd is where a shoot's whole arch ends in its own frame, x the way
// it arches and y up: how far out it reaches, and how far it falls.
func (profile Profile) archEnd() maths.Vec {
	path := profile.shootPath(profile.Weeping.Arch)
	return path[len(path)-spaceOne]
}

// outward is the turn that carries a shoot's x, the way it arches, to the
// way a tip runs across the ground, strayed by an angle. A tip that runs
// straight up arches the way the stray alone says.
func outward(run maths.Vec, stray float64) maths.Orientation {
	heading := math.Atan2(run.Z, run.X) + stray
	return maths.Rotation(maths.YAxis, -heading)
}

// shootFor is how long a shoot is whose end hangs a drop below its tip:
// the drop itself, while it is within the fall of the whole arch, and
// past that the whole arch and the rest of the drop hanging straight.
func (profile Profile) shootFor(drop float64) float64 {
	arch := profile.Weeping.Arch
	fall := -profile.archEnd().Y
	if drop <= fall {
		return drop
	}
	return drop - fall + arch
}

// shootSteps is how many steps of length lie between the shared shoots,
// one fewer than there are of them, and never none.
func (profile Profile) shootSteps() float64 {
	return math.Max(profile.value("shoot-variants")-spaceOne, spaceOne)
}

// shootLength is how long a variant of the shared shoots is: evenly from
// the shortest, the first, to the longest, the last.
func (profile Profile) shootLength(variant int) float64 {
	weeping := profile.Weeping
	return weeping.Shortest + (weeping.Longest-weeping.Shortest)*
		float64(variant)/profile.shootSteps()
}

// shootVariant is the longest of the shared shoots no longer than a
// length between the shortest and the longest.
func (profile Profile) shootVariant(want float64) int {
	weeping := profile.Weeping
	if weeping.Longest <= weeping.Shortest {
		return spaceZero
	}
	return int((want - weeping.Shortest) /
		(weeping.Longest - weeping.Shortest) * profile.shootSteps())
}

// shoot is one of the shared shoots, drawn once for its key within its
// profile book. Standalone profiles without a book do not keep them.
func (profile Profile) shoot(detail string, variant int) (*hangingShoot,
	error) {
	key := shootKey{leaf: profile.cellShape(), weeping: *profile.Weeping,
		detail: detail, variant: variant}
	if profile.cells != nil {
		if known, found := profile.cells.cells.Load(key); found {
			return known.(*hangingShoot), nil
		}
	}
	made, err := profile.drawShoot(profile.shootLength(variant), detail)
	if err != nil {
		return nil, err
	}
	if profile.cells == nil {
		return made, nil
	}
	actual, _ := profile.cells.cells.LoadOrStore(key, made)
	return actual.(*hangingShoot), nil
}

// drawShoot is a shoot of a length: its wood along its path and its
// leaves along that.
func (profile Profile) drawShoot(length float64, detail string) (
	*hangingShoot, error) {
	path := profile.shootPath(length)
	wood := profile.shootWood(path)
	green := profile.shootLeaves(path, detail)
	made := &hangingShoot{bounds: surfaceBox(wood, green)}
	var err error
	if made.wood, err = wood.meshed(); err != nil {
		return nil, err
	}
	if made.green, err = green.meshed(); err != nil {
		return nil, err
	}
	return made, nil
}

// shootPath is the joints of a shoot of a length in its own frame, x the
// way it arches and y up: it leaves its tip rising, turns over through
// its arch until it falls straight, then hangs straight down to its end.
func (profile Profile) shootPath(length float64) []maths.Vec {
	arch := math.Min(profile.Weeping.Arch, length)
	rise := profile.value("shoot-rise-deg") * maths.Degree
	turns := int(profile.value("shoot-arch-joints"))
	down := rise + math.Pi*spaceHalf
	at := maths.V(spaceZero, spaceZero, spaceZero)
	points := []maths.Vec{at}
	for joint := range turns {
		share := (float64(joint) + spaceHalf) / float64(turns)
		sine, cosine := math.Sincos(rise - down*share)
		at = at.Add(maths.V(cosine, sine, spaceZero).Scale(arch /
			float64(turns)))
		points = append(points, at)
	}
	hang := length - arch
	falls := int(math.Ceil(hang / profile.value("shoot-joint-length")))
	for joint := range falls {
		drop := hang * float64(joint+spaceOne) / float64(falls)
		points = append(points, at.Sub(maths.YAxis.Scale(drop)))
	}
	return points
}

// shootWood is one closed tube through a shoot's path, a ring about each
// joint square to the path there, its radius falling evenly from the
// shoot's own at its tip to the twig taper's share of that at its end.
// The path lies in the shoot's upright plane, so every ring is turned
// alike about it and the tube does not twist.
func (profile Profile) shootWood(path []maths.Vec) surface {
	sides := int(profile.value("twig-sides"))
	top := profile.Weeping.Radius
	end := top * profile.value("twig-taper")
	last := len(path) - spaceOne
	rings := make([][]maths.Vec, len(path))
	for joint, at := range path {
		radius := top + (end-top)*float64(joint)/float64(last)
		along := path[min(joint+spaceOne, last)].
			Sub(path[max(joint-spaceOne, spaceZero)]).Unit()
		across := maths.ZAxis.Cross(along)
		rings[joint] = make([]maths.Vec, sides)
		for corner := range sides {
			sine, cosine := math.Sincos(fullTurn * float64(corner) /
				float64(sides))
			rings[joint][corner] = at.Add(across.Scale(radius * cosine)).
				Add(maths.ZAxis.Scale(radius * sine))
		}
	}
	return geometry.Loft[face](rings)
}

// shootLeaves is the leaves along a shoot's path, a spacing apart from
// half a spacing down it, each leaning off the shoot by the leaf angle
// and turned round it by the divergence from the leaf before.
func (profile Profile) shootLeaves(path []maths.Vec, detail string) surface {
	blade := profile.blade().skin(cut{around: shootLeafSides(profile, detail)})
	lean := profile.value("shoot-leaf-angle-deg") * maths.Degree
	turn := profile.value("shoot-leaf-divergence-deg") * maths.Degree
	spacing := profile.Weeping.Spacing
	var green surface
	along, leaf := spacing*spaceHalf, spaceZero
	for step := range len(path) - spaceOne {
		run := path[step+spaceOne].Sub(path[step])
		length := run.Len()
		frame := maths.Upright(run)
		for ; along < length; along += spacing {
			sine, cosine := math.Sincos(turn * float64(leaf))
			out := frame.Out(maths.V(math.Sin(lean)*cosine, math.Cos(lean),
				math.Sin(lean)*sine))
			at := path[step].Add(run.Scale(along / length))
			pose := maths.NewSubspace(at, maths.Upright(out), spaceOne)
			green = append(green, blade.placed(pose)...)
			leaf++
		}
		along -= length
	}
	return green
}

// shootLeafSides is how many strips a shoot's leaf is drawn in: the fine
// blade's at the finest detail, and else the shoot's own fewer, since a
// shoot bears its leaves by the hundred.
func shootLeafSides(profile Profile, detail string) int {
	if detail == "demo" {
		return int(profile.value("leaf-sides-demo"))
	}
	return int(profile.value("shoot-leaf-sides"))
}

// surfaceBox is the box that holds every face of the surfaces.
func surfaceBox(surfaces ...surface) maths.Box {
	box := maths.EmptyBounds()
	for _, each := range surfaces {
		for _, tri := range each {
			box = geometry.GrowBox(box, tri[:])
		}
	}
	return box
}
