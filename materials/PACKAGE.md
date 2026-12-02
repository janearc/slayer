# materials

rg search terms: materials, elements, formula, NewFormula, Material, ByName, mixture, fractions, particle, density, optical constants, x-ray attenuation, Attenuations, metals, alloys, water, semiconductors, band Red

**What it is.** Elements, formulas, bulk materials, mixtures and
particles, with validating constructors. A `Material` is a name, a
formula and a density; it may carry optical constants per band
(`optics.go`) and x-ray mass attenuation per energy (`xray.go`,
`attenuation.go`), each with its source row. Files cover metals,
alloys, semiconductors, water, and yard materials.

**Where it sits.** Imported by `arid`, `manufacture`, `scene/thing`,
`scene/smoke`, `scene/beachsurvey`, `set` and `trace`. It imports no
slayer package. Not to be confused with `scene/texture` or the
`scene/thing` surfaces, which use these values; the design is in
`doc/materials.md`.

**Start reading at.** `materials.go` for `Material`, `NewFormula` and
the element weights; `optics.go`; `xray.go`.

**Notes.** One of its own test files (`metals_thing_test.go`) imports
it. Subpackages `fibre`, `specimen` and `tissue` are separate packages.
