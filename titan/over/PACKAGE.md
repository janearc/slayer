# titan/over

rg search terms: made ground over a map, terrain detail, flutes, beds,
roughness, fall line, ledges, smoothed normal, finer than the map, cliff face
detail, Honopu

**What it is.** Lays made ground over a map's shape: detail finer than the map, on one
fixed stretch of it, every part said to be made. Every surveyed height stays where the
survey put it; between samples the stretch is cut finer along the map's triangles.
Detail moves each new corner along the smoothed normal, not straight up. Flutes are
channels cut down the fall line, beds are level ledges at a stated height spacing, and
roughness is read from the map at the scale it resolves.

**Where it sits.** Imported by `session` and `scene/honopu`. It leans on
`maths`, `maths/noise` and `mesh`. Not to be confused with `titan`, which
subdivides a whole sphere; this works on one stretch.

**Start reading at.** `over.go` for the entry; `assemble.go` for joining map
and detail; `detail.go` for the three kinds of detail.
