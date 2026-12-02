# cmd/grissom

rg search terms: grissom, survey viewer, sky triangles, earth hexes, Metal window, viewer.m, observer, weather overlay, netCDF cloud, film verb, window verb, hud

**What it is.** The survey viewer. It lays images onto the sky's triangles and draws them on Metal in a native window, with the earth as hexes beside them. Three views: the sky seen from inside, the earth from outside, and standing at a place on the earth; keys switch layers, outlines and the clock. `--weather` lays a gridded netCDF variable over the earth as cloud. Verbs: `window`, `draw` and `film`. Colour comes from libtheme and data through celestial-data.

**Where it sits.** A main package; nothing imports it. It leans on `observer`, `hud`, `internal/appicon` and `internal/observability`. The window is native code: `viewer.m` and `viewer.h`, built with cgo.

**Start reading at.** `main.go` for the verbs and views; `film.go` for the film verb; `weather.go` for the overlay; `viewer.m` for the window.

**Notes.** Its doc comment lists the keys; the verbs are not described there. Tests are in many small files named for what they hold (`earth_only_test.go`, `native_controls_test.go`).
