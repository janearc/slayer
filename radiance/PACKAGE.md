# radiance

rg search terms: spectral radiance, Planck, black body emission, W per m2 sr nm,
WattsPerNanometre, Radiance, thermal emission, Planck law

**What it is.** A spectral radiance value, in watts per square metre,
steradian and nanometre. `Planck(temperature, wavelength)` gives thermal
emission by Planck's law; `WattsPerNanometre` wraps a plain number.

**Where it sits.** Imported by `flame` and `moonlight`. It imports no slayer
package. Not to be confused with `observer` (spectrum to colour) or
`emit` (light sources).

**Start reading at.** `radiance.go` (the only source file).
