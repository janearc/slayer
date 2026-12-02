# manufacture/plants/conifers

rg search terms: conifer, spruce, norway spruce, coast redwood, giant sequoia, needles, shoot, PlanShoot, NeedleSkin, Architecture, Branchlets, Tree, conifer-profiles.yaml, SpruceStyle

**What it is.** Every conifer slayer makes, on the CPU and the GPU
alike: the recursive shoots, needles and habit of the tree. The
embedded `conifer-profiles.yaml` has four rows: `spruce`, `norway`,
`coast-redwood` and `giant-sequoia`. `PlanShoot` plans a shoot of
a given style and length; `NeedleSkin` builds a needle's triangles;
`Architecture` and `Tree` describe the whole tree's habit.

**Where it sits.** Imported by `manufacture` and by
`manufacture/testdata`. It leans on `manufacture/branching`,
`geometry`, `profilecheck`, `maths` and `research`.

**Start reading at.** `shoot.go` for `PlanShoot`; `architecture.go`;
`profiles.go` for `Read`.

**Notes.** This is the one conifer path. `recorded_test.go` holds the
SHA-256 of every conifer the book makes, as `slayer catalogue hash`
prints it,
so a change to the trees shows as a changed line.
