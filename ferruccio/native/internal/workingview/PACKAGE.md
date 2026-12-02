# ferruccio/native/internal/workingview

rg search terms: working view, native scene meshes, resident GPU device,
View, wgsl shader, culling, split world, sky, GPU readback, stable
batches, frame timing

**What it is.** Draws native scene meshes on the app's resident GPU
device with WGSL shaders (`shader.wgsl`, `split_world.wgsl`): the live
view you place objects in, with culling, a sky, stable batches and
timing. `New(provider)` makes a `View`. It draws a staged snapshot; it
is not the render that Azazel produces.

**Where it sits.** Used by `native/internal/workspace`. It leans on
GoGPU, `maths`, `session/placement` and `internal/observability`. Not
to be confused with `ferruccio/internal/preview` (the verified render)
or slayer's `gpu` package (the production tracer).

**Start reading at.** `view.go`; `split_world.go`; `culling.go`.

**Notes.** None.
