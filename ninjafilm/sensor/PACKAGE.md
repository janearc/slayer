# ninjafilm/sensor

rg search terms: light collector, detector, sensor area, channels, Collect,
Collector, Response, Counts, Reading, spectral fraction, telescope, camera
model

**What it is.** A light collector: an area with one or more channels, each
recording a fraction of the spectral power that arrives (`Collect`,
`Counts`, `Reading`). Camera and telescope models are planned above this;
the doc comment says neither is implemented.

**Where it sits.** Imported by nothing but its own tests (measured). It
leans on `ninjafilm/maths` and libtheme's `bands`. Not to be confused
with `film.Gauge`, the film's recording area.

**Start reading at.** `collector.go`, then `response.go`.

**Notes.** Not imported by any non-test code; `doc/layout.md` says the
same. Test-only in use, and the planned models above it do not exist.
