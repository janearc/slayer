# scene/swatches

rg search terms: paint box, named paints, swatches, Palette, reflectance,
lamp swatch, Light, srgb FromLight, Mercury, Chalk, Daylight, colour names

**What it is.** The named paint box used by the original scenes. Each paint
is a libtheme swatch of daylight reflectance, each channel at most one;
lamp swatches describe emitted light and may exceed one. `Light` converts
either to the linear RGB the renderer uses. Holds planet `Palette`s.

**Where it sits.** Used by `set`, `stage`, `biome`, `manufacture`,
`manufacture/cities`, `scene/smoke`, `scene/generate`,
`scene/bodies/template` and `render/shortcut`. Leans only on `maths`.

**Start reading at.** `swatches.go`; `named.go`; `bodies.go`.
