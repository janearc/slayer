# ferruccio/cmd/atelier-capture

rg search terms: atelier-capture, snapshot, capture Fyne canvas, review
screenshot, software-rendered widgets, venus, titan study, PNG and
receipt

**What it is.** A `main` package with one verb, `snapshot`: it exports
the real Fyne widget tree of the atelier prototype to one new PNG, with
a receipt, for visual review. It is software-rendered and is not a
native-window screenshot. `--study` picks `venus` or `titan`.

**Where it sits.** Run as a command; nothing imports it. It leans on
`internal/studio` and `internal/capture`. Not to be confused with
`cmd/atelier`, which opens the prototype itself.

**Start reading at.** `main.go`, the one source file.

**Notes.** Tied to the Fyne prototype, not the native app.
