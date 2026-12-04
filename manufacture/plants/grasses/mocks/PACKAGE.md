# manufacture/plants/grasses/mocks

rg search terms: mock ground, MockGround, NewMockGround, gomock, mockgen,
grasses test mock, generated mock, sward ground

**What it is.** A mock package: the generated go.uber.org/mock mock of
`grasses.Ground` (`ground.go`), made by `generate.sh`. It is for tests of
code that stands a sward on ground.

**Where it sits.** Imported by `manufacture/plants/grasses`'s tests only.
It imports `maths`.

**Start reading at.** `generate.sh` for how the mock is produced.

**Notes.** Generated; do not edit `ground.go` by hand.
