# simulation/waves

rg search terms: linear waves, fourier oscillators, wave equation, q_tt omega squared, NewWater, WaterConfig, State, Field, MetalField, mode frequencies, water displacement, exact mode evolution

**What it is.** Evolves independent Fourier oscillators for linear waves. Each mode follows `q_tt = -omega^2 q`, advanced exactly for any elapsed time, including negative. `New` takes a shape, one frequency per mode and an initial `State`; `NewWater` builds the frequencies from a `WaterConfig`. `MetalField` is the Metal version.

**Where it sits.** Imported by `simulation/gravitational` only (measured with rg). It leans on `simulation/spectral`, `simulation/internal/metalfft` and `simulation/internal/metalwave`. Not to be confused with `simulation/gravitational`, which uses it for strain, or `simulation/flow`, which is fluid flow.

**Start reading at.** `README.md` for the contract; `field.go` for the general field; `water.go` for water.

**Notes.** Its only importer, `simulation/gravitational`, is itself imported by nothing, so nothing outside `simulation/` reaches this package (measured).
