package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/manufacture/plants/seasonal"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
)

// seasonalPlant carries a picked architecture and an explicit foliage season.
// A staged plant also keeps the look of its leaf stage; one with none is
// drawn at its season, as it always was. A plant told the ground under it
// keeps that, and one told none stands on flat ground.
type seasonalPlant struct {
	profile plantProfile
	season  string
	look    *stageLook
	ground  seasonal.Ground
}

// owner reports the taxon that builds the seeded woody scaffold.
func (seasonalPlant) owner() string { return packagePath[seasonal.Profile]() }

// seasonsReused is the season a seasonal plant is drawn at for each leaf
// stage a season already draws: those stages are the seasons, unchanged.
var seasonsReused = map[string]string{LeafDormant: "winter",
	LeafFull: "summer", LeafColouring: "autumn"}

// profileBud is the authored colour of a staged plant's swelling buds,
// an olive brown picked by eye.
var profileBud = maths.Light{R: .33, G: .27, B: .12}

// at is the plant at a leaf stage: a stage a season draws is that
// season; another keeps its look, at the season of its palette. A plant
// from a profile has no flowers.
func (plant seasonalPlant) at(stage TreeStage) (maker, error) {
	if err := flowerless(stage); err != nil {
		return nil, err
	}
	plant.look = nil
	if season, reused := seasonsReused[stage.Leaves]; reused {
		plant.season = season
		return plant, nil
	}
	plant.look = lookAt(stage)
	plant.season = "summer"
	if plant.look.palette == paletteAutumn {
		plant.season = "autumn"
	}
	return plant, nil
}

// staged is the profile a staged plant draws: its leaves grown to the
// stage's share of their length, its leaf pairs and rosette leaves to its
// share of their number but never none, its hanging shoots' leaves as
// much further apart, and in bud its green the bud colour. An unstaged
// plant draws its profile as it is.
func (plant seasonalPlant) staged() plantProfile {
	profile := plant.profile
	if plant.look == nil {
		return profile
	}
	share := func(count int) int {
		kept := math.Round(float64(count) * plant.look.density)
		return max(spaceOne, int(kept))
	}
	profile.LeafLength *= plant.look.size
	profile.LeafWidth *= plant.look.size
	profile.LeafPairs = share(profile.LeafPairs)
	profile.RosetteLeaves = share(profile.RosetteLeaves)
	if profile.Weeping != nil && plant.look.density > spaceZero {
		weeping := *profile.Weeping
		weeping.Spacing /= plant.look.density
		profile.Weeping = &weeping
	}
	if plant.look.budding() {
		profile.Green = profileBud
	}
	return profile
}

// foliage is what the plant's profile says of its leaves; a plant from
// a profile has no flowers.
func (plant seasonalPlant) foliage() Foliage {
	return Foliage{Species: plant.profile.Species,
		Deciduous: plant.profile.Deciduous}
}

// SeasonNames names the authored foliage states, not simulated phenology.
func SeasonNames() []string { return []string{"summer", "autumn", "winter"} }

// WithSeason changes a plant's foliage independently of its species/scaffold.
// Other factory kinds refuse this control instead of silently ignoring it.
func WithSeason(row Kind, season string) (Kind, error) {
	plant, found := row.how.(seasonalPlant)
	if !found {
		return Kind{}, fmt.Errorf("manufacture: %s has no foliage season", row.name)
	}
	valid := false
	for _, name := range SeasonNames() {
		valid = valid || season == name
	}
	if !valid {
		return Kind{}, fmt.Errorf("manufacture: unknown foliage season %q", season)
	}
	plant.season = season
	row.how = plant
	return row, nil
}

// Foliage is what a plant says of its leaves: the binomial a phenology
// knows it by, empty when it names none, whether the leaves fall in
// winter, and whether it draws flowers, so whether its bloom is asked.
type Foliage struct {
	Species   string
	Deciduous bool
	Flowers   bool
}

// foliaged is a kind that says its foliage: a seasonal plant from its
// profile, and a staged tree of its own.
type foliaged interface {
	foliage() Foliage
}

// FoliageOf is the foliage a seasonal plant's profile or a staged tree
// says. Any other factory kind has none, and gives the zero Foliage;
// WithSeason and WithStage are what refuse a kind with no seasons.
func FoliageOf(row Kind) Foliage {
	tree, found := row.how.(foliaged)
	if !found {
		return Foliage{}
	}
	return tree.foliage()
}

// made supplies the ordinary quick specimen.
func (plant seasonalPlant) made(from seed) (good, error) {
	return plant.madeAt(from, "quick")
}

// madeAt uses one seeded scaffold and fixed physical leaf cells at every
// detail. A staged plant draws its staged profile, on the ground it was
// told.
func (plant seasonalPlant) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, errGood
	}
	plant.profile = plant.staged()
	plan, err := plant.profile.PlanOn(from, plant.ground)
	if err != nil {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, err
	}
	bark, err := plantBark(plan, detail)
	if err != nil {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, err
	}
	level := detail
	if level == "hull" || (plant.profile.Deciduous && plant.season == "winter") {
		level = "clumps"
	}
	cells, err := plant.profile.Attachments(plan, level)
	if err != nil {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, err
	}
	shoots, err := plant.profile.Shoots(plan, level)
	if err != nil {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, err
	}
	cells = append(cells, shoots...)
	bounds := plan.Bounds()
	for _, cell := range cells {
		bounds = enclosing(bounds, transformed(cell.Bounds, cell.Pose))
	}
	made := good{parts: bark, dressed: plant.looks(), extent: &bounds}
	return plant.leaves(made, cells, detail, from)
}

// plantDryLeaf follows the two ordinary bark/foliage material slots.
const plantDryLeaf slot = leaf + spaceOne

// looks keeps the autumn palette distinct from winter leaf removal. Leaves
// just opening take the profile's spring colour where it says one.
func (plant seasonalPlant) looks() looks {
	profile := plant.profile
	green := profile.Green
	if profile.Deciduous && plant.season == "autumn" {
		green = profile.Autumn
	}
	if profile.Spring != nil && plant.look != nil &&
		plant.look.palette == paletteLeafOut {
		green = *profile.Spring
	}
	return looks{body: plain("bark", profile.Bark.R, profile.Bark.G, profile.Bark.B),
		leaf:         plain("broad foliage", green.R, green.G, green.B),
		plantDryLeaf: plain("old leaf skirt", profile.Dry.R, profile.Dry.G, profile.Dry.B)}
}

// leaves keeps shared twigs even when deciduous leaves are absent, and
// lays a staged plant's fallen leaves beneath it.
func (plant seasonalPlant) leaves(made good, cells []seasonal.Attachment,
	detail string, from seed,
) (good, error) {
	leafless := plant.profile.Deciduous && plant.season == "winter"
	if detail == "hull" && !leafless {
		var crown *maths.Box
		for _, cell := range cells {
			box := transformed(cell.Bounds, cell.Pose)
			if crown == nil {
				crown = &box
			} else {
				joined := enclosing(*crown, box)
				crown = &joined
			}
		}
		if crown != nil {
			made.parts = append(made.parts, part{shape: crownShape{*crown},
				space: maths.Local(), of: leaf})
		}
		return made, nil
	}
	var bark surface
	for _, piece := range made.parts {
		bark = append(bark, piece.skin()...)
	}
	wood, err := bark.meshed()
	if err != nil {
		//ninja:vow feint value API; caller refuses the incomplete plant
		return good{}, err
	}
	groups := map[slot][]shape.MeshMember{body: {{Mesh: wood, Space: maths.Local()}}}
	for _, cell := range cells {
		groups[body] = append(groups[body], shape.MeshMember{Mesh: cell.Wood, Space: cell.Pose})
		if leafless {
			continue
		}
		groups[leaf] = append(groups[leaf], shape.MeshMember{Mesh: cell.Green, Space: cell.Pose})
		if cell.Dry != nil {
			groups[plantDryLeaf] = append(groups[plantDryLeaf],
				shape.MeshMember{Mesh: cell.Dry, Space: cell.Pose})
		}
	}
	if plant.look.littered() {
		litter, err := plant.litter(*made.extent, detail, from)
		if err != nil {
			//ninja:vow feint value API; caller refuses the incomplete plant
			return good{}, err
		}
		groups[leaf] = append(groups[leaf],
			shape.MeshMember{Mesh: litter, Space: maths.Local()})
	}
	made.parts = nil
	return made.withMeshGroups(groups)
}

// profileLitterRow is the row of a plant's seed its litter is drawn
// from, past the rows its scaffold draws.
const profileLitterRow = 90

// litter is the fallen leaves under a staged plant's crown, in the leaf
// colour: the profile's leaf, as long as the elm's leaf shape draws it,
// over a disc of the crown's reach. A plane's lobed leaf on the ground is
// drawn with the elm's outline, which at a distance reads the same.
func (plant seasonalPlant) litter(crown maths.Box, detail string,
	from seed) (*mesh.Mesh, error) {
	span := crown.Max.Sub(crown.Min)
	radius := litterReach * max(span.X, span.Z) / 2
	var fallen [1]surface
	groundLeaves(fallen[:], from.sprout(profileLitterRow, 0), radius,
		plant.profile.LeafLength, litterCount(detail),
		func(float64) int { return 0 })
	return fallen[0].meshed()
}

// plantBark is a tube for each woody axis of the plan, as many sides
// round as the detail asks.
func plantBark(plan seasonal.Plan, detail string) ([]part, error) {
	var parts []part
	fine := cut{around: int(plantValue("stem-sides-" + detail))}
	for _, axis := range plan.Woody() {
		run := axis.End.Sub(axis.Root)
		length := measure.Metres(run.Len())
		tube, err := newTube(length, measure.Metres(axis.Radius), measure.Metres(axis.Tip))
		if err != nil {
			return nil, err
		}
		pose, err := spaceAlong(axis.Root, run)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part{shape: tube, fine: fine, space: pose, of: body})
	}
	return parts, nil
}
