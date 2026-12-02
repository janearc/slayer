# ninjafilm/shelf

rg search terms: stock shelf, film stocks, Tables, Of, stock names, stock
assembly, records for a stock, csv to stock, provenance

**What it is.** Assembles film stocks from the stock, record and gauge
tables: each stock has one row and one or more record rows. `Of(stocks,
records, gauges)` gives `Tables`, which lists stock names and serves a
stock to `roll.Load` (it is the `roll.Shelf`).

**Where it sits.** Used by `ninjafilm` (`Stocks`, `Roll`). It leans on
`ninjafilm/crystal`, `curve`, `data`, `film`, `lay`, `record`, `roll` and
`span`. Not to be confused with `roll`, which loads and develops
a stock, or the root `shelf/` folder, which holds source data.

**Start reading at.** `shelf.go`, the only source file; `data/SOURCES.md`
for where values come from (not every parameter is measured).
