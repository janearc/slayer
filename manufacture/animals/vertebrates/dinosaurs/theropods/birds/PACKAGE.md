# manufacture/animals/vertebrates/dinosaurs/theropods/birds

rg search terms: bird, birds.yaml, plumage, feathers, covert, wing fold, Standing, Specimen, bird skeleton, bird poses, bird profile book, Embedded

**What it is.** Profile-driven birds built from a shared skeleton and
plumage. The embedded `birds.yaml` rows are named by common name
(black-faced, little grey, Pacific yellow-legged, white, great
white-tailed and others). A `Book` is read with `Read`; a `Specimen`
is built from a row and a pose (`Standing` and others), with body,
limbs, outline and feathers each in their own file.

**Where it sits.** Imported by `manufacture` (`bird_kind.go`,
`bird_profiles.go`). It leans on `bioforms/skeleton`,
`manufacture/branching`, `geometry`, `profilecheck`, `maths`, `mesh`
and `scene/thing`.

**Start reading at.** `bird_kind.go` for `Specimen`; `bird_profiles.go`
for `Book`; `bird_bones.go` for the skeleton.

**Notes.** Nested under `theropods` but does not import it. Its files
carry a `bird_` prefix that repeats the package name.
