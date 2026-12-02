# ferruccio/internal/preview

rg search terms: preview, render fully, frozen draft, Azazel queue,
queue receipt, SLAYER_CACHE, SLAYER_SHELF, RequireCache,
ChildEnvironment, child-output.txt, direct render, output preset

**What it is.** Renders frozen drafts through an explicitly chosen
transport: a direct child render, or a request sent to Azazel's queue
(`protocol.go`, `queue_receipt.go`, `azazel-request.schema.json`). It
sets up the child's environment (`SLAYER_CACHE`, `SLAYER_SHELF`),
refuses to run without a cache (`RequireCache`), and keeps the child's
transcript and source manifest with the result.

**Where it sits.** Used by `internal/studio`, `cmd/atelier` and
`native/cmd/ferruccio`, `native/internal/workspace`. It leans on
`internal/draft` and `internal/assets`. Not to be confused with
`native/internal/workingview`, which draws the live working view.

**Start reading at.** `preview.go`; `direct.go` and `full.go` for the
two ways; `QUEUE-DESIGN.md`, `FULL-RENDER.md`.

**Notes.** None.
