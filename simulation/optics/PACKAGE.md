# simulation/optics

rg search terms: angular spectrum, scalar field propagation, monochromatic, wavelength, Field, At(z), Intensity, MetalField, diffraction, carrier factored out, Fresnel propagation

**What it is.** Propagates a monochromatic scalar optical field by its angular spectrum, with the carrier `exp(i*k*z)` factored out. `New` copies the starting samples and prepares their Fourier modes; `Field.At(z)` returns the samples at a distance in metres; `Intensity` turns samples into intensity. `MetalField` is the Metal version.

**Where it sits.** Nothing imports it (rg for the import path found none). It leans on `simulation/spectral`, `simulation/internal/metalfft` and `simulation/internal/metalfield`. Not to be confused with `maths.Fresnel`, which is a reflection coefficient, not propagation.

**Start reading at.** `README.md` for the contract; `field.go` for `Field`; `metal.go` for `MetalField`.

**Notes.** Imported by nothing: a library with no caller in this module (measured).
