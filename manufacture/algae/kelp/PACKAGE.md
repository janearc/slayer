# manufacture/algae/kelp

rg search terms: kelp, giant kelp, macrocystis pyrifera, stipe, blade, bladder, kelp forest, holdfast, kelp.yaml, Specimen, Members, kelp profiles, moving water

**What it is.** Builds a checked kelp plant or a forest of plants for
moving water. It reads a profile book (`kelp.yaml`, embedded, one
species: `macrocystis-pyrifera`), grows the stipes and fronds through
`manufacture/branching`, and returns shared-geometry groups with the
profile colours (`Members`).

**Where it sits.** Imported by `manufacture` only. It leans on
`manufacture/branching`, `geometry` and `profilecheck`, `maths`, `mesh`
and `scene/shape`. Not to be confused with `manufacture/animals/...`;
kelp is an alga, so it sits under `algae/`.

**Start reading at.** `kelp.go` for `Specimen` and `Options`;
`kelp_profiles.go` for `Read`; `kelp.yaml` for the numbers.

**Notes.** The parent package has `kelp.go` and `kelp_profiles.go`
too; they are the kind side of the same family.
