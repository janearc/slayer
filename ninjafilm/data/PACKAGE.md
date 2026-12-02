# ninjafilm/data

rg search terms: stock table, gauges.csv, records.csv, stocks.csv,
picked-numbers.yml, embedded tables, Picked, Whole, Parse, Row, SOURCES.md,
provenance, chosen parameters

**What it is.** The recorded numbers of ninjafilm, embedded in the
binary. It holds the stock, record and gauge tables as CSV text
(`StocksTable`, `RecordsTable`, `GaugesTable`), parses them (`Parse`
into `Row`), and holds the chosen parameters in `picked-numbers.yml`,
read by `Picked` and `Whole`. It keeps recorded data apart from
calculated values.

**Where it sits.** Imported, outside tests, by `ninjafilm`,
`ninjafilm/colour`, `ninjafilm/film`, `ninjafilm/maths` and
`ninjafilm/shelf` (measured). It imports no slayer package.

**Start reading at.** `SOURCES.md` for where each value comes from and
whether it is measured; `data.go` for the embedded files and `Picked`;
`table.go` for the CSV parser.
