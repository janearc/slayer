# burning-trousers/animation

rg search terms: committed 4K comparison, two renderers, 5000 redwood,
BenchmarkCommitted4K, review-4k, measurement.json, native outcomes, JND
budget, alpha agreement, hillside executable

**What it is.** A benchmark and its checks, with no non-test code. It
draws one 5000-redwood scene at 4K with two committed builds of slayer,
changing only the renderer, then compares every developed PNG pixel:
the share past one just-noticeable difference (two percent allowed), the
worst pixel, and alpha agreement. It writes `measurement.json` with the
clean git revision and hashes.

**Where it sits.** Test-only: both Go files are `_test.go`, built only on
darwin, and nothing imports it. It expects a prepared executable at
`out/review-4k/hillside` and is not run by the normal suite. It reaches
slayer through `raw`, `set` and `sources`.

**Start reading at.** `README.md` for how a run is set up;
`measurement_test.go` for the benchmark; `comparison_test.go` for the
pixel comparison.

**Notes.** `go doc` fails here (no non-test package files); that is the
test-only shape, not dead code. A run needs the render queue operator.
