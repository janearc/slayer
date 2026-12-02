# ninjafilm/record

rg search terms: photosensitive layer, emulsion layer, spectral sensitivity,
Record, Passed, window, image, development curve, absorbed light, dye layer

**What it is.** One photosensitive layer of a stock: its spectral
sensitivity (the window), development curve, grain, and the light its
developed image absorbs. `New(window, image, grain, tone)` builds a
`Record` from a `crystal.Crystal` and a `curve.Curve`; `Passed` is what
passes through a density.

**Where it sits.** Used by `ninjafilm/lay`, `ninjafilm/roll`,
`ninjafilm/shelf`, and by `ninjafilm/mocks`. It leans on `maths`,
`ninjafilm/crystal`, `ninjafilm/curve` and `ninjafilm/number`.

**Start reading at.** `record.go`; `clearest_test.go` for the clearest
frame the record is held to.
