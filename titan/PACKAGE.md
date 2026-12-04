# titan

rg search terms: world ground heights, icosahedron mesh, sphere map, Provider,
lidar and soundings, measured vs generated, midpoint displacement, seed corner,
grissom mesh, sea floor

**What it is.** The ground of a world: its heights, from a map as far as the map goes
and made up below that. A `Provider` is the map (lidar for land, soundings for sea
floor) and says how high the ground is at a place and how far apart its samples are.

The world is an icosahedron's faces, each split in four as deep as asked. Down to the
depth where a triangle edge equals the sample spacing, corner heights are the map's
(measured). Below that each new corner is the mean of its edge's ends, moved by an
amount fixed by the seed and the corner's name (generated, arithmetic only).

**Where it sits.** Imported by `session` and `oceantex`. It imports no slayer
package directly. Not to be confused with `terrain` (reads rasters for a
scene) or `titan/over`, which lays finer made detail over a map's shape.

**Start reading at.** `titan.go` for the model and `Provider`; `sphere_map.go`
for the sphere; `corner.go` for corner naming and heights.

**Notes.** `titan/mocks` is the generated mock of its `Sphere` interface.
