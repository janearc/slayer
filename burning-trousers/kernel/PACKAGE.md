# burning-trousers/kernel

rg search terms: kernel against tracer, pinhole geometry, ground falloff,
radiance both ways, random scenes, kernel draws what the tracer draws,
film.Pinhole, draw tag

**What it is.** Tests that hold slayer's kernel to the tracer. The tracer
and the kernel draw fifty random scenes and must agree within the
divergence budget; the pinhole is checked against the harness's own
geometry; ground falls off as physics says, and is radiance, both ways.

**Where it sits.** Test-only: four `_test.go` files and no other Go;
nothing imports it. Three carry the `draw` build tag, so only `lens_test.go`
runs by default. It uses `film`, `maths` and `burning-trousers/divergence`
and `fake`.

**Start reading at.** `lens_test.go` for the pinhole; `against_draw_test.go`
for the comparison with the tracer.

**Notes.** Test-only, so `go doc` fails; it is not dead.
