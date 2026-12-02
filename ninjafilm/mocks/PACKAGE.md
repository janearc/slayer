# ninjafilm/mocks

rg search terms: mock, MockLay, MockShelf, MockProjection, MockEmitter,
MockBeamer, gomock, mockgen, generated mocks, ninjafilm test mocks

**What it is.** Mocks of the interfaces ninjafilm hands to others, so one
package is tested apart from those it leans on. Uber's mockgen writes
them. There is one mock each for `Lay`, `Shelf` (from `roll`),
`Projection`, `Emitter` and `Beamer` (from `film`); one file each.

**Where it sits.** Imported by `ninjafilm/film` and `ninjafilm/roll`
(measured, in their tests). It leans on `maths`, `ninjafilm/record` and
`ninjafilm/roll`.

**Start reading at.** `doc.go` for what it is; `mocks_test.go` for how
the mocks are held to the interfaces.

**Notes.** A mock package, generated; do not edit by hand. `doc.go` names
`game run mocks` as the maker.
