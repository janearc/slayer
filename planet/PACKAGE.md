# planet

rg search terms: planet atmosphere, reflected starlight, layered atmosphere,
gas haze cloud, Body, Zone, Chart, rings, ring glow, storms, vortices, methane,
airglow, giant planet

**What it is.** Computes the reflected starlight of a planet from layered
atmospheres. Each layer is gas, haze and cloud described by composition and
optical properties, not a painted colour. The transfer model solves single
scattering through planar layers over a Lambertian deck. Also rings
(`rings.go`, `moonlets.go`), storms and vortices (`storms.go`, `vortices.go`),
airglow, methane absorption and a `Chart` that maps the face.

**Where it sits.** Imported by `session` and `gpu`. It leans on `maths`,
`maths/noise`, `observer`, `occultation` and `scene/gas`. Not to be confused
with `weather`, which models the flow that makes the bands, or `skylight`,
which solves a sky seen from the ground.

**Start reading at.** `transfer.go` for the model; `defined.go` and
`picks.yaml` for the named numbers; `cook.go` for building a body.

**Notes.** Multiple scattering is omitted, so thick white haze renders too
dark (the doc comment says so).
