package manufacture

import (
	_ "embed"
	"fmt"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/swatches"
	"github.com/janearc/slayer/scene/texture"
	"github.com/janearc/slayer/scene/thing"
)

// woodsRaw is woods.yaml, the book of wooden finishes: each wood's
// measured or picked colour, how far a board strays from it, and how it
// gives back light, with where every number came from.
//
//go:embed woods.yaml
var woodsRaw []byte

// woodRow is one wooden finish of the book, as woods.yaml writes it.
type woodRow struct {
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Name string `yaml:"name"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Says string `yaml:"says"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Lab [3]float64 `yaml:"lab"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Spread [3]float64 `yaml:"spread"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Late [3]float64 `yaml:"late"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Gloss float64 `yaml:"gloss"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Meter float64 `yaml:"gloss-60"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Index float64 `yaml:"index"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Satin float64 `yaml:"satin"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Kind string `yaml:"kind"`
	//ninja:vow gate Puzzlemouth decodes this private YAML field
	Source string `yaml:"source"`
}

// oak is a wooden finish: its colour in CIE L*a*b* and how far a board
// strays from it, its late wood against its early, how it mirrors, where
// its numbers come from, and the seed its runs of years grow from.
type oak struct {
	name, source               string
	lab, spread                [3]float64
	late                       maths.Light
	gloss, index, satin, rough float64
	seed                       uint64
}

// oaks are the wooden finishes, by name, read from woods.yaml.
var oaks = readWoods(woodsRaw)

// oakRing is a year's growth of oak, in metres: picked, a slow-grown
// tree's.
const oakRing = .004

// oakPith is how far off a sawn piece's middle its tree's pith runs, in
// metres, across each of its two short sides: picked, a piece sawn from
// the side of a log, so its faces show the rings as arches and stripes.
const oakPith = .3

// oakYears is how far a run of years' late wood strays from the usual
// share, as a share of it: picked, enough that the runs streak a board
// seen from across a room.
const oakYears = .5

// woodWhole is defined: one whole, the full mirror a rough surface's
// roughness then dims, a ring's width of wander, and an early wood of one
// in each colour, which the wood's own colour then scales.
const woodWhole = 1

// uniformWidth is defined: the square root of three, so a draw spread
// evenly from minus it to plus it has a standard deviation of one.
const uniformWidth = 1.7320508075688772

// The places a board's draws come from, which no other draw of an
// assembly's part uses.
const (
	// boardTones is the place a board's three Lab strays are drawn from.
	boardTones = 7
	// boardGrain is the place the seed of a board's years is drawn from.
	boardGrain = 8
)

// readWoods refuses a broken embedded book before any wood is sawn.
func readWoods(raw []byte) map[string]oak {
	var book struct{ Woods []woodRow }
	if err := yamlfile.Read("woods.yaml", raw, &book); err != nil {
		panic(err)
	}
	woods := make(map[string]oak, len(book.Woods))
	for _, row := range book.Woods {
		wood, err := row.oak()
		if err != nil {
			panic(fmt.Sprintf("woods.yaml: %s: %v", row.Name, err))
		}
		woods[row.Name] = wood
	}
	return woods
}

// oak is the finish a row of the book describes: a gloss as it is given,
// or a meter's reading made into a rough mirror that reads the same.
func (row woodRow) oak() (oak, error) {
	late := maths.RGB(row.Late[0], row.Late[1], row.Late[2])
	wood := oak{name: row.Name, source: row.Source, lab: row.Lab,
		spread: row.Spread, gloss: row.Gloss, index: row.Index,
		satin: row.Satin, late: late}
	if (row.Gloss > 0) == (row.Meter > 0) {
		return wood, fmt.Errorf("give one of gloss and gloss-60")
	}
	if row.Meter > 0 {
		rough, err := thing.GlossRoughness(row.Meter, row.Index)
		wood.gloss, wood.rough = woodWhole, rough
		wood.source += "; the rough mirror after " + thing.RoughnessSource()
		return wood, err
	}
	return wood, nil
}

// colour is the wood's colour as slayer's light: its Lab under D65.
func (wood oak) colour() maths.Light {
	return swatches.Light(swatches.Lab(wood.lab[0], wood.lab[1], wood.lab[2]))
}

// board is the wood one part of an assembly is sawn from: its Lab strayed
// by an even draw of each spread's standard deviation, and its own seed
// for its runs of years, the same for the same seed and part every time.
func (wood oak) board(from seed, part int) oak {
	for channel := range wood.lab {
		stray := uniformWidth * from.swing(part, channel, boardTones)
		wood.lab[channel] += wood.spread[channel] * stray
	}
	wood.seed = uint64(from.draw(part, 0, boardGrain) * drawSteps)
	return wood
}

// sawn is the oak a solid is cut from, its grain along the solid's longest
// side, its rings early and late wood whose average is the wood's colour.
func (wood oak) sawn(solid mechanismSolid) *thing.Material {
	along := grainOf(solid)
	pith := maths.V(oakPith, oakPith, oakPith).Sub(along.Scale(oakPith))
	rings := texture.Wood{Early: maths.Grey(woodWhole), Late: wood.late,
		Pith: pith, Along: along, Ring: oakRing, Wander: woodWhole,
		Years: oakYears, Seed: wood.seed}
	pale, mean := rings.Average(), wood.colour()
	rings.Early = maths.RGB(mean.R/pale.R, mean.G/pale.G, mean.B/pale.B)
	rings.Late = rings.Early.Times(wood.late)
	return &thing.Material{Name: wood.name, Source: wood.source,
		Colour: mean, Texture: rings, Gloss: wood.gloss, Index: wood.index,
		Bumps: wood.rough, Satin: wood.satin}
}

// grainOf is the way a solid's grain runs: along a box's or a blade's
// longest size, and every other solid's length, which is along its z.
func grainOf(solid mechanismSolid) maths.Vec {
	if solid.Kind != "box" && solid.Kind != "blade" {
		return maths.V(0, 0, 1)
	}
	longest := 0
	for side := range solid.Size {
		if solid.Size[side] > solid.Size[longest] {
			longest = side
		}
	}
	return [3]maths.Vec{maths.V(1, 0, 0), maths.V(0, 1, 0),
		maths.V(0, 0, 1)}[longest]
}
