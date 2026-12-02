# weather

rg search terms: planet weather, cloud bands, jets and vortices, vorticity,
rotating sphere, 2D turbulence, inverse cascade, Stirring, Grid, New, HasGPU,
ErrNoGPU, weather.metal

**What it is.** Models a thin atmospheric layer on a rotating sphere. Storms
inject vorticity, friction removes energy, and the flow advects atmospheric
bands. Jets and vortices come out of the dynamics, not placement, following the
inverse cascade of 2D rotating turbulence. `New(grid, ...)` makes a `Weather`;
the step runs on the GPU through `metal` (`gpu.go`, `weather.metal`) and refuses
with `ErrNoGPU` when there is none. Results are cached on disk (`cache.go`).

**Where it sits.** Imported by `planet`, `session`, `scene/named` and
`weatherlandmarks`. It leans on `diskcache`, `maths/noise` and `metal`.
Not to be confused with `planet`, which turns the result into reflected light.

**Start reading at.** `weather.go` for `Weather`; `step.go` for one step;
`gpu.go` for the GPU path.

**Notes.** `gpu_other.go` is the build for machines without Metal.
