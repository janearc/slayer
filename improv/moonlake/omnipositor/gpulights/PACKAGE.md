# improv/moonlake/omnipositor/gpulights

rg search terms: gpu lights, metal lighting, Renderer, New, BackHaze, Beam,
Fire, SkyGlow, Splats, Strobes, Effect, SupportedEffects, splat tiles,
32-pixel bins, fire shoulder, experimental

**What it is.** Metal versions of moonlake's lighting passes: plate
scaling, the shifted moon disc, overhead and fixture additions, fire
accumulation and shoulder, sky glow, strobes, back haze and the ship's
beam. Searchlight and laser geometry is planned on the CPU; their splats
are binned into 32-pixel tiles and drawn on the GPU.

**Where it sits.** Imported by `improv/moonlake/omnipositor`. It imports
`improv/moonlake/lights`, whose types it takes and returns, and `metal`.
Not to be confused with `lights`, the CPU renderer it must match.

**Start reading at.** `README.md`; `renderer.go`; `BEAM.md` and
`SKY-GLOW.md` for those two passes.

**Notes.** Experimental, per its README. Arithmetic is float32 where the
CPU's is float64. Unsupported effect flags are refused
(`ErrUnsupportedEffect`).
