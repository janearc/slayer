# render/frame

rg search terms: frame, Frame, Pixel, New, pixel grid, linear light,
coverage, first-hit depth, render result, tracer output

**What it is.** The rendered image container: a pixel grid holding linear
light, coverage and first-hit depth. It is the handoff between tracing a
scene and developing or displaying the image. It checks where a pixel goes,
not what the pixel holds.

**Where it sits.** Imported by many packages (`door`, `render/colour`,
`bioforms/diffusion`, `burning-trousers/...`, `cmd/...`).
Leans only on `maths`. Not to be confused with `scene/frame` (an anchored
world and render-relative positions) or `ninjafilm/frame` (see
`render/carry`).

**Start reading at.** `frame.go`.
