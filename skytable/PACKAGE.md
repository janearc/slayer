# skytable

rg search terms: sky table, sky illumination table, Of, Table, Rows, nadir to
zenith, azimuth, shared CPU GPU shading, star illumination, lookup interpolate

**What it is.** Samples sky illumination into a table shared by CPU and GPU
surface shading. Rows run nadir to zenith (`Rows` is 33), columns run in
azimuth from negative z toward x. Each entry averages light over its angular
cell and lookup interpolates between four samples, so point-like stars give
stable light instead of depending on a ray hitting one. `Of(sky)` builds it.

**Where it sits.** Imported by `trace` and `gpu`. It leans on 2 slayer
packages (`scene/thing` among them). Not to be confused with `skylight`, which
computes sky light from the air.

**Start reading at.** `skytable.go` (the only source file).

**Notes.** Primary rays that miss geometry still sample the original sky, not
this table.
