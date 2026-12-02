# manufacture/animals/molluscs

rg search terms: mollusc, mollusk, cephalopod body plan, Mollusc, NewMollusc, Spec, mantle, arms, shared body plan

**What it is.** A shared mollusc body: `NewMollusc` turns a `Spec`
into a `Mollusc` made of meshes and `thing.Thing` parts. The squid
package builds on it.

**Where it sits.** Imported by `manufacture/animals/molluscs/squid`
only. It leans on `manufacture/geometry`, `maths`, `mesh`,
`scene/shape` and `scene/thing`. Not to be confused with `squid`, which
adds the species profiles and the rest mesh.

**Start reading at.** `mollusc.go`, the whole package.

**Notes.** It has no package doc comment. Squid is its only user, so
it is a shared body plan with one family on it so far.
