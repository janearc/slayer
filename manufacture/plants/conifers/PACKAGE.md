# manufacture/plants/conifers

rg search terms: conifer, spruce, norway spruce, coast redwood, giant sequoia, needles, shoot, PlanShoot, NeedleSkin, Architecture, Branchlets, Tree, conifer-profiles.yaml, SpruceStyle

**What it is.** Every conifer slayer makes, on the CPU and the GPU alike: the recursive
shoots, needles and habit of the tree. The embedded `conifer-profiles.yaml` has the
authored `spruce`, `norway`, `coast-redwood` and `giant-sequoia`, plus the
[tree allometry profiles](../../../doc/model/vegetation/tree-allometry.md). `PlanShoot`
plans a shoot of a given style and length; `NeedleSkin` builds a needle's triangles;
`Architecture` and `Tree` describe the whole tree's habit.

**Where it sits.** Imported by `manufacture` and by
`manufacture/testdata`. It leans on `manufacture/branching`,
`geometry`, `profilecheck`, `maths` and `research`.

**Start reading at.** `shoot.go` for `PlanShoot`; `architecture.go`;
`profiles.go` for `Read`.

**Notes.** `recorded_test.go` checks the authored trees and shoots
against their full geometry hashes. `observed_record_test.go` checks
the hulls of the allometry profiles.
