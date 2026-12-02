# manufacture/profilecheck

rg search terms: profile book, profile check, yaml validation, Rows, PlantRows, NumbersPresent, SpeciesNumbersPresent, Authored, Based, ColourShares, Field, Alias, Figure, Constant, Section

**What it is.** Validates the YAML boundaries of profile books: that
rows exist, that required numbers are present, that a row says its
status, who authored it, when and from what source, and that colour
shares are sound. `Rows` and `PlantRows` read typed rows; `Field` and
`Alias` read yaml nodes.

**Where it sits.** Imported by 17 files across `manufacture` and every
subpackage that has a profile book (kelp, squid, sauropods,
theropods, birds, fishes, pinnipeds, whales, reptiles, snakes,
cacti, conifers, ferns, seasonal). It imports no slayer package.

**Start reading at.** `check.go` for `Rows` and the field checks;
`figures.go`; `plants.go` for `PlantRows`.

**Notes.** About 400 lines; the shared gate for profile books.
