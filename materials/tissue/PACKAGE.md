# materials/tissue

rg search terms: tissue, two-flux, slab, SolveSlab, SolveScaledSlab, SlabResponse, Layer, diffuse flux, absorption backscatter, layered skin, thin tissue, translucency

**What it is.** Diffuse flux crossing finite plane-parallel layers of
an optical material, solved with two fluxes. A `Layer` has a thickness
in metres and RGB `Absorption` and `Backscatter` per metre;
`SolveSlab` and `SolveScaledSlab` return a `SlabResponse`. It is
independent of any surface reflectance texture. One file, about 125
lines.

**Where it sits.** Imported by `scene/thing` (`thin_tissue.go`) and
`manufacture` (`thin_tissue_study.go`) and the primates package
(`manufacture/animals/vertebrates/mammals/primates`, `study*.go`). It
leans on `maths`. Not to be confused with `bioforms/diffusion`, which
filters an image or mesh after lighting.

**Start reading at.** `slab.go`, the whole package.

**Notes.** No test file in this directory.
