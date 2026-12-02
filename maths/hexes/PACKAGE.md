# maths/hexes

rg search terms: hexagon tiling, hex lattice, hex sphere, Tiling, Tile, Flat, Sphere, SphereFor, refine tiling, tile centres, position to tile

**What it is.** Tiles a flat surface (`Flat`), a sphere (`Sphere`) or a band with hexagons and maps a position to its tile. Refining a tiling keeps the existing centres, so details attached to a tile stay put as resolution rises.

**Where it sits.** Imported by 60 files (measured with rg), among them `biome`, `cast`, `scene/bodies`, `scene/named`, `scene/sky`, `scene/smoke`, `scene/texture` and `scene/world`. It leans on `maths`. Not to be confused with `maths/noise`, which gives irregular values rather than tiles.

**Start reading at.** `hexes.go` for `Tiling` and `Tile`; `lattice.go` for the flat case; `sphere.go` for the sphere.
