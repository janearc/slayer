package manufacture

import (
	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/mesh"
)

// unitStone is the length, metres, of a stone made to be laid at many
// sizes: a metre, so a stone laid at a scale is that many metres long.
const unitStone = 1 // defined

// Stone is a stone's skin as one flat mesh, made once to be laid many
// times at many sizes: its longest axis a metre along x, its middle and
// short axes each the given share of the one before, so worn, from a
// number, cut so many round, its foot at y nought over the origin.
func Stone(middle, short, worn float64, number uint64,
	around int) (*mesh.Mesh, error) {
	long := measure.Metres(unitStone)
	shape, err := newLump(long, long.Times(middle),
		long.Times(middle*short), worn, sow(number))
	if err != nil {
		return nil, err
	}
	fine, err := cutInto(around)
	if err != nil {
		return nil, err
	}
	return shape.skin(fine).meshed()
}
