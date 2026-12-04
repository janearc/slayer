# skylight

rg search terms: sky light, daylight in the air, scattered sunlight, Solve,
Field, spherical shells, Rayleigh, Venus cloud, multiple scattering,
Lambertian ground, photon walk, transmittance

**What it is.** Works out the light in a planet's air at one wavelength: the
sunlight that air and ground have scattered, by height, by the sun's angle from
the local vertical and by the way an observer looks, for parallel solar rays.

The caller gives spherical shells, each uniform within, and a Lambertian
ground. `Solve` follows photons through them, scattering as often as the air
asks, and returns a `Field`. The same code serves Earth's thin air and the air
under Venus's cloud. No polarisation.

**Where it sits.** Imported by `airlight`. It imports no slayer package. Not to
be confused with `skyglow` (city light) or `skytable` (a sampled sky table for
shading), or with `trace/skylight.go`, which uses sky light in the tracer.

**Start reading at.** `skylight.go` for `Solve`; `layers.go` for the air;
`field.go` for the result; `doc/model/sky/sky-from-the-air.md` for the model.

**Notes.** `airlight/mocks` also imports it (a mock of its types).
