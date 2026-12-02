# ferruccio/native/internal/picking

rg search terms: picking, pick a surface, select by click, ray pick,
manufactured surfaces, authored space scene, Scene, New, hit test

**What it is.** Selects native manufactured surfaces in an authored
space scene. `New(documentText, aspect)` builds a `Scene` from a
document and a picture aspect, so a pointer position can be matched to a
surface.

**Where it sits.** Nothing imports it: no file in the native module,
test or not, names this import path (measured with `rg`). It leans on
`internal/draft`, `film`, `maths`, `scene/shape`, `session/placement`
and `set`. Not to be confused with `internal/workspace`, which owns the
selection in the app.

**Start reading at.** `picking.go`, the one source file.

**Notes.** Imported by nothing, so a candidate for removal or for an
unfinished hookup. Its own tests (`picking_test.go`,
`camera_lens_test.go`) are the only callers.
