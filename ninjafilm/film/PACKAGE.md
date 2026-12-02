# ninjafilm/film

rg search terms: film gauge, camera projection, pinhole, Lens, Projection,
Emitter, Beamer, Sun, Spot, Flood, Laser, Radar, Look, Focal, Hubble,
recording area, camera ray

**What it is.** Gauges, camera projections and lamps. A `Gauge` is the
recording area and grain of a film format. A `Projection` (`Pinhole`,
`Lens`, `Hubble`, `Swath`) turns a pixel into a ray; an `Emitter` (`Sun`,
`Spot`, `Flood`, `Laser`, `Radar`) is a source of light. `Table`, from
`Shipped` (from `ninjafilm/data`) or `From` (CSV text), is the set of
gauges.

**Where it sits.** Used by `ninjafilm`, `ninjafilm/lens`,
`ninjafilm/roll`, `ninjafilm/shelf`, `scene/smoke`, `set` and `take`;
also by `session`, `section`, `gpu` and `session/placement` through type
names. It leans on `maths`, `ninjafilm/data` and `ninjafilm/number`. Not
to be confused with `ninjafilm/lens`, which holds a thin-lens projection.

**Start reading at.** `projection.go` for the camera side; `emitter.go`
for lamps; `gauge.go` for film formats.

**Notes.** Projections exist here (`Pinhole`, `Lens`) and in
`ninjafilm/lens` (`Thin`); both implement `film.Projection`.
