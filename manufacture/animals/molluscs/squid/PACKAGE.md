# manufacture/animals/molluscs/squid

rg search terms: squid, humboldt squid, NewSquid, BuildRest, Anatomy, Recipe, squid profiles, squid-profiles.yaml, mantle fins tentacles, Book, Read

**What it is.** Builds squid from an illustrative shared body plan. It
reads a profile book (`squid-profiles.yaml`, one row today:
`humboldt-squid`), builds a rest mesh from an `Anatomy`
(`BuildRest`), and `NewSquid` returns the posed `thing.Thing` parts at
a phase of the swim.

**Where it sits.** Imported by `manufacture` (`humboldt_squid.go`). It
leans on `manufacture/animals/molluscs`, `geometry`, `profilecheck`,
`maths`, `maths/noise`, `scene/shape` and `scene/thing`.

**Start reading at.** `squid.go` for `NewSquid` and `BuildRest`;
`profiles.go` for `Book` and `Read`.
