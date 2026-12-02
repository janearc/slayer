# ferruccio/internal/draft

rg search terms: draft, edit job yaml, keep comments, Document, Change,
add recipe, group, authored map, pose, physical lens, move camera,
import height, PreviewCamera, thing scale

**What it is.** Edits one slayer job (a scene document) without
discarding its source comments. A `Document` is opened from source text
or made new, and changes to it are `Change`s: add a recipe or a group,
move the camera, pose a part, set a physical lens or frame, import a
height map, scale a thing. It holds the drafting rules; it draws
nothing.

**Where it sits.** Used by `internal/preview`, `internal/studio`,
`native/internal/workspace`, `native/internal/look` and
`native/internal/picking`. It leans on `internal/assets`. Not to be
confused with `job`, which is slayer's job schema.

**Start reading at.** `draft.go` for `Document`; `open.go`;
`ADD-RECIPE.md` and `POSE-DESIGN.md` for the designs.

**Notes.** None.
