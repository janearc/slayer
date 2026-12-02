package manufacture

// A staged tree is drawn at one stage of its year: bare, in bud, leafing
// out, in full leaf, colouring or falling, and a tree that flowers also
// with its flowers open or its petals down. The Yoshino cherry, the
// American elm and the London plane are drawn so.
//
// Each stage the old kinds already drew is drawn by them, unchanged:
// yoshino-cherry is the Yoshino bare and in bloom, yoshino-cherry-bare
// and yoshino-cherry-autumn its bare and colouring stages, american-elm
// and its -autumn and -bare rows the elm's full leaf, colouring and bare.
//
// What a new stage looks like is authored, by eye: the share of a leaf's
// length grown, the share of leaves on the tree, the colours and the
// litter beneath, and stageLooks says each. The
// Yoshino's opening leaves have a palette of their own, bronze to
// yellow-green, and the elm and plane draw them in their summer greens.

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// The leaf stages a staged tree is drawn at, in the order of the year.
// They are gophernology's foliage stages under the manufactory's words.
const (
	// LeafDormant is bare wood.
	LeafDormant = "dormant"
	// LeafBudBreak is bare twigs with their buds swelling.
	LeafBudBreak = "bud-break"
	// LeafOut is leaves opening, short of their full size and number.
	LeafOut = "leaf-out"
	// LeafFull is the crown in full leaf.
	LeafFull = "full-leaf"
	// LeafColouring is a full crown in the species' autumn colours.
	LeafColouring = "colouring"
	// LeafFalling is a thinning autumn crown, leaves on the ground.
	LeafFalling = "falling"
)

// The bloom stages a tree that flowers is drawn at over its leaves.
const (
	// BloomNone is no flowers open and none fallen.
	BloomNone = "none"
	// BloomOpen is the flowers open on the wood.
	BloomOpen = "in-bloom"
	// BloomFallen is the bloom over, its petals on the ground beneath.
	BloomFallen = "petals-down"
)

// The binomials of the staged trees, as gophernology knows them.
const (
	// yoshinoSpecies is the Yoshino cherry.
	yoshinoSpecies = "Prunus × yedoensis"
	// elmSpecies is the American elm.
	elmSpecies = "Ulmus americana"
	// planeSpecies is the London plane.
	planeSpecies = "Platanus × acerifolia"
)

// TreeStage is one drawn stage of a tree's year: its leaves, one of the
// leaf stages, and for a tree that flowers its bloom, one of the bloom
// stages. An empty bloom is none.
type TreeStage struct {
	Leaves string
	Bloom  string
}

// stageable is a tree drawn by stage: its maker at a stage, or the
// reason it does not draw that stage, such as a bloom on a tree that
// has no flowers.
type stageable interface {
	at(stage TreeStage) (maker, error)
}

// stageLook is what a leaf stage does to a crown, alike for every
// species but in colour: the share of a full leaf's length grown, the
// share of leaves on the tree, the palette they take, and whether
// fallen leaves lie beneath. A share of nought leaves is a bare tree.
//
// A stage that is twigged hangs each leaf from a twig of its own. Its
// leaves are sparse, so one with no twig floats clear of the wood.
//
// A far size, when it is not nought, is the share of a leaf's length a
// hull draws in place of the size: a leaf too small to see from afar is
// drawn whole, so a distant crown keeps its colour.
//
// A Yoshino's full crowd is its own: crowd is how many leaves a spray
// carries, bulk how much longer than usual each is, and spread how far
// from its twig's end a leaf lies, as a share of a full crown's. Nought
// in each is the usual. The elm and the plane draw none of these.
type stageLook struct {
	size, density float64
	palette       string
	litter        bool
	twigged       bool
	farSize       float64
	crowd         int
	bulk, spread  float64
}

// The palettes a staged crown's leaves take.
const (
	// paletteBud is the colour of swelling buds.
	paletteBud = "bud"
	// paletteLeafOut is the colour of leaves just opening. Only the
	// Yoshino has one of its own; the elm and the plane take their greens.
	paletteLeafOut = "leaf-out"
	// paletteGreen is the species' summer greens.
	paletteGreen = "green"
	// paletteAutumn is the species' autumn colours.
	paletteAutumn = "autumn"
)

// The authored shares of the stage looks, by eye. A bud is drawn as a leaf an eighth grown, so a tree keeps
// its twigs and cells from bud to leaf; a third of them show.
const (
	// fullShare is the whole of a leaf, or every leaf.
	fullShare = 1
	// budSize is a swelling bud's length, as a share of its leaf's.
	budSize = .12
	// budDensity is the share of the leaves to come that show as buds.
	budDensity = .35
	// leafOutSize is an opening leaf's length, as a share of its full one.
	leafOutSize = .7
	// leafOutDensity is the share of the leaves out while leafing. A
	// Yoshino leafs out fast after its bloom, and the crown stays full.
	leafOutDensity = .9
	// fallingDensity is the share of the leaves still on while falling.
	fallingDensity = .35
)

// stageLooks is how each leaf stage is drawn. Bud-break is a small,
// sparse leaf in bud colour at each leaf's place, chosen over a bud tint
// on bare wood because a tint on the bark would colour the trunk, which
// does not change, and the twig tips are where the colour is seen.
//
// Dormant has no look of its own: every staged tree draws it with the
// bare row or season it already had.
var stageLooks = map[string]stageLook{
	LeafDormant: {},
	LeafBudBreak: {size: budSize, density: budDensity,
		palette: paletteBud, twigged: true},
	LeafOut: {size: leafOutSize, density: leafOutDensity,
		palette: paletteLeafOut, twigged: true, farSize: fullShare},
	LeafFull: {size: fullShare, density: fullShare,
		palette: paletteGreen, twigged: true, crowd: crownLeaves,
		bulk: crownBulk, spread: crownSpread},
	LeafColouring: {size: fullShare, density: fullShare,
		palette: paletteAutumn, twigged: true, crowd: crownLeaves,
		bulk: crownBulk, spread: crownSpread},
	LeafFalling: {size: fullShare, density: fallingDensity,
		palette: paletteAutumn, litter: true, twigged: true,
		crowd: crownLeaves, bulk: crownBulk, spread: crownSpread},
}

// The authored fullness of a Yoshino's crown in leaf, by eye: leaves to
// a spray, each this much longer than the usual, lying this share of the
// usual distance from its twig's end. A fuller, softer crown than the
// nine small leaves that were.
const (
	crownLeaves = 22
	crownBulk   = 1.3
	crownSpread = .4
)

// leafColour is one authored leaf colour: its name and its linear red,
// green and blue.
type leafColour struct {
	name             string
	red, green, blue float64
}

// look is the colour as a material.
func (colour leafColour) look() *thing.Material {
	return plain(colour.name, colour.red, colour.green, colour.blue)
}

// The authored litter beneath a falling crown: how many leaves at each
// detail, how far out from the trunk as a share of the crown's reach,
// and how high above the ground they lie so the ground does not hide
// them. Picked by eye.
const (
	litterLeaves     = 1400 // fallen leaves under a near tree
	litterLeavesFar  = 450  // fallen leaves under a hull
	litterReach      = .8   // share of the crown's half width
	litterLift       = .016 // metres above the ground
	litterLeast      = .8   // the smallest leaf, as a share of full length
	litterRange      = .35  // how much longer the largest is than the least
	leafRoles        = 3    // the colour roles of a palette
	litterTurnDraw   = 0    // the draw that turns a fallen leaf about the trunk
	litterOutDraw    = 1    // the draw that sets how far out it lies
	litterFacingDraw = 2    // the draw that sets which way it points
	litterSizeDraw   = 4    // the draw that sets its length
	litterToneDraw   = 5    // the draw that sets its colour role
)

// LeafStageNames names the leaf stages in the order of the year.
func LeafStageNames() []string {
	return []string{LeafDormant, LeafBudBreak, LeafOut, LeafFull,
		LeafColouring, LeafFalling}
}

// BloomStageNames names the bloom stages.
func BloomStageNames() []string {
	return []string{BloomNone, BloomOpen, BloomFallen}
}

// StagedSpecies is the binomials of the trees drawn at every stage, in
// order.
func StagedSpecies() []string {
	return slices.Sorted(maps.Keys(stagedTrees))
}

// stagedTrees makes each staged tree in full leaf and not in bloom.
var stagedTrees = map[string]func() (Kind, error){
	yoshinoSpecies: func() (Kind, error) {
		return WithStage(Kind{name: "yoshino-cherry", how: yoshinoCherry{}},
			TreeStage{Leaves: LeafFull})
	},
	elmSpecies: func() (Kind, error) {
		return Kind{name: "american-elm", how: americanElm{}}, nil
	},
	planeSpecies: londonPlane,
}

// StagedTree is the tree of a species named by its binomial, in full
// leaf and not in bloom; WithStage draws it at another stage. A species
// that is not drawn by stage is refused, naming those that are.
func StagedTree(species string) (Kind, error) {
	build, found := stagedTrees[species]
	if !found {
		return Kind{}, fmt.Errorf("manufacture: no tree of %q is drawn by "+
			"stage; there are %v", species, StagedSpecies())
	}
	return build()
}

// londonPlaneRaw is the London plane's seasonal profile: the Tidal Basin
// set's authored backdrop plane, with its binomial.
//
//go:embed london-plane.yaml
var londonPlaneRaw []byte

// londonPlane is the London plane from its profile, in full leaf.
func londonPlane() (Kind, error) {
	book, err := ReadPlantProfiles("london-plane.yaml", londonPlaneRaw)
	if err != nil {
		return Kind{}, err
	}
	return book.NewPlant("london-plane")
}

// WithStage draws a tree at one stage of its year. A kind with no
// stages is refused, as WithSeason refuses a kind with no seasons; so is
// a stage word there is none of, and a bloom on a tree without flowers.
func WithStage(row Kind, stage TreeStage) (Kind, error) {
	tree, found := row.how.(stageable)
	if !found {
		return Kind{}, fmt.Errorf("manufacture: %s has no foliage season "+
			"or stage", row.name)
	}
	if stage.Bloom == "" {
		stage.Bloom = BloomNone
	}
	if _, known := stageLooks[stage.Leaves]; !known {
		return Kind{}, fmt.Errorf("manufacture: unknown leaf stage %q; "+
			"there are %v", stage.Leaves, LeafStageNames())
	}
	if !slices.Contains(BloomStageNames(), stage.Bloom) {
		return Kind{}, fmt.Errorf("manufacture: unknown bloom %q; there "+
			"are %v", stage.Bloom, BloomStageNames())
	}
	how, err := tree.at(stage)
	if err != nil {
		return Kind{}, fmt.Errorf("manufacture: %s %w", row.name, err)
	}
	row.how = how
	return row, nil
}

// flowerless is the refusal of a bloom on a tree that has no flowers.
func flowerless(stage TreeStage) error {
	if stage.Bloom == BloomNone {
		return nil
	}
	return fmt.Errorf("draws no flowers, so no bloom %q", stage.Bloom)
}

// lookAt is the look of a leaf stage, to be kept by a staged maker.
func lookAt(stage TreeStage) *stageLook {
	look := stageLooks[stage.Leaves]
	return &look
}

// keeps is whether a leaf whose draw this is is on a staged crown. An
// unstaged crown keeps every leaf.
func (look *stageLook) keeps(draw float64) bool {
	return look == nil || draw < look.density
}

// grown is a leaf's length on a staged crown, from its full length.
func (look *stageLook) grown(length float64) float64 {
	if look == nil {
		return length
	}
	return length * look.size
}

// twigReach is how far a leaf of a twigged stage lies from its twig's
// end, as a share of how far a full crown's lies. Picked by eye: a leaf
// hangs from the tip of its twig, a few centimetres off.
const twigReach = .12

// reach is the share of a leaf's usual distance from its twig's end that
// a staged crown keeps: all of it, but for a twigged stage.
func (look *stageLook) reach() float64 {
	switch {
	case look.twigs() && look.spread != 0:
		return look.spread
	case look.twigs():
		return twigReach
	}
	return fullShare
}

// twigGirth is how many times thicker than the old row's hairlines a
// staged Yoshino draws its finest twigs, so a leaf visibly hangs from
// wood. Authored, by eye.
const twigGirth = 3

// girth is the multiple of the usual radius a crown's finest twigs have:
// one, but for a twigged stage.
func (look *stageLook) girth() float64 {
	if look.twigs() {
		return twigGirth
	}
	return fullShare
}

// sprayLeaves is how many leaves a Yoshino spray carries.
func (look *stageLook) sprayLeaves() int {
	if look == nil || look.crowd == 0 {
		return cherrySprayLeaves
	}
	return look.crowd
}

// bulky is a Yoshino leaf's length made as long as its stage's crown
// carries it.
func (look *stageLook) bulky(length float64) float64 {
	if look == nil || look.bulk == 0 {
		return length
	}
	return length * look.bulk
}

// grownFar is a leaf's length on a hull: the far size of the stage when it
// has one, and else what grown says.
func (look *stageLook) grownFar(length float64) float64 {
	if look == nil || look.farSize == 0 {
		return look.grown(length)
	}
	return length * look.farSize
}

// budding is whether a staged crown is in bud.
func (look *stageLook) budding() bool {
	return look != nil && look.palette == paletteBud
}

// twigs is whether each leaf of a staged crown hangs from a twig.
func (look *stageLook) twigs() bool { return look != nil && look.twigged }

// littered is whether fallen leaves lie under a staged crown.
func (look *stageLook) littered() bool { return look != nil && look.litter }

// litterCount is how many fallen leaves lie under a crown at a detail.
func litterCount(detail string) int {
	if detail == "hull" {
		return litterLeavesFar
	}
	return litterLeaves
}

// groundLeaves lays fallen leaves flat on the ground under a crown:
// count leaves near the length given, spread evenly over a disc of the
// radius about the trunk, each turned at random, in the role its tone
// gives. Each lies a little above the ground, so the ground hides none.
func groundLeaves(leaves []surface, from seed, radius, length float64,
	count int, role func(tone float64) int) {
	for index := range count {
		turn := fullTurn * from.draw(0, index, litterTurnDraw)
		out := radius * math.Sqrt(from.draw(0, index, litterOutDraw))
		root := gardenDirection(turn).Scale(out).
			Add(maths.V(0, litterLift, 0))
		facing := gardenDirection(fullTurn *
			from.draw(0, index, litterFacingDraw))
		size := length * (litterLeast +
			litterRange*from.draw(0, index, litterSizeDraw))
		at := role(from.draw(0, index, litterToneDraw))
		leaves[at] = elmLeaf(leaves[at], root, facing, size)
	}
}
