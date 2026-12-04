# titan/terrace

rg search terms: terraces, terraced ground, retaining wall, dry-stone wall,
cut and fill, contour, tread, riser, batter, cope, made ground, corn on
terraces, tapering wall, graded margin, daylight, irrigation channel,
andenes, spout, water on terraces

**What it is.** Lays a flight of terraces on a map's ground as terraces are
built: each tread is the ground between two contours of the survey a rise
apart, set level where the earth cut from its uphill part fills its
downhill part, its margin's earth with them.

A riser is the drop between two treads along the contour, and a dry-stone
wall stands on the lower tread as high as the drop, leaning into the hill,
its top course's back on the contour and capped with a cope. Outside the
outline nothing changes.

Inside the outline a margin is graded back into the hillside: the made
ground departs from the natural by at most the grade times its depth
into the margin, so at the outline nothing steps. The margin is the rise
over the grade wide, or wider, so each tread meets it at its level, and
each riser's wall runs on across it as a taper, as high as the drop it
holds, coming to nothing at the outline.

**What it gives.** `Lay` lays a flight and says each tread's level, the
survey's mean, area, cut and fill (the margin's apart), each riser's runs
and drop, and each taper's line and drops. `Laid.Cut` cuts a drawn ground
for it: outside as it was, the margin graded, the risers' uprights.
`Laid.Made` is the made ground's height anywhere in the outline,
`Laid.Level` a tread's past the margin.

`Laid.Topsoil` gives the flat treads, tilled under a field and soil
elsewhere; `Laid.Walls` gives the walls as `manufacture/strew` stacks them;
`Laid.Rows` gives lines along the contours, clear of the walls, the
margin and the water, for a crop's rows.

A flight may carry water: `Laid.Runs` is its way down, a run a tread,
each along a channel at the foot of the wall over the tread, its bed
falling at the water's fall, then across the tread and out through a
spout in the wall below into the next channel, the ends alternating.

`Laid.Watered` gives the channels' linings and the water, falling from
each spout as water poured level off a lip falls; `Laid.Topsoil` cuts
the channels out of the treads.

**Where it sits.** Imported by `set`, which reads a terrain's `terraces`,
and by `session`, which lays each flight before the ground so cameras and
things founded on the ground stand on its treads. It leans on `titan/over`
for its map, `mesh`, `maths` and `manufacture/strew`.

**Start reading at.** `terrace.go` for the flight and `Lay`; `margin.go`
for the grading and the balance; `ground.go` for the cut ground and the
treads; `walls.go` for the risers, walls and rows; `tapers.go` for the
walls across the margin; `water.go` for the water's runs and
`channels.go` for its surfaces; `polygon.go` for the cutting.
