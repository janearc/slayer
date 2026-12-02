# improv/moonlake/omnipositor

rg search terms: omnipositor, compositor, composite frames, Run,
RunExperimentalGPU, RenderScene, CompositeTransport, ResolveTransport,
scene plan, stretch, resume, fire cache, asset identity, moonlake finish

**What it is.** Combines layers into finished frames. It runs moonlake's
pipeline (cues, lights, ocean, matte, mist, develop): `Run` hands each
finished frame to a caller's `consume` function (the command encodes
them), and `RunExperimentalGPU` does the same on Metal. It also
has a scene adapter: `RenderScene` composites a full-resolution plate with
foreground transport for a Slayer set (see `SCENE.md`).

**Where it sits.** Imported by `azazel/engine` and by the command
`omnipositor/cmd/omnipositor`. It leans on about 20 slayer packages,
including `session`, `job`, `render/frame` and every moonlake pass, plus
its own `gpu*`, `identity` and `settings` subpackages. Not to be confused
with `improv/moonlake/lightshow` and the `*lake` commands, the older
command-per-pass way of making the same film.

**Start reading at.** `README.md` and `SCENE.md` for use; `compositor.go`
for `Run`; `scene_plan.go` and `scene_render.go` for the scene adapter.

**Notes.** The `gpu*` subpackages are experimental, and their READMEs say so.
