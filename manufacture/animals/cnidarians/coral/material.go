package coral

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// Coral colours: a warm, pale calcium brown. Picked.
const (
	materialRed   = .49 // picked: the brown of a dry skeleton
	materialGreen = .32 // picked: the brown of a dry skeleton
	materialBlue  = .22 // picked: the brown of a dry skeleton
)

// Material is the look of a branching colony from a scene seed: one pale
// brown, mottled by the seed at the scale of a corallite.
func Material(seed uint64) *thing.Material {
	return &thing.Material{
		Name: "branching coral", Colour: maths.RGB(materialRed, materialGreen, materialBlue),
		Texture: Texture(seed),
	}
}
