# manufacture/animals/cnidarians/coral

rg search terms: coral, branching coral colony, cnidarian, Branch, Spec, Placed, Skin, Normals, Texture, coral skin, polyp

**What it is.** Builds authored branching coral colonies. A `Spec`
(`Default` gives one) describes a colony; the package grows it with
`manufacture/branching` and returns the skin triangles (`Skin`) and
normals for a `Branch`. Generic over `geometry.Triangle`.

**Where it sits.** Imported by `manufacture` only (`coral.go` there).
It leans on `manufacture/branching`, `geometry`, `maths` and
`maths/noise`.

**Start reading at.** `coral.go`, the whole package (about 150 lines of
code, with tests in `coral_test.go`).

**Notes.** It has no profile book; the numbers are in `Default`.
