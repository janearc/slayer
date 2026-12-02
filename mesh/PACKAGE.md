# mesh

rg search terms: triangle mesh, bounding hierarchy, ray hit, nearest point,
New, NewWithFibres, Picker, Chord, Growers, rest points, wind, shape.Shape,
BVH, tree growth

**What it is.** Slayer's triangle mesh. `New` validates the geometry and
returns a `Mesh` that implements `scene/shape.Shape` (bounds, distance, hit,
normal). A bounding hierarchy for ray and nearest-point queries is grown once,
at the first query, not at construction. Variants carry rest points and fibres
(`NewWithRestPoints`, `NewWithFibres`). A `Picker` picks surface sites;
`Growers` builds hierarchies in parallel; `wind.go` moves a mesh.

**Where it sits.** Imported by `bioforms/*`, `cast`, `typography`, `terrain`,
`oakland`, `trace`, `burning-trousers/*` and `cmd/caprica-place`, among others.
It leans on `maths` and `scene/storage`. Not to be confused with `scene/shape`,
which defines the interface, or `titan`, which makes ground over a map.

**Start reading at.** `mesh.go` for `Mesh` and `New`; `hierarchy.go` for the
bounding hierarchy; `picker.go` for surface picking.

**Notes.** `burning-trousers/mesh` is a separate package with a similar name.
