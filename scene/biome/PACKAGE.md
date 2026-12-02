# scene/biome

rg search terms: biome, scenery population, recipe candidates, spatial
lattice, Region, Definition, Species, Selection, Budget, DefaultBudget,
Candidate, plant placement, selection policy

**What it is.** Distributes recipe candidates on a fixed spatial lattice:
given a `Definition` of species in a `Region`, it picks which candidates
stand where, within a `Budget`. It supplies authored scenery populations,
not a model of plant ecology.

**Where it sits.** Used by `set`, `session`, `manufacture` and
`cmd/island`. It imports no slayer package. Not to be confused with
`scene/world`, whose `Biome` is a terrain class on a hexagonal grid.

**Start reading at.** `region.go` for `Region`; `select.go` for selection;
`budget.go`; `selection-policy.yaml` for the picked numbers.
