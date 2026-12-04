# moonlight

rg search terms: full moon light, moonlight illumination, lunar albedo, moon
face, Satellite, Moon, Sky, NewSky, NewFace, night sky, solar irradiance,
atmospheric attenuation

**What it is.** Computes full-moon illumination at Earth, including its
attenuation along the path through the atmosphere. The Sun is a black body;
reflected brightness comes from lunar geometric albedo at opposition (about
3.3 mW/m^2 above the atmosphere, by the doc comment's figures). `Moon()` gives
the `Satellite`; `Sky` and `Skies` hold the moonlit sky (`sky.go`,
`sky_table.go`); `Face` shows the moon's disc from an image (`face.go`).

Wavelengths follow the CIE 1931 table.

**Where it sits.** Imported by `airlight`, `session` and `stage`. It leans on
`maths`, `observer` and `radiance`. Not to be confused with `skylight`, which
solves daylight in the air.

**Start reading at.** `moonlight.go` for the illumination; `moon.go` for
`Moon`; `sky.go` for `Sky`.
