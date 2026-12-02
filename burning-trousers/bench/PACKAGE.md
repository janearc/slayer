# burning-trousers/bench

rg search terms: tracer benchmark, BenchmarkThings, BenchmarkLamps,
BenchmarkGrid, Render, Sampled, per pixel cost, allocations per pixel,
shape queries, lamp queries, performance

**What it is.** Benchmarks of slayer's tracer through its own front doors,
`Render` and `Sampled`, on scenes built from the harness's closed-form
parts. Each benchmark changes one thing (the number of things, lamps, or
rays per pixel) and reports time and allocations per pixel and how often
a shape or a lamp was asked.

**Where it sits.** Test-only: the one file is `bench_test.go`; nothing
imports it. It uses `burning-trousers/fake`, `scene/thing`, `trace`,
`film` and `maths`.

**Start reading at.** `bench_test.go`, the only file.

**Notes.** Test-only, so `go doc` fails here; run with `go test -bench`.
