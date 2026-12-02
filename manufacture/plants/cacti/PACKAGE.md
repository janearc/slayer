# manufacture/plants/cacti

rg search terms: cactus, saguaro, columnar cactus, cactus-profiles.yaml, Stem, Column, Skin, Recipe, Policy, ribs, arms, cactus book

**What it is.** The physical parts shared by columnar cacti: a `Stem`
with ribs, built into skin triangles by `Skin`. The embedded
`cactus-profiles.yaml` has one row, `saguaro`. `Read` loads the book
under a `Policy` of limits.

**Where it sits.** Imported by `manufacture` (`cactus.go`,
`cactus_profiles.go`). It leans on `manufacture/branching`,
`geometry`, `profilecheck`, `maths` and `scene/shape`.

**Start reading at.** `stem.go` for `Stem` and `Skin`; `profiles.go`
for `Read`.

**Notes.** Plural name, one species.
