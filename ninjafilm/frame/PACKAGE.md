# ninjafilm/frame

rg search terms: frame, pixel grid, linear light, coverage, depth, Pixel,
NewPixel, Frame, glimpse, picture buffer

**What it is.** The pixel grid a renderer hands to the film: each `Pixel`
holds linear red, green and blue, coverage and depth. `New(width, height)`
makes a `Frame`; `NewPixel` makes one pixel.

**Where it sits.** Used by `ninjafilm`, `ninjafilm/colour`,
`ninjafilm/lens`, `ninjafilm/roll`, `render/carry` and `take`. It leans
on `maths`. Not to be confused with `render/frame`, which is a separate
package of the renderer, or `ninjafilm/lens.Frame`, a film size.

**Start reading at.** `frame.go`, the only source file.
