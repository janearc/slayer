# manufacture/animals/vertebrates/reptiles/pliosaurs

rg search terms: pliosaur, plesiosaur, marine reptile, NewComposite, NewContinuous, continuous skin, baseline, flipper, PliosaurStudy

**What it is.** Builds a pliosaur from a `reptiles.Profile` in two
ways. `NewContinuous` makes one continuous skin; `NewComposite` makes
a composite of parts placed at a `maths.Subspace`. Both return posed
`thing.Thing` parts at a swim phase.

**Where it sits.** Imported by `manufacture` (`PliosaurStudy`,
`PliosaurContinuousSkin`). It leans on `reptiles`,
`manufacture/geometry`, `maths`, `scene/shape` and `scene/thing`.

**Start reading at.** `continuous.go` for the skin; `baseline.go` for
the composite.

**Notes.** About 180 lines and no tests in this directory.
