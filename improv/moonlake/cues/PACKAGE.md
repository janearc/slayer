# improv/moonlake/cues

rg search terms: cue compiler in process, Parse score and cues, Show,
Frame, lights state at a moment, key=value lines, WriteTo, Quantized,
strobe window, cue sheet, score.yaml, cues.yaml

**What it is.** The cue compiler as a library. `Parse` takes the bytes of
`score.yaml` and `cues.yaml`, and the resulting `Show` says what the lights
are doing at a moment as a `Frame` (rig, beams, colour, sweep, mist, fire,
moon and so on). `Frame.WriteTo` prints the same name=value lines the
`cueshow` command prints.

**Where it sits.** Imported by `improv/moonlake/lights`,
`improv/moonlake/omnipositor` and its command. It imports no slayer
package. Not to be confused with `show`, which also reads `score.yaml` and
`cues.yaml`, and is used by `cueshow`, `metronome`, `explain` and others.

**Start reading at.** `cues.go` for `Parse` and the fold of cues into a
`Frame`; `reuse_test.go` for what a reused `Show` must keep doing.

**Notes.** Near-duplicate in job of `improv/moonlake/show`: both parse the
score's beat grid and the cue sheet (the two files import neither each
other nor a shared reader, measured with `go list`). It has no package doc
comment.
