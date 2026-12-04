package manufacture

import "github.com/janearc/slayer/maths"

// The kinds of the Tidal Basin say their box without making the thing.
// A tree, shrub or ground cover says the box measured over its seeds and
// details, rounded outward; a memorial's footprint does not change with
// the seed, so its box is its measured one with a metre to spare; the
// Washington Monument's is its published dimensions. Each is checked
// against the made thing by TestBasinExtentsHoldWhatIsMade.

// basinBox is the box from its low corner to its high corner, in metres.
func basinBox(lowX, lowY, lowZ, highX, highY, highZ float64) maths.Box {
	return maths.Box{Min: maths.V(lowX, lowY, lowZ),
		Max: maths.V(highX, highY, highZ)}
}

// The boxes of the basin's trees and ground cover, in metres. The crown
// of a Yoshino reaches about seven metres across and seven and a half up;
// an elm's about ten across and fifteen up; the staged leaves of either
// grow a little past the bare wood, so each leaves a metre or more.
var (
	yoshinoBox = basinBox(-8, -.5, -8, 8, 9, 8)
	elmBox     = basinBox(-12, -.5, -12, 12, 18, 12)
	// meadowBox holds the tile at its widest, the hull's five metres and
	// four tenths, and its tallest flower.
	meadowBox = basinBox(-3.2, -.1, -3.2, 3.2, .3, 3.2)
	// turfBox holds the round patch, which reaches under nine tenths of a
	// metre from its middle, and its tallest blade.
	turfBox = basinBox(-1, -.05, -1, 1, .15, 1)
	// blossomBox holds one umbel, about a tenth of a metre across.
	blossomBox = basinBox(-.15, -.05, -.15, .15, .15, .15)
	// petalsBox holds a tile of fallen petals, whose pockets reach
	// .62 and spread .22 from its middle, and the petals' own size.
	petalsBox = basinBox(-1, -.05, -1, 1, .1, 1)
)

// floweringBoxes are the boxes of the flowering specimens, in the order
// the specimens are named: jacaranda, wisteria, azalea, brugmansia and
// star magnolia. The jacaranda's holds a limb's end at the crown's reach
// and top, its sway, and a leaf or a panicle beyond it.
var floweringBoxes = [...]maths.Box{
	basinBox(-6.5, -.25, -6.5, 6.5, 10, 6.5),
	basinBox(-2.2, -.25, -1.2, 2.2, 3.6, 1.2),
	basinBox(-1.6, -.1, -1.6, 1.6, 1.7, 1.6),
	basinBox(-1.7, -.1, -1.7, 1.7, 3.6, 1.7),
	basinBox(-3, -.1, -3, 3, 5.5, 3),
}

// The memorials' boxes, in metres. Measured from what the recipes draw:
// the Jefferson stands on its terrace and portico, its steps reaching
// eighty-two metres and six tenths toward the water; the King's two
// blocks and wall stand lower and wider.
var (
	jeffersonBox = basinBox(-35.5, -4.5, -83.6, 35.5, 34.8, 27.7)
	kingBox      = basinBox(-31.4, -3.3, -20.7, 31.4, 10.1, 34.3)
)

// monumentReach is how far a gutter or a lamp stands out of the shaft's
// marble, in metres; the box leaves it as a margin, and the tip is the
// monument's published height.
const monumentReach = .1

// extent is the box of the Yoshino: its crown and its height.
func (yoshinoCherry) extent(seed) (maths.Box, error) { return yoshinoBox, nil }

// extent is the box of the elm: its crown and its height.
func (americanElm) extent(seed) (maths.Box, error) { return elmBox, nil }

// extent is the box of the meadow tile.
func (basinMeadow) extent(seed) (maths.Box, error) { return meadowBox, nil }

// extent is the box of the fine turf patch.
func (basinFineTurf) extent(seed) (maths.Box, error) { return turfBox, nil }

// extent is the box of one Yoshino umbel.
func (yoshinoBlossom) extent(seed) (maths.Box, error) {
	return blossomBox, nil
}

// extent is the box of a tile of fallen petals.
func (fallenCherryPetals) extent(seed) (maths.Box, error) {
	return petalsBox, nil
}

// extent is the box of a flowering specimen.
func (kind floweringSpecimen) extent(seed) (maths.Box, error) {
	return floweringBoxes[kind], nil
}

// extent is the box of the memorial, the King's or the Jefferson's.
func (row tidalMemorial) extent(seed) (maths.Box, error) {
	if row.king {
		return kingBox, nil
	}
	return jeffersonBox, nil
}

// extent is the box of the monument: the shaft's base wide, from the
// floor to the tip of the pyramidion.
func (washingtonMonument) extent(seed) (maths.Box, error) {
	half := washingtonBaseWidth/2 + monumentReach
	return basinBox(-half, 0, -half, half, washingtonTip+monumentReach,
		half), nil
}
