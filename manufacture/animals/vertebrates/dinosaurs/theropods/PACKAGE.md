# manufacture/animals/vertebrates/dinosaurs/theropods

rg search terms: theropod, allosaurus, allosaurus-profiles.yaml, DefaultStudy, TheropodProfiles, ReadTheropodProfiles, Recipe, theropod study, bipedal dinosaur

**What it is.** The theropod maker. Today it holds one row,
`allosaurus` (`allosaurus-profiles.yaml`), read by
`ReadTheropodProfiles`; `DefaultStudy` returns the posed parts of the
allosaurus study at a time `seconds`.

**Where it sits.** Imported by `manufacture` only
(`allosaurus_bioform.go`, `allosaurus_profiles.go`). It leans on
`manufacture/geometry`, `profilecheck`, `maths`, `mesh`, `scene/shape`
and `scene/thing`. Birds are a child directory, `theropods/birds`; this
package does not import it.

**Start reading at.** `allosaurus.go` for the maker; `profiles.go` for
the book.

**Notes.** Named for the order but holds one species.
