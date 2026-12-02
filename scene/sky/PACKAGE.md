# scene/sky

rg search terms: sky, Sky interface, Gradient, Stars, Catalogue, Hexed,
BrightStars, star catalogue, background light, miss ray, direction
radiance, NewCatalogue

**What it is.** Light arriving from infinitely far away, indexed by
direction. A sky has no intersectable geometry. A ray that misses the scene
samples the sky, or gets black when the world has none. Kinds: `Gradient`,
`Stars`, `Catalogue` (a star list), `Hexed` (a sky on a hexagonal grid).

**Where it sits.** Used by `gpu`, `scene/thing`, `scene/smoke`,
`scene/named`, `manufacture`, `airlight`, `arid`, `hud`. Leans on `maths`,
`maths/hexes`, `maths/noise`. Not to be confused with `skylight` and
`skyglow` (top-level packages) or `scene/daylight` (sun direction).

**Start reading at.** `sky.go`; `stars.go`; `catalogue.go`; `bright.go`.
