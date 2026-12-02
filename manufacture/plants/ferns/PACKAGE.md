# manufacture/plants/ferns

rg search terms: fern, frond, leaflet, fern profiles, fern-profiles.yaml, Anatomy, Growth, CountRange, FloatRange, fern growth, shared plant maker

**What it is.** The authored fern species used by the shared plant
maker. `Read` loads `fern-profiles.yaml` (a `fern` row with ranges for
frond length, stalk radius and counts); `Growth` turns counts and an
`Anatomy` into a `branching.Growth`.

**Where it sits.** Imported by `manufacture` (`kinds.go` and
`fern_profiles.go`). It leans on `manufacture/branching`, `profilecheck` and
`maths`; it does not import `geometry`. Not to be confused with
`fern_profiles.go` in `manufacture`, the kind side.

**Start reading at.** `growth.go` for `Growth`; `profiles.go` for
`Book` and `Profile`.

**Notes.** The yaml header says its dimensions are picked scenery, not
a species survey.
