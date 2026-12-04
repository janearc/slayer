# typography

rg search terms: font outlines, solid letters, extrude text, 3D text, glyph
triangulation, bevel, Font, Load, Named, Parse, Letter, Make, Layout, Things,
TrueType

**What it is.** Turns font outlines into solid letters by triangulation,
extrusion and bevelling. `Load`, `Named` and `Parse` give a `Font`; `Make`
lays out a `Text` as `Letter` meshes; `Things` turns letters into scene things
with a material and motion. Repeated glyphs share one mesh and differ only in
placement. `Layout` measures a line from a `Metrics` interface.

**Where it sits.** Imported by `session`, `gpu`, `manufacture` and
`manufacture/cities`. It leans on `maths`, `mesh` and `scene/thing`. Not to be
confused with `hud`, which draws flat text over a picture.

**Start reading at.** `font.go` for loading; `text.go` for `Text`;
`extrude.go` for the solid.

**Notes.** `typography/mocks` is the generated mock of `Metrics`.

Scene text can set `voxel-pitch` under `scene.set.texts`. The pitch is the
cube width in metres. Voxel text uses CPU rendering.

```yaml
texts:
  sign:
    words: OPEN
    font: go-bold
    size: 1
    depth: 0.2
    bevel: 0.02
    voxel-pitch: 0.025
    east: 2
    north: 3
    up: 1
  marker:
    words: "🌊"
    font: system-emoji
    size: 0.5
    depth: 0.08
    voxel-pitch: 0.02
    east: 4
    north: 3
    up: 1
```

`VoxelText` samples closed letter outlines. `Emoji` reads a color glyph
from an installed sbix font using the bitmap approach from Miami.
`VoxelEmoji` extrudes the bitmap with an indexed color palette and empty
cells where the source is transparent. The scene's `system-emoji` face uses
the installed Apple Color Emoji font on macOS, with one code point per
stamp. The font is supplied by the operating system.
