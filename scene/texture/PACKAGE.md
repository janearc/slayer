# scene/texture

rg search terms: surface appearance, Texture, Sample, Detail, footprint,
Asphalt, Aurora, Banded, Boarded, Canvas, cities, cloth, lava, wood,
street, 3D texture, procedural pattern

**What it is.** Describes spatially varying surface appearance. A texture
is evaluated at a three-dimensional local point, not only through a wrapped
image, so a checker cuts through a sphere as cubes. Holds many patterns:
banded planets, boards, cities at night, cloth, lava, wood, street, aurora
and tiled ones. `Sample` evaluates one with a footprint.

**Where it sits.** Used by `gpu`, `manufacture`, `flame`, `scene/bodies`,
`scene/bodies/template`, `scene/generate`, `scene/named`, `scene/world`
and others. Leans on `maths`, `maths/hexes`, `maths/noise`. Not to be
confused with `materials`, which holds measured optical data.

**Start reading at.** `texture.go` for the interface and `Sample`;
`defined.go`; `picked-numbers.yaml` for picked numbers.

**Notes.** `scene/texture/mocks` holds the mock of `Footprinted`.
