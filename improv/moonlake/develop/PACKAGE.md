# improv/moonlake/develop

rg search terms: develop frames, tone map, sum frames, exposure in stops,
bloom, white balance kelvin, knee and top, Develop, Options,
DefaultOptions, raw to png

**What it is.** The CPU developer for moonlake. `Develop` sums a list of
frames into one picture and tone maps it to an 8-bit image. Exposure is in
stops, a white-balance temperature in kelvin can balance the sum first, and
the options set the knee, the top and the bloom. It refuses a nil frame.

**Where it sits.** Imported by `improv/moonlake/omnipositor` and its
command. It leans on `render/frame`, `render/colour`, `raw` and `observer`.
Not to be confused with `omnipositor/gpudevelop`, the Metal version of the
same step, or with the `develop` verb of `door`.

**Start reading at.** `develop.go`, the whole package.

**Notes.** Two implementations of one step exist: this and
`omnipositor/gpudevelop`, which restates the shoulder for the GPU.
