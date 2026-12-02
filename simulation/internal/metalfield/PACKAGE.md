# simulation/internal/metalfield

rg search terms: metal batch, retained spectral field, complex transfer, inverse transform, Plan, Open, optics on gpu

**What it is.** One Metal batch that holds a spectral field, multiplies it by a complex transfer and runs the inverse transform. `Open` takes a `metalfft.Shape` and the spectrum and returns a `Plan`.

**Where it sits.** Imported by `simulation/optics` only. It leans on `metal` and `simulation/internal/metalfft`. Not to be confused with `simulation/internal/metalwave`, the same idea for two wave spectra.

**Start reading at.** `plan_darwin.go`; `plan_other.go` is for other platforms.
