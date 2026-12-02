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
