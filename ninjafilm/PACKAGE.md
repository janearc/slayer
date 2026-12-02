# ninjafilm

rg search terms: film stock, develop light, darkroom, shutter, grain, Roll,
Stocks, ninjafilm, linear light to picture, motion blur, stock name, gauge,
film emulation

**What it is.** Photographic film for slayer scenes. A renderer hands it
linear light; ninjafilm develops that light with the grain, spectral
sensitivity and colour response of a named stock. The root package is the
front: `Stocks` lists the stock names and `Roll(name, seed)` loads one
roll of a stock. It draws no geometry.

**Where it sits.** Imported by `door`, `render/finish`, `take` and
Ferruccio's `native/internal/workspace`. It leans on `ninjafilm/data`,
`ninjafilm/shelf` and `ninjafilm/roll`; the rest of the tree sits under
those. Not to be confused with `ninjafilm/colour` (the darkroom that makes
display bytes) or `ninjafilm/film` (gauges, lenses, lamps).

**Start reading at.** `README.md` for the model and links; `stocks.go`
for the two functions; `doc/layout.md` for which sub-package does what.

**Notes.** `doc/layout.md` says `lights`, `sensor` and `maths` are not
used by commands; measured: nothing outside `ninjafilm/lights`,
`ninjafilm/sensor` and `ninjafilm/maths` imports those three, and only
their own tests import `lights` and `sensor`. `doc/clutter.md` and
`doc/lighting.md` are marked historical API.
