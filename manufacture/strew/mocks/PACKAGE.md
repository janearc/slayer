# manufacture/strew/mocks

rg search terms: mock ground, MockGround, NewMockGround, gomock, mockgen,
strew test mock, generated mock, stone ground

**What it is.** A mock package: the generated go.uber.org/mock mock of
`strew.Ground` (`ground.go`), made by `generate.sh`. It is for tests of
code that lays stones on ground.

**Where it sits.** Imported by `manufacture/strew`'s tests only. It
imports `maths`.

**Start reading at.** `generate.sh` for how the mock is produced.

**Notes.** Generated; do not edit `ground.go` by hand.
