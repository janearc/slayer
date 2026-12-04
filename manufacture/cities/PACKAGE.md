# manufacture/cities

rg search terms: city, building design, masses, elements, culture, district, tower, village, yurt, condominium, superblock, lashings, signs, gargoyle, facade, windows, culture cache, era

**What it is.** Makes buildings, singly or a whole city, from a design: what a building
is, said as separable elements (masses, windows, cornices, doors, roof plant), not as
geometry. A design comes from a set file, by hand, or is drawn from a district's
distributions by a seed.

Each element yields a mesh, its placement and its material, and elements that share a
mesh return the same one. It holds no palette, family list or choice as a bare number;
those come from named YAML data (`levels.yaml`, `slope.yaml`, `scavenged.yaml`,
`winnebago.yaml` and others, with `cultures/`).

**Where it sits.** Imported by `manufacture`, `set`, `session` and
`cmd/caprica-place`. It leans on `maths`, `maths/noise`,
`maths/strategies`, `mesh`, `scene/swatches`, `scene/texture`,
`scene/thing` and `typography`; it does not import `manufacture`.
Not to be confused with the `city_*.go` files in `manufacture`, which
wrap this into kinds.

**Start reading at.** `doc.go` for the design; `design.go` and
`composition.go`; `culture.go` with `culture-cache.md`.

**Notes.** About 39,000 lines with tests, in 197 Go files:
towers, signs, lashings, condominiums, a village, yurt and winnebago
share one flat package.
