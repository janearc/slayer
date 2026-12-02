# observe

rg search terms: observation planner, query, Answer, Budget, Frustum, Footprint,
Bounds3, Plane, Tolerance, TimeWindow, Purpose, Outcome, Status, provider
values

**What it is.** The value types that observation planners and providers
exchange: a `Query` (what to observe, over a `Frustum` or `Footprint`, in a
`TimeWindow`, with a `Tolerance` and a `Budget`), an `Answer`, and a `Status`.
It holds no planner and no provider; adapters turn domain objects into these
values.

**Where it sits.** Imported by `section`, `scene/named` and `vaults/school`.
It imports no slayer package. Not to be confused with `observer`, which turns
spectra to colour; the names differ by one letter and the jobs have nothing
in common.

**Start reading at.** `observe.go` for `Query`, `Answer` and `Status`;
`geometry.go` for the geometry types.
