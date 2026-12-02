# ferruccio/internal/capture

rg search terms: screenshot, provenance, receipt, Write, write picture
and receipt, PNG, proof image, capture

**What it is.** Writes a new screenshot and its provenance receipt
together. `Write(path, picture, receipt)` takes an image and any value
for the receipt. It imports no other package.

**Where it sits.** Used by `cmd/atelier`, `cmd/atelier-capture` and
`native/cmd/ferruccio`. Not to be confused with
`cmd/atelier-capture`, which is a command that calls it.

**Start reading at.** `capture.go`, the one source file.

**Notes.** None.
