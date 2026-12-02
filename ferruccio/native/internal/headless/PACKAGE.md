# ferruccio/native/internal/headless

rg search terms: headless Metal, windowless device, test device, Open,
Device, wgpu metal, no fallback backend, draw tests

**What it is.** Opens a Metal device with no window, for tests that must
draw on the hardware Ferruccio itself draws on. It never falls back to
another backend: a test that opens one draws on Metal or not at all.

**Where it sits.** Imported only by two draw tests:
`internal/workingview/view_draw_test.go` and
`internal/workspace/export_draw_test.go` (measured with `rg`). It leans
on GoGPU's `wgpu` and its Metal layer.

**Start reading at.** `headless.go`, the one source file.

**Notes.** Test support only: no non-test file imports it.
