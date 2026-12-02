# globe

rg search terms: planet sphere, planet-sized sphere, ray sphere
intersection, stable quadratic, ground to orbit, Globe, New, radius,
200-bit arithmetic

**What it is.** A planet-sized sphere centred at the local origin, for
views from ground level out to orbital distances. Ray intersection uses
the stable quadratic formula; at Earth's radius float64 resolves the hit
to roughly a nanometre. Tests compare with 200-bit arithmetic.

**Where it sits.** Used by `gpu`, `trace`, `session`,
`session/placement`, `scene/named`, `cmd/island` and
`improv/searching`. It leans on `maths` and `scene/shape`. Not to be
confused with `scene/shape`, which holds the ordinary sphere, or
`planet`.

**Start reading at.** `globe.go`, the one source file.

**Notes.** None.
