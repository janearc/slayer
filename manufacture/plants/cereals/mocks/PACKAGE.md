# manufacture/plants/cereals/mocks

rg search terms: mock ground, MockGround, NewMockGround, gomock, mockgen,
cereals test mock, generated mock, field ground

**What it is.** A mock package: the generated go.uber.org/mock mock of
`cereals.Ground` (`ground.go`), made by `generate.sh`. It is for tests of
code that lays a field on ground.

**Where it sits.** Imported by `manufacture/plants/cereals`'s tests only.
It imports `maths`.

**Start reading at.** `generate.sh` for how the mock is produced.

**Notes.** Generated; do not edit `ground.go` by hand.
