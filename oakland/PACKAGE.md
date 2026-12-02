# oakland

rg search terms: glTF, glb, read glTF, import model, Asset, Instance, Policy,
Limits, height normalization, static mesh import, supported subset

**What it is.** Reads the supported static subset of glTF into slayer meshes.
`Read(path, policy)` returns an `Asset` of instances; a `Policy` says how to
normalize height, and `Limits` bound what is accepted. Anything outside the
subset is refused rather than guessed at.

**Where it sits.** Imported by `set`, `stage`, `door` and the Ferruccio native
workspace. It leans on `maths`, `mesh` and `scene/thing`. Not to be confused
with `set/imports.go`, which handles imported scenes; this package reads model
files.

**Start reading at.** `DESIGN.md` for the subset and why; `api.go` for the
exported types; `document.go` for the parse.

**Notes.** `VALIDATION.md` records what was checked.
