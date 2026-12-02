# ferruccio/native/internal/look

rg search terms: look, looks.txt, what ferruccio shows, camera selected
thing pointer, Append, MostSeen, Divider, plain text description of the
view, evidence text

**What it is.** Writes down, in plain text, what Ferruccio shows: the
camera, the selected thing, what is under the pointer and what is in
view. It holds only what the display knows; what it cannot tell, it
says it does not know, and why. It is computed when asked, never while
drawing. `Append` adds a block to a `.looks.txt` file.

**Where it sits.** Used by `cmd/ferruccio` (the `look` verb) and
`internal/workspace`. It leans on `internal/draft`, `set`,
`session/placement` and `maths`. Not to be confused with `film`'s `Look`
function, which makes a camera ray.

**Start reading at.** `look.go`; `render.go` for the text; `file.go`.

**Notes.** None.
