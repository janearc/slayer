# camera

rg search terms: camera path, camera move, Timed, Travel, Zoom, NewZoom,
ease, look target, repeatable camera, elapsed time, hold

**What it is.** Repeatable camera moves in scene space. A `Path` is
made of moves (`Timed` over a duration, or `Travel` at a speed) and a
look target kept apart from them. A `Zoom` eases a value between two
ends. Both are sampled from elapsed time, so they do not depend on
render order or speed.

**Where it sits.** Used by `job`, `session`, `bioforms/framing`,
and `cmd/island`. It leans only on `maths`. Not to be
confused with `film`, which holds the camera projections and sensors.

**Start reading at.** `path.go` for `Path`, `Move` and `New`; `zoom.go`
for `Zoom`.

**Notes.** None.
