# metal

rg search terms: Apple Metal, cgo, GPU kernel, Open, Kernel, Buffer,
Acceleration, ray tracing acceleration, GridStream, Noise, water library,
geodesic, ErrNoDevice, device memory

**What it is.** The bridge from Go to Apple's Metal API through cgo (`bridge.m`,
`library.m`, `session.m`). `Open(source, kernel)` compiles a kernel from source at run
time, so building slayer needs no separate Metal toolchain.

It also holds the shared kernels (`noise.go`, `water.go`, `geodesic.metal`), the
acceleration structure for hardware ray tracing (`acceleration.go`), grid streaming in
bands (`grid*.go`, `band_*.go`) and device-memory reporting. CPU versions serve as the
reference for kernel tests.

**Where it sits.** Imported by `gpu`, `fuelbed`, `weather`, `catalogue`,
`cmd/orbital` and the `improv/moonlake/omnipositor/gpu*` packages. It leans on
`internal/observability`. Not to be confused with `gpu`, which uses it to draw.

**Start reading at.** `metal.go` for the types; `function.go` and `library.go`
for compiling a kernel; `acceleration.go` for ray tracing.

**Notes.** `ErrNoDevice` and `ErrNoRayTracing` are the refusals when the
machine has no Metal device or no native ray tracing.
