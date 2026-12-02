# improv/moonlake/omnipositor/gpuocean

rg search terms: gpu ocean, metal ocean primitives, Fresnel, Rays,
SampleField, Shade, SkySamples, SlopeChance, MarchLayers, wave layers,
pinhole rays, reflected sky direction, Render

**What it is.** Metal primitives for the moonlake ocean: unpolarized
Fresnel reflection, reflected-sky direction, Gaussian slope probability,
pinhole camera ray generation, field sampling, shading and a layered ray
march. `Render` draws the water as `ocean.Render` does, using them. The
host builds the waves from the CPU ocean's banded patches.

**Where it sits.** Imported by `improv/moonlake/omnipositor`. It imports
`improv/moonlake/ocean`, `oceantex` and `metal`. Not to be confused with
`ocean`, the CPU version, or `oceantex`, the general water.

**Start reading at.** `README.md`; `render.go` for `Render`; `march.go` with
`MARCH.md`; `fresnel.go`.

**Notes.** It is a set of primitives plus a `Render`, unlike the other
`gpu*` packages, which each redo one whole pass.
