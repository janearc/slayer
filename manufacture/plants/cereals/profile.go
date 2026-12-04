// Package cereals makes the cereal grasses that stand one stalk to a plant
// and are sown in rows: a plant of a stalk with nodes, strap leaves, a
// tassel and ears in husk, as its profile and the day of the year say,
// and a field of them laid in rows on the ground, a few plants many times.
package cereals

//go:generate sh mocks/generate.sh

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/janearc/slayer/manufacture/profilecheck"
)

// raw is the book of cereals slayer carries.
//
//go:embed profiles.yaml
var raw []byte

// BookName is the name the carried book is read by.
const BookName = "profiles.yaml"

// the bounds a profile's numbers are read within
const (
	// mostFigure is the most any length of a profile may be, metres.
	// Picked: no part of a cereal is a hundred metres.
	mostFigure = 100
	// mostCount is the most leaves, tassel branches, drawn spikelets,
	// silks, flags or edge waves a profile may say. Picked: past any
	// maize's 22 leaves.
	mostCount = 60
	// mostAngle is the most an angle of a profile may be, degrees:
	// straight down. Defined.
	mostAngle = 180
	// none and whole are the ends of a share. Defined.
	none  = 0
	whole = 1
	// shy is how far short of whole a share that must be less than whole
	// may come at most. Picked: a rounding's worth.
	shy = 1e-9
	// mostPower is the most a leaf's bend may gather toward its tip, as a
	// power of the way along it. Picked: past that a leaf is a hook.
	mostPower = 8
	// mostBook is the most bytes a book may be, and mostProfiles the most
	// profiles it may hold. Picked: the plant books' own bounds.
	mostBook     = 1 << 20
	mostProfiles = 256
)

// some is the least a number that must be more than none may be.
var some = math.SmallestNonzeroFloat64

// Profile is one cereal as its book says it: its year by date, the sizes
// and counts of its parts and its colours. Lengths are metres, angles
// degrees from straight up, shares nought to one.
type Profile struct {
	Kind     string   `yaml:"kind"`
	Species  string   `yaml:"species"`
	Status   string   `yaml:"status"`
	By       string   `yaml:"by"`
	Date     string   `yaml:"date"`
	Source   string   `yaml:"source"`
	Calendar Calendar `yaml:"calendar"`
	// Height is how tall a grown plant stands to its tassel's tip, and
	// Spread how far one strays either side of it, as a share.
	Height  float64 `yaml:"height"`
	Spread  float64 `yaml:"spread"`
	Stalk   Stalk   `yaml:"stalk"`
	Leaves  Leaves  `yaml:"leaves"`
	Tassel  Tassel  `yaml:"tassel"`
	Ears    Ears    `yaml:"ears"`
	Stubble Cut     `yaml:"stubble"`
	Stand   Stand   `yaml:"stand"`
	Colours Colours `yaml:"colours"`
	// days is the calendar as days of the year, worked out by Read.
	days [marks]int
}

// Stalk is how a plant's stalk grows: its thickness at its foot and top,
// its nodes, and how tall and thick it comes up as a seedling.
type Stalk struct {
	Radius         float64 `yaml:"radius"`
	Top            float64 `yaml:"top"`
	NodeBulge      float64 `yaml:"node-bulge"`
	TopNode        float64 `yaml:"top-node"`
	NodePower      float64 `yaml:"node-power"`
	SeedlingHeight float64 `yaml:"seedling-height"`
	SeedlingRadius float64 `yaml:"seedling-radius"`
	HeightPower    float64 `yaml:"height-power"`
	Lean           float64 `yaml:"lean"`
}

// Leaves is a plant's strap leaves: how many, how long and wide, how they
// rise and bend, fold along the midrib and wave at the edge.
type Leaves struct {
	Count          int     `yaml:"count"`
	Seedling       int     `yaml:"seedling"`
	Length         float64 `yaml:"length"`
	Width          float64 `yaml:"width"`
	Lowest         float64 `yaml:"lowest"`
	Topmost        float64 `yaml:"topmost"`
	WidestAt       float64 `yaml:"widest-at"`
	Collar         float64 `yaml:"collar"`
	RiseLow        float64 `yaml:"rise-low"`
	RiseHigh       float64 `yaml:"rise-high"`
	Bend           float64 `yaml:"bend"`
	BendPower      float64 `yaml:"bend-power"`
	Roll           float64 `yaml:"roll"`
	RipeBend       float64 `yaml:"ripe-bend"`
	Twist          float64 `yaml:"twist"`
	Fold           float64 `yaml:"fold"`
	Wave           float64 `yaml:"wave"`
	Waves          int     `yaml:"waves"`
	SeedlingLength float64 `yaml:"seedling-length"`
}

// Tassel is the spike and branches at a plant's top, and the spikelets
// they bear: how many a branch is drawn with, each standing for a few,
// how long and thick one is, and how far it leans out from its branch.
type Tassel struct {
	Length         float64 `yaml:"length"`
	Branches       int     `yaml:"branches"`
	BranchLength   float64 `yaml:"branch-length"`
	BranchRise     float64 `yaml:"branch-rise"`
	BranchBend     float64 `yaml:"branch-bend"`
	Radius         float64 `yaml:"radius"`
	Spikelets      int     `yaml:"spikelets"`
	SpikeletLength float64 `yaml:"spikelet-length"`
	SpikeletRadius float64 `yaml:"spikelet-radius"`
	SpikeletRise   float64 `yaml:"spikelet-rise"`
}

// Ears is a plant's ears in husk: which node they stand at, how big, how
// they point green and hang ripe, their silks and how thick a drawn one
// is, and the flags, the husk leaves' free tips, out of the husk's tip.
type Ears struct {
	Node       int     `yaml:"node"`
	Second     float64 `yaml:"second"`
	Length     float64 `yaml:"length"`
	Radius     float64 `yaml:"radius"`
	Shank      float64 `yaml:"shank"`
	Rise       float64 `yaml:"rise"`
	Hung       float64 `yaml:"hung"`
	HangBy     float64 `yaml:"hang-by"`
	Silk       float64 `yaml:"silk"`
	Silks      int     `yaml:"silks"`
	SilkRadius float64 `yaml:"silk-radius"`
	SilkBrown  float64 `yaml:"silk-brown"`
	Flags      int     `yaml:"flags"`
	FlagLength float64 `yaml:"flag-length"`
	FlagWidth  float64 `yaml:"flag-width"`
	FlagSpread float64 `yaml:"flag-spread"`
}

// Cut is what a cut plant leaves: its stalk to a height, and a few short
// leaves on it.
type Cut struct {
	Height     float64 `yaml:"height"`
	Leaves     int     `yaml:"leaves"`
	LeafLength float64 `yaml:"leaf-length"`
}

// Stand is how a crop comes up in its rows: the share of places with a
// plant, how far a plant strays from its place, and how its ranks of
// leaves turn from square to the row.
type Stand struct {
	Kept         float64 `yaml:"kept"`
	StrayAlong   float64 `yaml:"stray-along"`
	StrayAcross  float64 `yaml:"stray-across"`
	HeadingStray float64 `yaml:"heading-stray"`
}

// Colours is the reflectance of each slot of a plant, in linear light.
type Colours struct {
	Stalk     [3]float64 `yaml:"stalk"`
	DryStalk  [3]float64 `yaml:"dry-stalk"`
	Leaf      [3]float64 `yaml:"leaf"`
	GoldLeaf  [3]float64 `yaml:"gold-leaf"`
	BrownLeaf [3]float64 `yaml:"brown-leaf"`
	Tassel    [3]float64 `yaml:"tassel"`
	DryTassel [3]float64 `yaml:"dry-tassel"`
	Husk      [3]float64 `yaml:"husk"`
	DryHusk   [3]float64 `yaml:"dry-husk"`
	Silk      [3]float64 `yaml:"silk"`
	DrySilk   [3]float64 `yaml:"dry-silk"`
	Stubble   [3]float64 `yaml:"stubble"`
}

// Book is a checked book of cereal profiles, by kind.
type Book struct{ profiles map[string]Profile }

// bound is one number of a profile and the least and most it may be.
type bound struct {
	name               string
	value, least, most float64
}

// Embedded is the book of cereals slayer carries, the caller's own copy.
func Embedded() []byte { return slices.Clone(raw) }

// Read reads a book of cereal profiles: one document, every number said,
// no key it does not know, every profile authored, of a kind no other has,
// its numbers in their bounds and its calendar in order.
func Read(file string, book []byte) (*Book, error) {
	if len(book) == 0 || len(book) > mostBook {
		return nil, fmt.Errorf("%s: an empty or oversized cereal book", file)
	}
	rows, err := profilecheck.Rows[Profile](file, book, "cereal book",
		"cereal profile", nil)
	if err != nil {
		return nil, err
	}
	made := &Book{profiles: make(map[string]Profile, len(rows))}
	for _, profile := range rows {
		if !profilecheck.Authored(profile.Kind, profile.Status, profile.By,
			profile.Date, profile.Source) || made.has(profile.Kind) {
			return nil, fmt.Errorf("%s: the cereal profile %q is not "+
				"authored, or another has its kind", file, profile.Kind)
		}
		if profile.days, err = profile.Calendar.days(); err == nil {
			err = profile.valid()
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, profile.Kind, err)
		}
		made.profiles[profile.Kind] = profile
	}
	return made, nil
}

// Get is the profile of a kind, and whether the book has one.
func (book *Book) Get(kind string) (Profile, bool) {
	if book == nil {
		return Profile{}, false
	}
	profile, found := book.profiles[kind]
	return profile, found
}

// Kinds is every kind the book has, in order.
func (book *Book) Kinds() []string {
	if book == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(book.profiles))
}

// has is whether the book has a profile of a kind.
func (book *Book) has(kind string) bool {
	_, found := book.profiles[kind]
	return found
}

// valid refuses a profile with a number out of its bounds, naming it.
func (profile Profile) valid() error {
	bounds := slices.Concat(profile.plantBounds(), profile.leafBounds(),
		profile.tasselBounds(), profile.earBounds(), profile.standBounds(),
		profile.colourBounds())
	for _, each := range bounds {
		if math.IsNaN(each.value) || each.value < each.least ||
			each.value > each.most {
			return fmt.Errorf("%s is %v, and takes from %v to %v",
				each.name, each.value, each.least, each.most)
		}
	}
	return nil
}

// plantBounds is the bounds of the plant's height and its stalk's.
func (profile Profile) plantBounds() []bound {
	stalk := profile.Stalk
	grown := profile.Height - profile.Tassel.Length
	return []bound{{"height", profile.Height, some, mostFigure},
		{"spread", profile.Spread, none, whole - shy},
		{"stalk radius", stalk.Radius, some, mostFigure},
		{"stalk top", stalk.Top, some, whole},
		{"stalk node-bulge", stalk.NodeBulge, none, whole},
		{"stalk top-node", stalk.TopNode, some, whole},
		{"stalk node-power", stalk.NodePower, some, mostCount},
		{"stalk seedling-height", stalk.SeedlingHeight, some, grown},
		{"stalk seedling-radius", stalk.SeedlingRadius, some, whole},
		{"stalk height-power", stalk.HeightPower, some, mostCount},
		{"stalk lean", stalk.Lean, none, mostAngle}}
}

// leafBounds is the bounds of the leaves' numbers.
func (profile Profile) leafBounds() []bound {
	leaves := profile.Leaves
	count := float64(leaves.Count)
	return []bound{{"leaves count", count, whole, mostCount},
		{"leaves seedling", float64(leaves.Seedling), whole, count},
		{"leaves length", leaves.Length, some, mostFigure},
		{"leaves width", leaves.Width, some, mostFigure},
		{"leaves lowest", leaves.Lowest, some, whole},
		{"leaves topmost", leaves.Topmost, some, whole},
		{"leaves widest-at", leaves.WidestAt, some, whole - shy},
		{"leaves collar", leaves.Collar, some, whole},
		{"leaves rise-low", leaves.RiseLow, none, mostAngle},
		{"leaves rise-high", leaves.RiseHigh, none, mostAngle},
		{"leaves bend", leaves.Bend, none, mostAngle},
		{"leaves bend-power", leaves.BendPower, some, mostPower},
		{"leaves roll", leaves.Roll, none, mostAngle},
		{"leaves ripe-bend", leaves.RipeBend, none, mostAngle},
		{"leaves twist", leaves.Twist, none, mostAngle},
		{"leaves fold", leaves.Fold, none, whole},
		{"leaves wave", leaves.Wave, none, whole},
		{"leaves waves", float64(leaves.Waves), none, mostCount},
		{"leaves seedling-length", leaves.SeedlingLength, some, whole}}
}

// tasselBounds is the bounds of the tassel's numbers and its spikelets'.
func (profile Profile) tasselBounds() []bound {
	tassel := profile.Tassel
	return []bound{{"tassel length", tassel.Length, some, profile.Height},
		{"tassel branches", float64(tassel.Branches), none, mostCount},
		{"tassel branch-length", tassel.BranchLength, some, mostFigure},
		{"tassel branch-rise", tassel.BranchRise, none, mostAngle},
		{"tassel branch-bend", tassel.BranchBend, none, mostAngle},
		{"tassel radius", tassel.Radius, some, mostFigure},
		{"tassel spikelets", float64(tassel.Spikelets), none, mostCount},
		{"tassel spikelet-length", tassel.SpikeletLength, some, mostFigure},
		{"tassel spikelet-radius", tassel.SpikeletRadius, some, mostFigure},
		{"tassel spikelet-rise", tassel.SpikeletRise, none, mostAngle}}
}

// earBounds is the bounds of the ears' numbers, their silks' and their
// flags'.
func (profile Profile) earBounds() []bound {
	ears := profile.Ears
	return []bound{{"ears node", float64(ears.Node), none,
		float64(profile.Leaves.Count) - whole},
		{"ears second", ears.Second, none, whole},
		{"ears length", ears.Length, some, mostFigure},
		{"ears radius", ears.Radius, some, mostFigure},
		{"ears shank", ears.Shank, some, mostFigure},
		{"ears rise", ears.Rise, none, mostAngle},
		{"ears hung", ears.Hung, none, mostAngle},
		{"ears hang-by", ears.HangBy, some, whole},
		{"ears silk", ears.Silk, some, mostFigure},
		{"ears silks", float64(ears.Silks), none, mostCount},
		{"ears silk-radius", ears.SilkRadius, some, mostFigure},
		{"ears silk-brown", ears.SilkBrown, some, whole},
		{"ears flags", float64(ears.Flags), none, mostCount},
		{"ears flag-length", ears.FlagLength, some, mostFigure},
		{"ears flag-width", ears.FlagWidth, some, mostFigure},
		{"ears flag-spread", ears.FlagSpread, none, mostAngle}}
}

// standBounds is the bounds of the stubble's and the stand's numbers.
func (profile Profile) standBounds() []bound {
	stubble, stand := profile.Stubble, profile.Stand
	return []bound{{"stubble height", stubble.Height, some,
		profile.Height - profile.Tassel.Length},
		{"stubble leaves", float64(stubble.Leaves), none,
			float64(profile.Leaves.Count)},
		{"stubble leaf-length", stubble.LeafLength, some, mostFigure},
		{"stand kept", stand.Kept, some, whole},
		{"stand stray-along", stand.StrayAlong, none, whole},
		{"stand stray-across", stand.StrayAcross, none, whole},
		{"stand heading-stray", stand.HeadingStray, none, mostAngle}}
}

// colourBounds is the bounds of every channel of every colour.
func (profile Profile) colourBounds() []bound {
	made := make([]bound, 0, Slots*len(Colours{}.Stalk))
	for slot, colour := range profile.Colours.List() {
		for _, channel := range colour {
			made = append(made, bound{"colours " + SlotNames[slot], channel,
				none, whole})
		}
	}
	return made
}

// List is each slot's colour, in the order of the slots.
func (colours Colours) List() [Slots][3]float64 {
	return [Slots][3]float64{SlotStalk: colours.Stalk,
		SlotDryStalk: colours.DryStalk, SlotLeaf: colours.Leaf,
		SlotGoldLeaf: colours.GoldLeaf, SlotBrownLeaf: colours.BrownLeaf,
		SlotTassel: colours.Tassel, SlotDryTassel: colours.DryTassel,
		SlotHusk: colours.Husk, SlotDryHusk: colours.DryHusk,
		SlotSilk: colours.Silk, SlotDrySilk: colours.DrySilk,
		SlotStubble: colours.Stubble}
}
