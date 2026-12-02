# ferruccio/cmd/atelier

rg search terms: atelier, Fyne prototype, authoring prototype, open,
proof, fyne window, scene editor prototype, ferruccio fyne

**What it is.** A `main` package: the separate Fyne authoring prototype,
built on puzzlemouth. Verbs `open` (a window on a scene) and `proof`
(`proof.go`, writes a screenshot and its provenance through
`internal/capture`). It is Ferruccio's older, Fyne-based interface.

**Where it sits.** Run as a command; nothing imports it. It leans on
`internal/studio` (the Fyne workspace), `internal/preview` and
`internal/capture`. Not to be confused with `native/cmd/ferruccio`, the
GoGPU app, which `ferruccio/README.md` describes as the working
application.

**Start reading at.** `main.go` for the verbs; `proof.go` for the proof.

**Notes.** The native app does not import `internal/studio`; only
`cmd/atelier` and `cmd/atelier-capture` do (measured with `rg`). Whether
this prototype is still shipped is unclear from the code.
