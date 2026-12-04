package seasonal

import (
	"math"
	"reflect"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// willowKind is the weeping willow's row in the book.
const willowKind = "salix-sepulcralis"

// willowSeed is the seed the willow's tests grow it from.
const willowSeed = testSeed(7)

// willowPlan is the willow's profile and its scaffold, or the test's end.
func willowPlan(t *testing.T) (Profile, Plan) {
	t.Helper()
	profile, found := plantProfiles[willowKind]
	if !found {
		t.Fatalf("the book has no %s", willowKind)
	}
	plan, err := profile.Plan(willowSeed)
	if err != nil {
		t.Fatal(err)
	}
	return profile, plan
}

// placedBox is an attachment's box where it is placed.
func placedBox(one Attachment) maths.Box {
	return transformed(one.Bounds, one.Pose)
}

// The willow hangs many long shoots from its crown, the lowest ending
// within a few steps of length over its clearance and none through it,
// further under it than a leaf; most of its tips' shoots hang; and the
// same seed hangs the same shoots.
func TestWeepingShootsHangNearlyToTheGround(t *testing.T) {
	profile, plan := willowPlan(t)
	shoots, err := profile.Shoots(plan, "quick")
	if err != nil {
		t.Fatal(err)
	}
	asked := len(plan.tips) * profile.Weeping.Shoots
	if len(shoots) < asked/2 || len(shoots) < 1000 {
		t.Errorf("%d shoots hang of %d asked", len(shoots), asked)
	}
	floor, longest := math.Inf(1), 0.0
	for _, one := range shoots {
		box := placedBox(one)
		floor = math.Min(floor, box.Min.Y)
		longest = math.Max(longest, one.Pose.Origin.Y-box.Min.Y)
	}
	clear := profile.Weeping.Clearance
	if floor < clear-profile.LeafLength || floor > clear+.75 {
		t.Errorf("the lowest shoot ends %.2f m up, want from a leaf under "+
			"%g m to 0.75 m over it", floor, clear)
	}
	if longest < 5 {
		t.Errorf("the longest shoot hangs %.2f m, want 5 m or more", longest)
	}
	again, err := profile.Shoots(plan, "quick")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(shoots, again) {
		t.Error("one seed hung two crowns of shoots")
	}
}

// The shoots are drawn once a length and shared: however many hang, no
// more drawings of them than there are lengths, and no more of them than
// the cap.
func TestWeepingShootsAreSharedAndCapped(t *testing.T) {
	profile, plan := willowPlan(t)
	shoots, err := profile.Shoots(plan, "quick")
	if err != nil {
		t.Fatal(err)
	}
	drawn := map[*mesh.Mesh]bool{}
	for _, one := range shoots {
		drawn[one.Green] = true
	}
	if len(drawn) > int(plantValue("shoot-variants")) {
		t.Errorf("%d drawings of shoots, want at most %g", len(drawn),
			plantValue("shoot-variants"))
	}
	if len(shoots) > int(plantValue("maximum-shoots")) {
		t.Errorf("%d shoots, past the cap of %g", len(shoots),
			plantValue("maximum-shoots"))
	}
}

// withWeeping is the willow with its weeping block changed.
func withWeeping(change func(*Weeping)) Profile {
	profile := plantProfiles[willowKind]
	weeping := *profile.Weeping
	change(&weeping)
	profile.Weeping = &weeping
	return profile
}

// A weeping block that cannot hang is refused when the book is read: no
// shoots, more over the crown than the cap, no arch, a shortest longer
// than the longest, a clearance under the ground, more leaves to a shoot
// than its cap, no radius, an arch of no number. The willow as written
// is not.
func TestAWeepingBlockThatCannotHangIsRefused(t *testing.T) {
	if err := plantProfiles[willowKind].valid(); err != nil {
		t.Fatalf("the willow as written is refused: %v", err)
	}
	for name, change := range map[string]func(*Weeping){
		"no shoots":       func(w *Weeping) { w.Shoots = 0 },
		"past the cap":    func(w *Weeping) { w.Shoots = 1000 },
		"no arch":         func(w *Weeping) { w.Arch = 0 },
		"shortest longer": func(w *Weeping) { w.Shortest = w.Longest + 1 },
		"underground":     func(w *Weeping) { w.Clearance = -1 },
		"leaves past cap": func(w *Weeping) { w.Spacing = .001 },
		"no radius":       func(w *Weeping) { w.Radius = 0 },
		"no number":       func(w *Weeping) { w.Arch = math.NaN() },
	} {
		if err := withWeeping(change).valid(); err == nil {
			t.Errorf("%s: a weeping block that cannot hang was read", name)
		}
	}
}

// besideSegment is how far a point lies from the segment between two
// others.
func besideSegment(point, from, to maths.Vec) float64 {
	run := to.Sub(from)
	share := math.Max(0, math.Min(1, point.Sub(from).Dot(run)/run.Dot(run)))
	return point.Sub(from.Add(run.Scale(share))).Len()
}

// The willow's bole leans: the tops of its stems stand off their feet,
// on the whole, by at least half the lean its smallest tree would have.
// Each stem carries its burls, between the least and the most, and each
// burl stands out through the bark of the nearest stem.
func TestABoleLeansAndCarriesBurls(t *testing.T) {
	profile, plan := willowPlan(t)
	stems := plan.axes[:profile.Stems]
	var off maths.Vec
	for _, stem := range stems {
		off = off.Add(stem.end.Sub(stem.root))
	}
	off = off.Scale(1 / float64(len(stems)))
	lean := math.Hypot(off.X, off.Z)
	if want := profile.Scale.Minimum * profile.Bole.Lean / 2; lean < want {
		t.Errorf("the bole leans %.2f m, want %.2f m or more", lean, want)
	}
	least := profile.Stems * profile.Bole.Burls.Minimum
	most := profile.Stems * profile.Bole.Burls.Maximum
	if len(plan.burls) < least || len(plan.burls) > most {
		t.Errorf("%d burls, want from %d to %d", len(plan.burls), least, most)
	}
	for _, burl := range plan.burls {
		nearest := stems[0]
		for _, stem := range stems {
			if besideSegment(burl.root, stem.root, stem.end) <
				besideSegment(burl.root, nearest.root, nearest.end) {
				nearest = stem
			}
		}
		out := besideSegment(burl.end, nearest.root, nearest.end)
		if out <= nearest.tip {
			t.Errorf("a burl ends %.3f m from its stem's line, inside "+
				"its bark", out)
		}
	}
}

// withBole is the willow with its bole changed.
func withBole(change func(*Bole)) Profile {
	profile := plantProfiles[willowKind]
	bole := *profile.Bole
	change(&bole)
	profile.Bole = &bole
	return profile
}

// A bole that cannot stand is refused when the book is read: a lean less
// than none, past the trunk's height or of no number; fewer burls than
// none, a least past the most, a most past the cap; a burl of no width
// or as wide as its stem. A profile with no bole stands upright with no
// burls.
func TestABoleThatCannotStandIsRefused(t *testing.T) {
	for name, change := range map[string]func(*Bole){
		"leans back":      func(b *Bole) { b.Lean = -.1 },
		"leans over":      func(b *Bole) { b.Lean = 1 },
		"leans nowhere":   func(b *Bole) { b.Lean = math.NaN() },
		"fewer than none": func(b *Bole) { b.Burls.Minimum = -1 },
		"least past most": func(b *Bole) {
			b.Burls.Minimum = b.Burls.Maximum + 1
		},
		"past the cap": func(b *Bole) { b.Burls.Maximum = 1000 },
		"no width":     func(b *Bole) { b.Burl = 0 },
		"all the stem": func(b *Bole) { b.Burl = 1 },
	} {
		if err := withBole(change).valid(); err == nil {
			t.Errorf("%s: a bole that cannot stand was read", name)
		}
	}
	profile := plantProfiles[willowKind]
	profile.Bole = nil
	plan, err := profile.Plan(willowSeed)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.burls) != 0 || profile.leaning(willowSeed, 1).Len() != 0 {
		t.Error("a profile with no bole grew burls or leaned")
	}
}
