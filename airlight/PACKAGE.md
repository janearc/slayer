# airlight

rg search terms: sky from the air, planet air to light, Air, Plan,
exposure, incident meter, direct sun, distant lamp, sky.Sky, skylight
radiance field, CIE 1931, wavelength span, zenith, vacuum

**What it is.** Turns a planet's air into what the renderer takes: the
sky as a `scene/sky` Sky, the direct sun as a distant lamp's light, and
the exposure an incident meter would pick. It runs the air's radiance
field (package `skylight`) at a span of wavelengths from the set's
ground and reads the result through the CIE 1931 observer by way of
`moonlight`. Nothing in it is painted.

**Where it sits.** Called by `session` and `set`. It leans on `airs`
(the air itself), `skylight` (the solver), `moonlight`, `scene/sky`,
`maths` and `diskcache`. Not to be confused with `airs`, which is the
air's shells and numbers, or `skylight`, which solves the light in them.

**Start reading at.** `doc.go` for the design; `plan.go` for how a
sky is planned; `sky.go` and `light.go` for the sky and the sun.

**Notes.** Its `mocks` subpackage is a mock of the `Air` interface and
is used only by `plan_test.go` here.
