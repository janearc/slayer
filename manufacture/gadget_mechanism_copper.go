package manufacture

import (
	"github.com/janearc/slayer/materials"
	"github.com/janearc/slayer/scene/thing"
)

// copperSource is where an assembly's copper finishes come from: the
// metal's measured complex index, and the finish's picked numbers.
const copperSource = "copper as P. B. Johnson and R. W. Christy measured " +
	"it, Optical constants of the noble metals, Phys. Rev. B 6, 4370-4379 " +
	"(1972), doi 10.1103/PhysRevB.6.4370, from the refractiveindex.info " +
	"database (Polyanskiy, Scientific Data 11, 94, 2024), " +
	"main/Cu/nk/Johnson.yml; the finish picked, from scene/thing's " +
	"finishes.yaml"

// copperFinishes are the assembly's copper finishes and the finish of
// scene/thing's book each is copper under: polished, a burnished mirror;
// and dulled, as a fired pot goes, brushed, less mirror and its highlight
// dragged wide. Heat's oxide is not drawn: a film of cuprous oxide needs
// its own measured index, which slayer does not have yet.
var copperFinishes = map[slot]string{
	mechanismPolishedCopper: "polished",
	mechanismDulledCopper:   "brushed",
}

// dressCopper puts the copper finishes among an assembly's finishes, each
// copper's measured metal under its finish, named and cited; or says why
// one cannot be made.
func dressCopper(finishes looks) error {
	copper, err := materials.ByName("copper")
	if err != nil {
		return err
	}
	for place, name := range copperFinishes {
		finish, err := thing.FinishOf(name)
		if err != nil {
			return err
		}
		look, err := thing.Made(copper, finish)
		if err != nil {
			return err
		}
		look.Name, look.Source = name+" copper", copperSource
		finishes[place] = look
	}
	return nil
}
