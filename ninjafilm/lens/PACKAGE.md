# ninjafilm/lens

rg search terms: thin lens, aperture, focus distance, depth of field,
defocus blur, Thin, NewThin, Expose, Exposing, FrameOf, film dimensions,
circle of confusion

**What it is.** A thin camera lens with focal length, stop, focus
distance and film size. It implements `film.Projection`, so a tracer can
ask it for rays, and it integrates exposure over a shutter opening
(`Thin.Expose`). Refraction is at one plane; points off the focus
distance blur by aperture; all wavelengths are treated alike.

**Where it sits.** Imported by `gpu` (the thin lens is handled apart from
rays in `exposure.go`), `section` and `session`. It leans on `maths`,
`ninjafilm/film`, `ninjafilm/frame` and `ninjafilm/number`. Not to be
confused with `film.Lens`, a simpler lens by focal length and gauge.

**Start reading at.** `lens.go` for `Thin` and `Frame`; `expose.go` for
exposure integration.
