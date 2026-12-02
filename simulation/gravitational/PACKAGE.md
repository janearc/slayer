# simulation/gravitational

rg search terms: gravitational waves, plane-front strain, plus and cross polarization, Profiles, Tensor, LightSpeed, vacuum strain, MetalField, linearized waves

**What it is.** Propagates weak vacuum plane-front gravitational strain: plus and cross polarizations as real profiles along one fixed direction, travelling at the speed of light in either direction. It packs both into one complex field and advances it with the shared wave propagator in `simulation/waves`. `New` builds a CPU `Field`; `MetalField` is the Metal version.

**Where it sits.** Nothing imports it (rg for the import path found none). It leans on `simulation/spectral` and `simulation/waves`. Not to be confused with `simulation/waves`, which it uses and which knows nothing of strain.

**Start reading at.** `README.md` for the contract; `plane.go` for `Field`; `metal.go` for `MetalField`.

**Notes.** Imported by nothing: a library with no caller in this module (measured).
