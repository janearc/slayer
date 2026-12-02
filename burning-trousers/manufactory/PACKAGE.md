# burning-trousers/manufactory

rg search terms: manufactory check, made thing, same seed same thing, closed
skin, faces out, every corner a number, analytic primitive, KindNamed,
KindNames, skin reader, specimens

**What it is.** Holds slayer's manufactory to what can be checked of a
made thing from outside: the same seed makes the same thing, seeds make
different things, every corner is a number, and a closed skin is closed
and faces out, worked out from its corners and never asked of the mesh.
Primitives are checked for finite inside and outside.

**Where it sits.** Test-only: six `_test.go` files, no other Go; nothing
imports it. It uses `manufacture`, `maths`, `mesh`, `scene/shape`,
`scene/thing` and `burning-trousers/specimens`. Two files carry the
`draw` build tag.

**Start reading at.** `made_test.go` for the package comment and the
skin reader; `good_test.go` for kind lookup; `skin_test.go`.

**Notes.** Test-only, so `go doc` fails; it is not dead.
