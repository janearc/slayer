# improv/moonlake/ocean

rg search terms: moonlake ocean, flooded crater water, oceantex scene and
camera, Render, Setup, Config, DefaultConfig, Sky, Projection, RGB,
ReadPFM, WritePFM, moon reference, water reflecting a raw

**What it is.** The water of moonlake's flooded crater as `oceantex` sees
it from moonlake's camera, lit by the moon as its sun and reflecting a raw
of the scene as its sky. `Setup` builds the oceantex scene and camera;
`Render` draws the water as a texture; `WritePFM` and `ReadPFM` carry it.

**Where it sits.** Imported by `improv/moonlake/omnipositor`, its command
and `omnipositor/gpuocean`, which reproduces parts of it on Metal. It
imports `oceantex`. Not to be confused with `seawater`, the command that
writes this water as a PFM, or `oceantex`, the general water.

**Start reading at.** `ocean.go` for `Render` and `Setup`; `setup_test.go`
and `projection_test.go` for what the camera must do.

**Notes.** The command `seawater` imports `oceantex` directly, not this
package (measured with `go list`), so it keeps a separate setup.
