# burning-trousers/mocks

rg search terms: mock, mockgen, generate.sh, go generate, mediummock,
shapemock, tracer mocks, mocks of scene packages, NaN edge call it must not
make

**What it is.** The home of the mocks the tracer's tests make of what it
reads from its scene packages, one package each (`mediummock`,
`shapemock`), made by uber's mockgen from `generate.sh`. They are for
tests that need a part to answer what a closed-form part would not: a
NaN, an edge, a call the tracer must not make.

**Where it sits.** This directory holds only `generate.go` (a
`go:generate` line) and `generate.sh`; the mocks are in its two
sub-packages. Nothing imports this package.

**Start reading at.** `generate.sh` for what is mocked
(`Shape`, `GeometricNormaler`, `Medium`, `Timed`).

**Notes.** A mock package with no code of its own; not dead, it only
drives generation. Not to be confused with `burning-trousers/fake`.
