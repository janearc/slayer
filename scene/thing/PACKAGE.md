# scene/thing

rg search terms: scene object, World, Thing, Material, Finish, Metal,
Lamp, Volume, Motion, Orbit, Spin, Nested, Keyed, OceanSurface, Census,
Made, finishes.yaml, glint, crinkle, subsurface

**What it is.** Describes scene objects, materials, motion, volumes and
lights; a `World` assembles them for the renderer. Nested transforms place
objects relative to parents, and `Nested`, `Spin`, `Growing`, `Orbit` and
`Keyed` compose placements over time. `Census` and `GeometryStorage` count
what a world holds; `Made` joins a measured material to a finish from
`finishes.yaml`.

**Where it sits.** Used by `gpu`, `trace`, `arid`, `session`, `bioforms/...`,
`burning-trousers/...`, `scene/*` and many `cmd/` tools. Leans on
`scene/shape`, `scene/medium`, `scene/sky`, `scene/texture`,
`scene/storage`, `materials`, `film`, `mesh`. Not to be confused with
`scene/shape` (bare geometry) or `scene/world` (planet terrain).

**Start reading at.** `thing.go`; `made.go` and `finishes.yaml`;
`motion_place.go`; `census.go`.
