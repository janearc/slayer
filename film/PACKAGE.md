# film

rg search terms: camera projection, lens, pinhole, equidistant, sensor,
Gauge, Super8, Focal, Look, laser, spot, radar, Sun, Discs, emitters,
IdentifiedSensor, RayKey, film gauge

**What it is.** Defines the emitters and camera projections of the
tracer: the sources of radiation and the rays used to record it.
Lamps include sun, flood, spot, laser and radar; sensors include
pinhole, lens, equidistant and physical focal lengths and gauges.

`Look` makes a ray for a pixel. `IdentifiedSensor` gives a sensor a key
so its rays can be cached. Its doc says it depends only on `maths` and
libtheme, and a test holds that boundary.

**Where it sits.** Used by about 40 packages, among them `arid`, `gpu`,
`session`, `trace`, `cmd/island` and Ferruccio. Not to be confused with
`emit` (data descriptions of light for the GPU), `camera` (moves over
time) or `ninjafilm` (film stocks).

**Start reading at.** `film.go` for the types; `sensor.go` and
`lens.go` for projection; `laser.go` for lamps.

**Notes.** None.
