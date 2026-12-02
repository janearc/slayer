# burning-trousers/specimens

rg search terms: profile-backed kinds, Profiles, Specimen, plant book,
animal book, alga book, historical population, kelp, pinniped, specimen
population, retired kinds

**What it is.** Supplies profile-backed kinds from the manufactory to the
harness: `Profiles()` returns the `Specimen` list. Its tests hold the
population against loss: additions are allowed, a lost or duplicated
specimen is refused, and broken profile sources and failing constructors
are refused.

**Where it sits.** Imported by the tests of `burning-trousers/manufactory`
and `burning-trousers/mesh` (measured). It leans on `manufacture`.

**Start reading at.** `profiles.go`; `profiles_test.go` for the
population rules; `testdata/kinds-9fabd006.txt` for the recorded kinds.

**Notes.** Has one non-test file but only tests import it. Not dead.
