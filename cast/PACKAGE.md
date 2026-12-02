# cast

rg search terms: dual mesh, hexagonal tiling mesh, Mesh, Lift, triangle
from three tiles, tile centres, sphere ring band plane, hexes

**What it is.** Builds the dual mesh of a hexagonal tiling. Each triple
of mutually adjacent tiles gives a triangle joining their centres, so
geometry and painted tiles share one lattice. It works for spheres, ring
bands and planes, so callers do not stitch tile edges by hand. `Mesh`
takes a tiling, a placement function and a `Lift` (height per tile).

**Where it sits.** Used by `scene/named`. It leans on `maths`,
`maths/hexes` and `mesh`. Not to be confused with `biome`, which colours
the same tiles, or `mesh`, which holds the triangle surface type.

**Start reading at.** `cast.go`, the one source file.

**Notes.** None.
