# trace

rg search terms: ray tracer, Render, Sampled, RenderIn, one ray per pixel,
Snell refraction, Fresnel, ClearMedium, Beer-Lambert, volumes, water surface,
subsurface, skylight in tracer, exact mean, regions

**What it is.** The CPU ray tracer. `Render` traces one ray per pixel,
`Sampled` averages a grid of rays, and `RenderIn` records a spectral band.

Rays go from the camera to the nearest surface, collecting emission, direct
light, sky illumination and one mirror bounce. Material `Through` above zero
bends the ray by Snell's law and reflects by the Fresnel share. It also
carries clear media with Beer-Lambert extinction, volumes and gas
(`volumes.go`, `gas.go`), water and ocean light (`water.go`, `ocean_*.go`),
subsurface and foam, and exact-mean rows (`exact*.go`).

**Where it sits.** Imported by `door`, `gpu`, `fermat`, `arid`, `cmd/house`,
`cmd/orbital`, `cmd/island`, `cmd/moonrise` and the `burning-trousers/*` test
and bench packages (17 non-test importing directories, measured). It leans on
`film`, `emit`, `mesh`, `render/frame`, `scene/*`, `materials`, `skytable` and
about 10 others. Not to be confused with `gpu`, the GPU path, or `session`,
which stages and calls it.

**Start reading at.** `trace.go` for `Render`; `surface.go` for shading;
`REGIONS.md` for drawing a rectangle.

**Notes.** Two study notes sit in the source folder
(`clear-attenuation-distance-study.md`, `clear-medium-in-scattering.md`).

## Linear render goldens

The tracer's linear RGB, cover and depth references live in
`.goldens/trace/` in the Slayer Sets checkout. Point `SLAYER_SETS` at
that checkout and run the comparisons from the Slayer root.

```sh
game test -- -tags draw ./trace -run '^TestGoldenPictures$'
```

Use `-args -update` with a narrow subtest after an intentional change.
