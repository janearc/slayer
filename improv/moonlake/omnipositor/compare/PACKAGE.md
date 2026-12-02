# improv/moonlake/omnipositor/compare

rg search terms: compare images, oracle and candidate, CompareImages,
ComparePNG, CompareRaw, difference png, RawResult, image difference
metrics, regression against an oracle

**What it is.** It compares a candidate image with an oracle image and
says how far apart they are: `CompareImages` for decoded images,
`ComparePNG` for two PNG files (and it can write a difference picture),
`CompareRaw` for two raw files.

**Where it sits.** Imported by `omnipositor/cmd/omnipositor`, for its
`compare` verb. It imports `render/frame`. Not to be confused with
`oraclebench`, which compares timing runs, not pictures.

**Start reading at.** `compare.go`, the whole package.

**Notes.** None found.
