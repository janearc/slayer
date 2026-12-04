# manufacture/plants/grasses

rg search terms: grass, sward, blade, tuft, tussock, turf, lawn, Lay,
Laid, Ground, Blade, instanced grass, cover sward, grass near the camera

**What it is.** Grass as blades. A `Sward` (height, spread, width,
density, bend, colours, straw, tussocks, reach, seed) is made once as a
few tufts, each one shared flat mesh for each colour of blade, and `Lay`
stands it on a `Ground` about an eye: one tuft a cell, the cell as wide
as holds a tuft's blades at the sward's density.

Each tuft is placed where its cell and the seed put it, upright on the
ground's normal under it, kept as often as the ground is the sward's
surface, and thinning to none at the reach. `Blade` lofts one blade, and
the basin meadow's tiles are made of it.

**Where it sits.** Imported by `session` (`ground_sward.go`, a terrain
cover's sward) and `manufacture` (`basin_plants.go`). It leans on
`manufacture/geometry`, `maths`, `maths/noise`, `mesh` and `scene/shape`.
It knows no place and no species: the set says what the grass is.

**Start reading at.** `sward.go` for `Sward` and the tufts; `lay.go` for
`Ground`, `Lay` and `Laid`.

**Notes.** Every blade runs on 2 cm into the ground below its root, so
ground that bends under a tuft laid on its tangent leaves no blade in the
air. `mocks` holds the generated mock of `Ground`.
