# manufacture/animals/vertebrates/mammals/pinnipeds

rg search terms: seal, harbor seal, hawaiian monk seal, walrus, pinniped, WalrusStudy, WalrusSkeleton, HarborSealCoat, SealCornea, Loft, NewLoft, SpinePose, Ribs, tusks

**What it is.** The pinniped makers: harbor seal, Hawaiian monk seal
and walrus (three rows in the embedded `profiles.yaml`). It builds the
skeleton, a lofted skin bound to it, the coat texture
(`HarborSealCoat`), the cornea and the pose. `NewLoft` lofts a skin
from a `Profile`; `WalrusStudy` returns a posed walrus.

**Where it sits.** Imported by `manufacture` (`pinniped.go`,
`seal_kind.go`). It leans on `bioforms/skeleton`,
`mammals`, `manufacture/geometry`, `profilecheck`, `maths`,
`maths/noise`, `mesh` and `scene/shape`, `texture` and `thing`.

**Start reading at.** `profiles.go` for `Book`; `harbor_seal.go` and
`walrus.go` for the two makers.

**Notes.** About 11,400 lines with tests. File names are `harbor_seal_*` and `walrus_*`; the monk
seal has no files of its own.
