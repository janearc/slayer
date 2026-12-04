# manufacture/plants/cover

rg search terms: plant cover, ground cover, tussock, rush, heath,
heather, shrub, hedge, clump of shrubs, wet ground, cliff edge, patches,
Lay, Laid, Ground, Look, Looks, instanced plants

**What it is.** Plants over the ground, as the strew lays stones. A
`Cover` (an outline, how many cells to a square metre, its kinds, how
wet ground is found, how a cliff's edge is found, a near, clearings,
stands, a seed) is laid by `Lay` on a `Ground` about an eye, from looks
made once, each a shared mesh for each of its colours.

Each cell of the outline holds a plant at most. A draw picks its kind
by the share each kind takes to the ground there: its own share, eased
by the slope (whole to `SteepUntil`, none from `SteepNone`), by how wet
the ground lies (`Dry` to `Wet`), and by how near a cliff's edge.

A kind keeps `AtEdge` at the edge, whole at its reach; then its patches
and how much of the ground is the cover's surface ease it. Where the
kinds ask more than the cell, each keeps its share of one.

Ground is wet on a wet line, fading to none at its reach, or where it
lies under the ground about it. A cliff's edge is ground steeper than
the edge's steep a few places down the fall line.

Stands are plants the set places, along a hedge's line every spacing or
a count about a clump's middle; nothing else places them. No plant
stands in a clearing.

**Where it sits.** Imported by `session` (`ground_plants.go`) and `set`
(`terrain_plants.go`, for the cap). It leans on `maths`, `maths/noise`,
`mesh` and `scene/shape`. It knows no plant and no place: the set says
what grows where, and the looks are made by the plant families
(`grasses.Clump`, and any recipe's plant).

**Start reading at.** `cover.go` for `Cover`, `Kind`, `Stand`, `Looks`
and the cap; `lay.go` for `Lay` and `Laid`.

**Notes.** `Plants` bounds what any eye lays: the outline's cells, each
inside it or on its edge, and the stands' plants; `MostPlants` bounds
that. `mocks` holds the generated mock of `Ground`.
