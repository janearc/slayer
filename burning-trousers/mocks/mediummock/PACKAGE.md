# burning-trousers/mocks/mediummock

rg search terms: mock medium, MockMedium, MockTimed, gomock, mockgen,
scene/medium mock, participating medium mock

**What it is.** Generated mocks of `scene/medium`'s `Medium` and `Timed`
interfaces: `MockMedium` and `MockTimed`, each with its recorder.

**Where it sits.** Imported only by tests: `gpu/beam_integral_test.go` and
`scene/medium/forwarding_test.go` (measured). It leans on `maths` and
`scene/medium`. Made from `../generate.sh`.

**Start reading at.** `medium.go`, the only file.

**Notes.** A mock package, generated; do not edit by hand.
