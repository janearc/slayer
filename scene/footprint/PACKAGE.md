# scene/footprint

rg search terms: view footprint, frustum, perspective view, bounded
geometry, Perspective, Assessment, interval, span, visibility of bounds,
eye and field of view, terrain extent seen

**What it is.** Assesses bounded geometry through an explicit perspective
view: given an eye, a field of view and an image size, it says what a view
covers. It does not infer terrain extrema, lens optics or a world's height
datum.

**Where it sits.** Used by `scene/island`, `terrain`, `improv/searching`
and `cmd/island`. Leans only on `maths`. Not to be confused with
`scene/frame`, which anchors a spherical world.

**Start reading at.** `perspective.go` for `New`; `assessment.go`;
`frustum.go`; `interval.go` and `span.go` for the interval arithmetic.
