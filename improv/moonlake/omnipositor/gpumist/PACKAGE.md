# improv/moonlake/omnipositor/gpumist

rg search terms: gpu mist, metal mist, Device, New, Apply, Sample, Result,
moon centroid, lattice noise, motion field, layered veil, experimental

**What it is.** The Metal version of `mist`. It computes the moon
reference selection and centroid, the water and tree mask maxima, lattice
noise, the motion field, the layered veil and the final blend on the GPU.
`Config` and `Image` are aliases of `mist`'s.

**Where it sits.** Imported by `improv/moonlake/omnipositor`. It imports
`improv/moonlake/mist` and `metal`. Not to be confused with `mist`, the
CPU version.

**Start reading at.** `README.md`; `apply.go` for `Apply`; `gpumist.go`
for the `Device`.

**Notes.** Experimental, per its README. It allocates its own Metal
session and buffers on each call, and uses float32 where the CPU uses
float64.
