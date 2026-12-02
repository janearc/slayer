# observer

rg search terms: CIE 1931, spectral light to colour, Swatch, Tinted,
FalseColour, Visible, colour matching, libtheme, celestial bands, sRGB from spectrum

**What it is.** Converts spectral light to colour with the CIE 1931 observer.
It is the boundary between celestial's spectral physics (`bands.Light`) and
libtheme's colour representation (`swatch.Swatch`). `Swatch(light)` gives the
colour of a spectrum; `Tinted` builds light from red, green and blue;
`FalseColour` maps a wavelength in a range to a colour; `Visible` is the
visible range.

**Where it sits.** Imported by `airlight`, `emit`, `flame`, `lines`,
`moonlight`, `planet`, `door`, `cmd/grissom` and `improv/moonlake/develop`. It
imports no slayer package. Not to be confused with `observe` (planner value
types) or `radiance` (spectral radiance).

**Start reading at.** `observer.go` for `Swatch`; `tinted.go` for `Tinted`.
