# terrain

rg search terms: elevation raster, height tiles, DEM, lidar tiles, Window, Grid,
HeightIndex, patch mesh, tile cache, city sites, FindCitySites, memory policy,
geographic projection, relief

**What it is.** Reads measured elevation rasters and builds terrain from only the tiles
a scene needs, so a large elevation model is never loaded whole. It decodes tiles
(`tile_decode.go`, `tile_cache.go`), indexes heights (`height_index.go`), selects and
meshes patches (`selection.go`, `patch_mesh.go`, `relief_mesh.go`) and joins their
seams. It also finds sites on the ground for cities (`city_sites.go`, `FindCitySites`).
Cache limits are set in `memory-policy.yaml`.

**Where it sits.** Imported by `session`, `stage`, `cmd/caprica-place`,
`cmd/island`, `improv/searching` and several `scene/*` packages (`bay`,
`beachsurvey`, `hanauma`, `honopu`, `island`). It leans on `maths`,
`maths/noise`, `mesh` and `scene/footprint`. Not to be confused with `titan`,
which makes ground up below a map's resolution.

**Start reading at.** `ground.go` for ground heights; `selection.go` for which
tiles and patches are needed; `heights.go` for reading heights.
