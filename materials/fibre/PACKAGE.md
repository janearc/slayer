# materials/fibre

rg search terms: fibre, hair fibre scattering, single fibre, dielectric shaft, R TT TRT, Marschner, cuticle, Optics, Model, Event, Evaluate, angular density, cylinder scattering

**What it is.** Single-fibre scattering for a circular dielectric
shaft in air. `New(Optics)` prepares a `Model`; `Model.At` gives one
event from the direction to the camera and the signed offset across
the shaft; `Event.Evaluate` returns four RGB angular densities (per
steradian) and `Event.Energy` the fractions over all directions. The
paths are R, TT and TRT.

**Where it sits.** Imported by `trace`, `scene/thing` and
`manufacture`. It leans on `maths`. Not to be confused with
`bioforms/hair`, which makes hair geometry, or
`bioforms/diffusion`, which is for skin.

**Start reading at.** `README.md` for the paths and units; `scatter.go`;
`distribution.go`.
