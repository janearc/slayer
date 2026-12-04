package cereals

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
)

// the numbers the plant tests are made with
const (
	// plantSeed is the test plants' seed. Picked.
	plantSeed = 3
	// shortGrowth is a seedling's share of its growing. Picked: a week or
	// so after it is up.
	shortGrowth = 0.1
	// seedlingTall is the most a seedling that short stands, metres.
	// Picked: a hand's height.
	seedlingTall = 0.3
	// halfway is the middle of a leaf, as a share of its length; level is
	// a leaf running straight out, radians. Defined.
	halfway = 0.5
	level   = math.Pi / 2
	// angleTolerance is how near two angles must be to be one, radians.
	angleTolerance = 1e-9 // picked: a rounding
	// meshSeeds and meshVariants are how many seeds, and variants of
	// each, the mesh test makes; meshDay the day of each month it makes
	// them on, the set's. Picked: as many variants as a field makes.
	meshSeeds    = 8
	meshVariants = 8
	meshDay      = 23
	// manyFlags is how many flags the splayed ear of the mesh test has.
	// Picked: enough that some splay past straight down on every plant.
	manyFlags = 8
)

// A grown plant's leaves are broad straps that arch over: every leaf's
// tip runs below level, the outer half of every leaf below the ear hangs
// below level, the ear leaf is as wide as the profile says, and each leaf
// twists about its midrib by its tip as far as its roll, some of them by
// more than half the profile's.
func TestLeavesArchOverAndTwist(t *testing.T) {
	making := grownAt(t, carriedMaize(t).On(time.July, 30), Demo)
	stalk, leaves := making.stalkOf(0), making.profile.Leaves
	twisted := false
	for node := range stalk.shown {
		shape := making.leafOf(0, node, stalk)
		if shape.angleAt(whole) <= level || (node < making.profile.Ears.Node &&
			shape.angleAt(halfway) <= level) {
			t.Errorf("leaf %d runs %v at its middle and %v at its tip", node,
				shape.angleAt(halfway), shape.angleAt(whole))
		}
		if node == making.profile.Ears.Node && shape.width != leaves.Width {
			t.Errorf("the ear leaf is %v wide, want %v", shape.width,
				leaves.Width)
		}
		way := bearing(shape.out, shape.angleAt(whole))
		flat := shape.out.Cross(maths.YAxis).Unit()
		turned := math.Acos(min(shape.sideAt(way, whole).Dot(flat), whole))
		if math.Abs(turned-math.Abs(shape.roll)) > angleTolerance {
			t.Errorf("leaf %d turns %v by its tip, its roll %v", node, turned,
				shape.roll)
		}
		twisted = twisted || math.Abs(shape.roll) > leaves.Roll*maths.Degree*half
	}
	if !twisted {
		t.Error("no leaf twists by half the profile's roll")
	}
}

// carriedMaize is the carried book's maize, or the test stops.
func carriedMaize(t *testing.T) Profile {
	t.Helper()
	book, err := Read(BookName, Embedded())
	if err != nil {
		t.Fatal(err)
	}
	profile, found := book.Get("zea-mays")
	if !found {
		t.Fatal("the carried book has no maize")
	}
	return profile
}

// grownAt is a maker of the carried maize at a growth and a level.
func grownAt(t *testing.T, growth Growth, level int) maker {
	t.Helper()
	return maker{profile: carriedMaize(t), growth: growth,
		detail: details[level], seed: plantSeed}
}

// meanHeight is how high a skin's points stand on average.
func meanHeight(skin [][3]maths.Vec) float64 {
	total, count := 0.0, 0
	for _, face := range skin {
		for _, point := range face {
			total, count = total+point.Y, count+1
		}
	}
	return total / float64(count)
}

// faces is how many faces a plant has in all.
func faces(made plant) int {
	count := 0
	for _, skin := range made.skins {
		count += len(skin)
	}
	return count
}

// A green ear stands up from its node and a ripe one hangs below it.
func TestRipeEarsHangAndGreenEarsStand(t *testing.T) {
	profile := carriedMaize(t)
	for name, growth := range map[string]Growth{
		"tasselled": profile.On(time.July, 30),
		"ripe":      profile.On(time.September, 23)} {
		making := grownAt(t, growth, Demo)
		made := making.plant(0)
		node := profile.nodeAt(profile.Ears.Node, making.stalkOf(0))
		husk := made.skins[making.dried(SlotHusk, SlotDryHusk)]
		if len(husk) == 0 {
			t.Fatalf("%s: no husk", name)
		}
		hangs := meanHeight(husk) < node
		if hangs != (growth.Stage == Ripe) {
			t.Errorf("%s: the husk's middle is %v m up, the ear's node %v",
				name, meanHeight(husk), node)
		}
	}
}

// A tasselled plant's spike and every branch the level draws are beaded
// with the profile's spikelets at demo, a share of them at quick; anti: a
// hull's tassel bears none.
func TestTasselsAreBeadedWithSpikelets(t *testing.T) {
	growth := carriedMaize(t).On(time.July, 30)
	for _, level := range []int{Demo, Quick, Hull} {
		beaded := grownAt(t, growth, level)
		bare := beaded
		bare.profile.Tassel.Spikelets = 0
		tassel, drawn := beaded.profile.Tassel, details[level]
		branches := math.Round(float64(tassel.Branches) * drawn.branches)
		each := math.Round(float64(tassel.Spikelets) * drawn.spikelets)
		one := len(beaded.spikelet(nil, maths.V(0, 0, 0), maths.YAxis, 0))
		added := len(beaded.plant(0).skins[SlotTassel]) -
			len(bare.plant(0).skins[SlotTassel])
		if want := (branches + 1) * each * float64(one); float64(added) != want {
			t.Errorf("%s: the spikelets add %d faces, want %v",
				LevelNames[level], added, want)
		}
		if level == Hull && added != 0 {
			t.Errorf("a hull's tassel bears %d faces of spikelets", added)
		}
	}
}

// A green ear's husk starts at its node, close along the stalk, so no
// point of it stands farther from the node than the ear's length but its
// flags', which carry on past that by no more than their length; anti:
// with no flags the husk ends there; a ripe ear hangs on its shank, past
// both.
func TestAGreenEarHugsItsStalkAndARipeOneHangsOnItsShank(t *testing.T) {
	profile := carriedMaize(t)
	ears := profile.Ears
	husk := ears.Length + ears.Radius
	flagged := husk + ears.FlagLength + ears.FlagWidth
	green, ripe := profile.On(time.July, 30), profile.On(time.September, 23)
	for name, each := range map[string]struct {
		growth      Growth
		flags       int
		least, most float64
	}{
		"green":          {green, ears.Flags, husk, flagged},
		"green and bare": {green, 0, 0, husk},
		"ripe":           {ripe, ears.Flags, flagged, math.Inf(1)},
	} {
		making := grownAt(t, each.growth, Demo)
		making.profile.Ears.Second, making.profile.Ears.Flags = 0, each.flags
		farthest := farthestFromTheEarsNode(making)
		if farthest <= each.least || farthest > each.most {
			t.Errorf("%s: the husk reaches %v m from its node, want past %v "+
				"and within %v", name, farthest, each.least, each.most)
		}
	}
}

// farthestFromTheEarsNode is how far from the ear's node, on the side of
// the stalk it stands out from, the farthest point of a plant's husks is.
func farthestFromTheEarsNode(making maker) float64 {
	stalk, node := making.stalkOf(0), making.profile.Ears.Node
	height := making.profile.nodeAt(node, stalk)
	foot := making.azimuth(0, node).Scale(radiusAt(stalk, height)).
		Add(maths.YAxis.Scale(height))
	farthest := 0.0
	for _, face := range making.plant(0).skins[making.dried(SlotHusk,
		SlotDryHusk)] {
		for _, point := range face {
			farthest = max(farthest, point.Sub(foot).Len())
		}
	}
	return farthest
}

// Every silk the profile says is drawn at demo and half of them at quick;
// anti: a hull draws none.
func TestSilksAreDrawnAsTheProfileSays(t *testing.T) {
	growth := carriedMaize(t).On(time.July, 30)
	for level, share := range map[int]float64{Demo: whole, Quick: half,
		Hull: 0} {
		making := grownAt(t, growth, level)
		making.profile.Ears.Second = 0
		ears := making.profile.Ears
		path := arc(maths.V(0, 0, 0), maths.XAxis, 0, 0, arcPower, ears.Silk,
			silkSteps)
		one := len(tube(nil, path, tapered(ears.SilkRadius, spikeTip,
			len(path)), silkSides))
		made := making.plant(0)
		drawn := len(made.skins[SlotSilk]) + len(made.skins[SlotDrySilk])
		want := math.Round(float64(ears.Silks)*share) * float64(one)
		if float64(drawn) != want {
			t.Errorf("%s draws %d faces of silk, want %v", LevelNames[level],
				drawn, want)
		}
	}
}

// Every plant of every stage, level and variant, of a few seeds, makes a
// mesh of each slot as a field makes it: no two of its parts run through
// the same points and share an edge, as two flags of a hanging ear did
// when splayed past straight down. Anti: an ear with many flags splayed
// as far as a profile may say makes one too.
func TestEveryPlantMakesAMesh(t *testing.T) {
	splayed := carriedMaize(t)
	splayed.Ears.Flags, splayed.Ears.FlagSpread = manyFlags, mostAngle
	for _, profile := range []Profile{carriedMaize(t), splayed} {
		for _, month := range []time.Month{time.May, time.July,
			time.September, time.December} {
			growth := profile.On(month, meshDay)
			for drawn := Demo; drawn < levels; drawn++ {
				for seed := range uint64(meshSeeds) {
					making := maker{profile: profile, growth: growth,
						detail: details[drawn], seed: seed}
					for variant := range meshVariants {
						meshesOf(t, making, variant)
					}
				}
			}
		}
	}
}

// meshesOf makes a mesh of each slot of a variant's plant, as a field
// does, or the test stops, saying which plant could not be made.
func meshesOf(t *testing.T, making maker, variant int) {
	t.Helper()
	for slot, skin := range making.plant(variant).skins {
		kept := withArea(skin)
		if len(kept) == 0 {
			continue
		}
		if _, err := geometry.FaceMesh(kept, nil); err != nil {
			t.Fatalf("%v, seed %d, variant %d, %s: %v", making.growth,
				making.seed, variant, SlotNames[slot], err)
		}
	}
}

// A seedling shows a few leaves and stands a hand high, and has no
// tassel and no ear.
func TestASeedlingIsSmall(t *testing.T) {
	making := grownAt(t, Growth{Stage: Seedling, Grown: shortGrowth}, Demo)
	stalk := making.stalkOf(0)
	leaves := making.profile.Leaves
	if stalk.shown < leaves.Seedling || stalk.shown >= leaves.Count/2 ||
		stalk.tall > seedlingTall {
		t.Errorf("a seedling shows %d leaves and stands %v m", stalk.shown,
			stalk.tall)
	}
	made := making.plant(0)
	for _, slot := range []int{SlotTassel, SlotHusk, SlotSilk} {
		if len(made.skins[slot]) != 0 {
			t.Errorf("a seedling has a %s", SlotNames[slot])
		}
	}
}

// Stubble is a short stalk and its leaves, all of the stubble's colour,
// standing no higher than its stalk and a leaf.
func TestStubbleIsShort(t *testing.T) {
	profile := carriedMaize(t)
	made := grownAt(t, profile.On(time.December, 10), Demo).plant(0)
	tallest := profile.Stubble.Height*(1+profile.Spread) +
		profile.Stubble.LeafLength
	for slot, skin := range made.skins {
		if slot != SlotStubble && len(skin) != 0 {
			t.Errorf("stubble has a %s", SlotNames[slot])
		}
		for _, face := range skin {
			for _, point := range face {
				if point.Y > tallest {
					t.Fatalf("stubble stands %v m, past %v", point.Y, tallest)
				}
			}
		}
	}
}

// A finer level draws more faces of the same plant, and every level's
// stalk stands on its foot under the ground.
func TestFinerLevelsDrawMore(t *testing.T) {
	growth := carriedMaize(t).On(time.July, 30)
	before := 0
	for level := Hull; level >= Demo; level-- {
		made := grownAt(t, growth, level).plant(0)
		if count := faces(made); count <= before {
			t.Errorf("%s draws %d faces, %d at the coarser level",
				LevelNames[level], count, before)
		} else {
			before = count
		}
		for _, foot := range made.feet {
			if foot.Y != -sink {
				t.Errorf("%s: a foot at %v", LevelNames[level], foot)
			}
		}
	}
}
