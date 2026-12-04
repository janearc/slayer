package manufacture

import (
	"github.com/janearc/slayer/manufacture/animals/cnidarians/coral"
	"github.com/janearc/slayer/maths"
)

// CoralSpec controls an authored branching colony in metres.
type CoralSpec = coral.Spec

// DefaultCoral gives a small branching colony for close review.
func DefaultCoral() CoralSpec { return coral.Default() }

// Coral constructs a seeded branching coral study.
func Coral(spec CoralSpec) (Kind, error) {
	if err := spec.Check(); err != nil {
		return kind{}, err
	}
	return kind{name: "branching-coral", how: coralMaker{spec}}, nil
}

type coralMaker struct{ spec CoralSpec }

// owner is the package that builds the coral.
func (coralMaker) owner() string { return packagePath[coral.Spec]() }

// made builds the authored coral colony with the checked seed.
func (maker coralMaker) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	branches, err := maker.spec.Grow(from, from.number)
	if err != nil {
		return good{}, err
	}
	colony := good{dressed: looks{body: coral.Material(from.number)}}
	for _, branch := range branches {
		colony.parts = append(colony.parts, part{shape: coralForm{branch.Branch}, space: branch.Space, fine: cut{around: 20}, of: body})
	}
	return colony, nil
}

type coralForm struct{ coral.Branch }

// skin converts the coral’s branching form to triangles.
func (branch coralForm) skin(_ cut) surface { return coral.Skin[face](branch.Branch) }

// normals computes the branch surface normals for the coral skin.
func (branch coralForm) normals(skin surface) [][3]maths.Vec {
	return coral.Normals(branch.Branch, skin)
}
