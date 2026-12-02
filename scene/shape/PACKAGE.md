# scene/shape

rg search terms: geometry, Shape, Sphere, Plane, Tube, Mesh, MeshGroup,
HeightField, triangle, normal, GeometricNormal, ray hit, local
coordinates, bounding, collision

**What it is.** Describes geometry in local coordinates. Shapes are centred
on their own origins and know neither their world placement nor their
material. Each representation (`Sphere`, `Plane`, `Tube`, `Mesh`,
`MeshGroup`, `HeightField`) supplies the queries tracing and collision need.

**Where it sits.** Used by `gpu`, `arid`, `globe`, `fermat`, `scene/thing`,
`scene/bodies`, `burning-trousers/...`, and Ferruccio's native packages.
Leans on `mesh`, `maths` and `scene/storage`. Not to be confused with
`scene/thing`, which places a shape with a material in a world.

**Start reading at.** `shape.go` for the `Shape` interface; `mesh.go`;
`heightfield.go`; `group.go`; `picks.yaml` for picked numbers.
