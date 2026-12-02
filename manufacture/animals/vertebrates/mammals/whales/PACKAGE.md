# manufacture/animals/vertebrates/mammals/whales

rg search terms: whale, orca, killer whale, OrcaPose, orca clip, orca anatomy, orca skin, Palette, whales profiles, cetacean

**What it is.** The whale maker; today, one species: `orca`, the only
row in the embedded `profiles.yaml`. It builds the skeleton, a skin
bound to it, the black and white `Palette`, and swim poses and clips
(`OrcaPose`).

**Where it sits.** Imported by `manufacture` (`whale_profiles.go`). It
leans on `bioforms/skeleton`, `mammals`, `manufacture/geometry`,
`profilecheck`, `maths`, `mesh` and `scene/thing`. Not to be confused
with `pinnipeds`, the seals and walrus.

**Start reading at.** `orca.go` for the maker; `profiles.go` for
`Book`; `orca_anatomy.go` for the bones.

**Notes.** Named for the family, holds one species. Test files carry
a `orca_clean_05_` prefix; unclear what 05 counts.
