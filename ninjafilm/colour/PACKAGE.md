# ninjafilm/colour

rg search terms: darkroom, develop, exposure, bloom, shoulder, highlight
compression, tone, Encode, Decode, srgb byte, false colour, Grained, Masked,
Layer, Tone, print

**What it is.** The one definition of slayer's own print. It turns a frame
of linear light into display colours: exposure, optional bloom, the
shoulder that compresses highlights and its solved scale, the sRGB byte
encoding, false colour from bands, and the gauge's mask and grain.
`Develop` and `Tone.Develop` are the main entries.

**Where it sits.** Used by `render/colour`, `render/finish`, `take` and
`improv/moonlake/omnipositor/gpudevelop`. `render/colour` keeps its own
names and hands each picture here. It leans on `maths`,
`ninjafilm/data`, `ninjafilm/frame`, `ninjafilm/grain` and `observer`.
Not to be confused with `render/colour`, the older caller.

**Start reading at.** `tone.go` for `Tone`, `Develop`, `Bloom`, `Encode`;
`shoulder.go` for the roll-off; `print.go` for `Masked` and `Grained`;
`false.go` for false colour.

**Notes.** An ordinary package, not an internal one, only because
`render/colour` and `improv` must import it; its doc comment says it is
not a public surface.
