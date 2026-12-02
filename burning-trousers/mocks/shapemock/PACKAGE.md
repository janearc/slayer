# burning-trousers/mocks/shapemock

rg search terms: mock shape, MockShape, MockGeometricNormaler, gomock,
mockgen, scene/shape mock, geometric normal mock

**What it is.** Generated mocks of `scene/shape`'s `Shape` and
`GeometricNormaler` interfaces: `MockShape` and `MockGeometricNormaler`,
each with its recorder.

**Where it sits.** Imported only by `scene/shape`'s test
`geometric_normal_test.go` (measured). It leans on `maths`. Made from
`../generate.sh`.

**Start reading at.** `shape.go`, the only file.

**Notes.** A mock package, generated; do not edit by hand.
