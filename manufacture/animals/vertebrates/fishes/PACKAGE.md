# manufacture/animals/vertebrates/fishes

rg search terms: fish, fish school, kelp coast fish, fish.yaml, FishProfiles, ReadFishProfiles, FishOptions, Group, Recipe, fish body, fin, tail fork, fish skeleton, fish pose

**What it is.** The fish maker. It reads `fish.yaml` (four species of a
kelp coast, one row each; a species more is a row more) and builds a
fish with a skeleton, body, fins and pose, or a school of them
(`fish_school.go`). Fish space is metres, y up, x along the body, snout
toward plus x.

**Where it sits.** Imported by `manufacture` (`fish.go`,
`fish_profiles.go`). It leans on `bioforms/skeleton`,
`manufacture/branching`, `geometry`, `profilecheck`, `maths`, `mesh`,
`scene/shape` and `scene/thing`.

**Start reading at.** `fish.go` for the maker; `fish_profiles.go` for
`ReadFishProfiles`; `fish.yaml` for the header on the coordinate frame.
