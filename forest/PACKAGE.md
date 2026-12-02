# forest

rg search terms: ground mesh, plant placements, seeded placement, Ground,
Placements, jitter, spacing, forest floor, trees scatter

**What it is.** Builds a ground mesh (`Ground`, a square of a given
side count and size, on slayer's `mesh` type) and seeded plant
placements (`Placements`). The same seed gives the same placements. The
ground can take the ordinary GPU geometry path.

**Where it sits.** Used by `manufacture` and `session`. It leans on
`maths`, `maths/noise` and `mesh`. Not to be confused with `biome`
(tile colours) or `bioforms` (the plants themselves).

**Start reading at.** `forest.go`, the one source file.

**Notes.** None.
