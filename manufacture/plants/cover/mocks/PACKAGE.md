# manufacture/plants/cover/mocks

rg search terms: mock ground, MockGround, NewMockGround, gomock, mockgen,
cover test mock, generated mock, plant cover ground

**What it is.** A mock package: the generated go.uber.org/mock mock of
`cover.Ground` (`ground.go`), made by `generate.sh`. It is for tests of
code that lays plants on ground.

**Where it sits.** Imported by `manufacture/plants/cover`'s tests only.
It imports `maths`.

**Start reading at.** `generate.sh` for how the mock is produced.

**Notes.** Generated; do not edit `ground.go` by hand.
