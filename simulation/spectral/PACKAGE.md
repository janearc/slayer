# simulation/spectral

rg search terms: 2D fft, fourier transform, Forward, Inverse, Shape, MetalPlan, OpenMetal, row-major complex grid, power of two grid, MaxCells

**What it is.** Two-dimensional Fourier transforms of a rectangular complex grid stored row-major. Both sides must be powers of two and at least two wide. `Forward` uses the negative exponent and is unscaled; `Inverse` divides by width times height. `MetalPlan` does the same on the GPU.

**Where it sits.** Imported by `simulation/flow`, `simulation/gravitational`, `simulation/optics` and `simulation/waves`. It leans on `metal` and `simulation/internal/metalfft`. The base of the simulation packages.

**Start reading at.** `README.md` for conventions; `fft.go` for the CPU transform; `metal_darwin.go` for the GPU plan; `README-METAL.md` for the Metal notes.

**Notes.** Metal files split by platform (`metal_darwin.go`, `metal_other.go`).
