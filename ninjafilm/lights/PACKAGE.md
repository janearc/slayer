# ninjafilm/lights

rg search terms: spectral power, watts per band, black body, Planck,
Emitter, Point, lamp power, star power, radio to gamma, libtheme bands

**What it is.** Absolute spectral power for lamps, stars, lasers and
other sources, in watts per libtheme band from gamma rays to radio.
`Planck(heat)` gives a black body's band powers; `Point` makes an
`Emitter` from a spectrum and a power. Colour conversion stays in
libtheme; only band power is computed here.

**Where it sits.** Imported by nothing but its own tests (measured). It
leans on `ninjafilm/maths` and libtheme's `bands`. Not to be confused
with `film.Emitter`, the lamps the tracer uses.

**Start reading at.** `lights.go`, the only source file.

**Notes.** Not imported by any non-test code; `doc/layout.md` says the
same. Unused by the commands. Test-only in use, not generated.
