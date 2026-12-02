# plume

rg search terms: smoke plume, fire plume, buoyant column, eddies, Column, Fire,
New, plume rise, smoke above a fire, plume correlations

**What it is.** Models smoke carried above a fire by buoyant hot air.
Measured fire-plume correlations set the rise, spreading and slowing of the
mean column; eddies rise around it (`eddies.go`). `New(fire)` returns a
`Column` a renderer can sample. It assumes still air and a vertical column,
truncates the plume at its bounding box, and has no stratification.

**Where it sits.** Imported by `session`, `manufacture`, `gpu` and `set`. It
leans on `flame`, `maths`, `maths/noise`, `research` and `scene/medium`. Not
to be confused with `flame` (the fire itself) or `firefront` (spread).

**Start reading at.** `plume.go` for `Column` and `New`; `eddies.go` for the
turbulence.
