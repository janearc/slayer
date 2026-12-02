# bioforms/diffusion

rg search terms: subsurface scattering, skin diffusion, irradiance filter, SurfaceDelta, SurfaceProbes, Profile, Apply, image-space blur, albedo, indexed mesh, translucency

**What it is.** Approximates subsurface light transport (light that
enters skin and leaves nearby) with RGB irradiance filters. It works
two ways: in image space, `Apply` blends a beauty frame from its
irradiance and albedo frames; on an indexed mesh, `SurfaceDelta` and
`SurfaceProbes` give per-vertex corrections.

**Where it sits.** Imported by `trace`. It leans on `maths` and `render/frame`. Not to be
confused with `materials/tissue`, which solves flux through optical
layers, or `materials/fibre`, which scatters light in a hair shaft.

**Start reading at.** `diffusion.go` for `Profile` and `Apply`;
`surface.go` for the mesh form.
