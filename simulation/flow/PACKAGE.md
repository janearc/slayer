# simulation/flow

rg search terms: navier-stokes, incompressible flow, periodic two-dimensional flow, Flow, MetalFlow, OpenMetal, Velocity, Diagnostics, divergence, viscosity, solenoidal, flow.metal

**What it is.** A CPU reference and a Metal backend for constant-density incompressible Navier-Stokes flow on a periodic rectangle: horizontal velocity only, no free surface, no three-dimensional flow. `New` builds the CPU `Flow`; `OpenMetal` builds a `MetalFlow` from the same `Config`. Both report `Diagnostics` (elapsed time, divergence RMS).

**Where it sits.** Nothing imports it (rg for the import path found none outside its own files). It leans on `metal`, `simulation/spectral` and `simulation/internal/metalfft`. Not to be confused with `simulation/waves`, which evolves linear waves, not fluid.

**Start reading at.** `README.md` for the contract; `flow.go` for the CPU solver; `metal.go` for the GPU one.

**Notes.** Imported by nothing outside the package: a library with no caller yet in this module (measured). Metal files split by platform (`metal_darwin.go`, `metal_other.go`).
