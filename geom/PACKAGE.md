# geom

rg search terms: Vec3, Box, Triangle, BoundsOfTriangles, EmptyBox,
triangle bounds, old triangle code, cylinder

**What it is.** A few plain types: `Vec3`, `Box` and `Triangle`, with
`BoundsOfTriangles` and `EmptyBox`, kept for older triangle-generation
code.

**Where it sits.** Imported by one non-test file, `manufacture`'s
`cylinder.go`, and by two `manufacture` tests. It imports no slayer
package. Not to be confused with
`maths`, which holds the vectors the rest of slayer uses, and `mesh`.

**Start reading at.** `geom.go`, the one source file.

**Notes.** It has no package doc comment. It carries its own vector and
box beside the ones in `maths`; with `cylinder.go` moved onto `maths`,
the package could go.
