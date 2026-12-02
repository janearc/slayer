# ferruccio/native/internal/workspace

rg search terms: workspace, native interface, drafts and previews,
StageSnapshot, ReadDocument, CheckWorking, ProofPreviewsEqual, export,
full render, add recipe, camera, catalogue, authored map, GoGPU window

**What it is.** Connects the GoGPU interface to real drafts and
previews. It is the app's main body: it opens and edits a document
(`document.go`, `draft` changes), stages snapshots through the helper
(`StageSnapshot`, `StageDetailSnapshot`), shows the working view, sends
a preview or full render, exports, and compares previews
(`ProofPreviewsEqual`). About 24,000 lines of Go with tests, ten times
any other native internal package (measured with `wc`).

**Where it sits.** Used by `cmd/ferruccio` and `cmd/ferruccio-stage`. It
leans on `internal/draft`, `internal/preview`, `internal/assets`, the
native `appearance`, `editor`, `look`, `settings`, `stagewire`,
`workingview`, and slayer's `session`, `set`, `job`, `manufacture`,
`ninjafilm`, `oakland` and `film`. Not to be confused with
`ferruccio/internal/studio`, its Fyne counterpart.

**Start reading at.** `document.go`; `live.go`; `full_render.go`;
`FUTIAN-OPEN-DESIGN.md`.

**Notes.** `cmd/ferruccio-stage` links all of it just to stage a
snapshot, so the helper pulls in the window code.
