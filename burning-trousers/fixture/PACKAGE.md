# burning-trousers/fixture

rg search terms: closed-form scene, white furnace, inverse square, Kirchhoff
slab, mirror image, tinted medium, lamp height, CIE 1931 table, colour
matching, glow, fixture

**What it is.** Simple scenes whose answer is known in closed form, drawn
by slayer's tracer and compared with the answer: a white ball in a white
sky vanishes, lit ground falls off as the inverse square, a slab of gas
glows as Kirchhoff says in each channel, a lamp through a medium is
dimmed only by what is between, a mirror shows the ball where its image
is. It also checks libtheme against the CIE 1931 table.

**Where it sits.** Test-only: ten `_test.go` files, no other Go; nothing
imports it. Eight carry the `draw` build tag. It uses `fake`, `maths`,
`scene/medium` and `trace`.

**Start reading at.** `testdata/README.md` for the CIE table's source;
`colour_test.go`; `furnace_draw_test.go`.

**Notes.** Test-only, so `go doc` fails; it is not dead. The `draw` tests
run only with `-tags draw`.
