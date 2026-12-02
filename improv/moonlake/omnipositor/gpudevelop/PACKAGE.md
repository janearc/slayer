# improv/moonlake/omnipositor/gpudevelop

rg search terms: gpu develop, metal developer, exposure bloom shoulder,
sRGB quantization, Developer, New, DevelopWithExposure, tone, experimental

**What it is.** The Metal developer: it applies exposure, bloom, the
luminance shoulder and sRGB quantization to top-down float32 RGB frames.
`New` takes the frame size and a `colour.Tone`. It limits its buffers to
one GiB and rejects invalid or non-finite exposure.

**Where it sits.** Imported by `improv/moonlake/omnipositor`. It imports
`metal`, `ninjafilm/colour` and `render/colour`. Not to be confused with
`improv/moonlake/develop`, the CPU developer of the same step.

**Start reading at.** `README.md`; `develop.go`.

**Notes.** Experimental, per its README. The shoulder is defined once in
`ninjafilm/colour`, and the GPU kernel restates it with its scale passed
in. The tests that draw are behind the `draw` build tag.
