# emit

rg search terms: light source, emitter, point light, polar beam, jet,
distant light, stellar light, volume emitter, cone, tint, Relative,
Described, thing.Lamp, GPU emitter state, beam exponent

**What it is.** Describes light sources independently of visible
surfaces: point, distant, polar beam, cone and volume emitters, stellar
light and jets. Emitter state is data that can be uploaded to the GPU.

Evaluated at a time, it also supplies a `thing.Lamp` for the CPU tracer,
which is the reference image for GPU checks. `Described` is how the
manufactory's lights hand over what they are made of. `doc/emitters.md`
is the design.

**Where it sits.** Used by `gpu`, `session`, `session/placement`,
`manufacture`, `scene/named`, `scene/smoke`, `trace`, `stage` and
others. It leans on `maths`, `observer`, `scene/thing` and the outside
`celestial/bands`. Not to be confused with `film`, which holds lamps and
camera projections for the tracer.

**Start reading at.** `source.go` for `NewPoint`; `described.go` for
`Described`; `beam.go` and `volume.go`.

**Notes.** None.
