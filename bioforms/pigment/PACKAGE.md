# bioforms/pigment

rg search terms: pigment, markings, freckle, mottle, spots, scatter, scar rake, patch, stroke, mask, Paint, Layer, rest-space metres, footprint, coat pattern

**What it is.** Species-independent markings sampled in rest-space
metres. A `Mask` returns a 0 to 1 amount at a point and footprint;
masks are patches, strokes, scatters (freckles, spots) and scar rakes.
`NewPaint` stacks `Layer` values into a `Paint`. Mottle and spot
styles are here too.

**Where it sits.** Imported by `manufacture`, the primates package
and the snakes package. It leans on `maths` and
`maths/noise`. Not to be confused with `bioforms/ocular` (eyes) or
`scene/texture` (image textures).

**Start reading at.** `layers.go` for `Paint` and `Layer`; `masks.go`
for the mask kinds; `scatter.go` for freckles and spots.

**Notes.** Only `spots_test.go` imports `bioforms/skeleton`; no
production file here does.
