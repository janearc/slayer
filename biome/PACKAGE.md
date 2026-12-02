# biome

rg search terms: tile colours, height and wetness, seas coasts forests
deserts, Fields, World, Make, Feature, Glow, paint tiles, seeded
fields, hex tiles

**What it is.** Paints hexagonal tiles from seeded height and wetness
fields. Neighbouring values form coherent seas, coasts, forests and
deserts without a stored colour for every tile. `Make(Fields)` returns a
`World` that gives a tile's colour and features.

**Where it sits.** Used by `scene/named`. It leans on `maths`,
`maths/hexes`, `maths/noise` and `scene/swatches`. Not to be confused
with `cast`, which builds the mesh on the same tiling, or `bioforms`,
which makes living things.

**Start reading at.** `biome.go` for `Make` and `World`; `features.go`
for the features a tile can carry.

**Notes.** None.
