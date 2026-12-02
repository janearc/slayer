# research

rg search terms: research-derived-data.yml, named values, published numbers,
Value, Read, Observe, slayer sources verify, observatory references, cassini, new
horizons, no numbers in code

**What it is.** Exposes the named numbers recorded in
`research-derived-data.yml`, so callers read recorded data instead of keeping
copies of published values in code. `Value(name)` returns one; `Read()` returns
them all; `Observe` reports each use. `slayer sources verify` checks the values
against their pinned sources before a build.

**Where it sits.** Imported by `flame`, `fuelbed`, `plume`, `gpu`,
`manufacture`, `manufacture/plants/conifers`, `scene/named`, `door` and
`improv/quasar/*`. It imports no slayer package. Not to be confused with
`sources`, which fetches and hashes the cited works; this holds numbers
derived from them.

**Start reading at.** `research.go`; then `research-derived-data.yml`.

**Notes.** The directory also holds data and tooling for spacecraft models
(`cassini-huygens/*.glb`, `export-stl.mjs`, `repair.py`; `new-horizons/vtad`)
and `observatory-family-references.yaml`; none is Go code.
