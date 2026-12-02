# ferruccio/native/cmd/ferruccio-stage

rg search terms: ferruccio-stage, staging helper, stage snapshot,
presets, film presets, isolated working snapshot, non-rendered, stage
helper process, cgo

**What it is.** A `main` package, a helper the app runs: it makes an
isolated, non-rendered working snapshot of a scene (verb `stage`) and
lists film presets (verb `presets`), writing them in the `stagewire`
form. It draws nothing; the app's working view draws the snapshot.

**Where it sits.** Run as a command by Ferruccio; nothing imports it.
It leans on `native/internal/stagewire`, `native/internal/workspace` and
slayer's `job`. `stage_cgo.go` and `stage_nocgo.go` are the two builds.
Not to be confused with slayer's `stage` package.

**Start reading at.** `main.go`, the verbs; `stage_cgo.go`.

**Notes.** None.
