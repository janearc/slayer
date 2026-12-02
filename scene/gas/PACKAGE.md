# scene/gas

rg search terms: gas absorption, scattering, phase function, extinction,
Air, Haze, Gas, Single scattering, spectrum lines, visible table, Rayleigh,
band coefficients, lamp transmission

**What it is.** Supplies band-dependent absorption, scattering and phase
functions for gases. Extinction combines absorption and scattering. The
same coefficients serve view rays, lamp transmission and cutoffs.
`Single` gives single-scattered light from lamps. Emission is not
implemented.

**Where it sits.** Used by `gpu`, `trace`, `planet` and `scene/smoke`. Leans
on `scene/medium`, `scene/thing`, `maths`. Not to be confused with
`scene/medium`, which holds density fields; gas holds the optics of what
fills them.

**Start reading at.** `gas.go`; `air.go`; `scatter.go`; `visible_table.go`.

**Notes.** Its doc comment says existing tuned values stay bit-for-bit
stable pending migration, and that some values are unverified.
