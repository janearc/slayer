# scene/storage

rg search terms: geometry storage, geometry ownership, owned bytes,
vertices faces normals count, Geometry, hierarchy nodes, instances,
immutable, memory census

**What it is.** Describes geometry ownership: `Geometry` counts one
object's own vertices, faces, normals, hierarchy nodes, instances and owned
bytes, and says whether it is immutable. It chooses no renderer and does
not estimate the resident working set.

**Where it sits.** Used by `mesh`, `scene/shape` and `scene/thing`. It
imports no slayer package. Not to be confused with `scene/thing`'s
`Storage`, which counts what a world holds.

**Start reading at.** `geometry.go` (one file, one type).
