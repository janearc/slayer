# burning-trousers/mesh

rg search terms: mesh comparison, reference mesh, shape.Mesh, dropped face,
smooth normal witness, group of meshes, three eyes, same faces
two meshes, face comparison

**What it is.** Holds slayer's own `mesh` to `scene/shape`'s Mesh, which
was written first, by the pictures they make of the same faces. Every kind
of the manufactory is made from a seed, drawn again with its faces copied
into a `shape.Mesh`, from three sides, and the two pictures are compared
(light, cover and depth). Each face is also met by a ray of its own, so a
dropped face is found.

**Where it sits.** Test-only: five `_test.go` files, no other Go; nothing
imports it. Three carry the `draw` build tag. It uses `mesh`, `maths`,
`scene/shape`, `scene/thing`, `divergence` and `specimens`.

**Start reading at.** `mesh_test.go`, whose package comment says what it
cannot see.

**Notes.** Test-only, so `go doc` fails; it is not dead.
