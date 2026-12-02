# ninjafilm/lay

rg search terms: layers, stacked layers, mosaic, sites, Lay, New, per inch,
passes, record arrangement, colour film layout, emulsion

**What it is.** How a stock's records are arranged: stacked layers or
side-by-side mosaic sites. `New(name, perInch,
passes)` returns a `Lay`, an interface the roll uses to expose and read
its records.

**Where it sits.** Used by `ninjafilm/roll` and `ninjafilm/shelf`. It
leans on `maths`, `ninjafilm/hash`, `ninjafilm/number` and
`ninjafilm/record`. `ninjafilm/mocks` holds a mock of `Lay`.

**Start reading at.** `lay.go`, the only source file; `clearest_test.go`
for what the clearest case is held to.
