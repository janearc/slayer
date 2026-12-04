# scene/voxel/vox

rg search terms: vox, MagicaVoxel, .vox file, voxel model, palette, chunk,
Parse, Encode, Read, Write, ToGrid, FromGrid, z up

**What it is.** MagicaVoxel's .vox file, both ways, as its author publishes
it: MagicaVoxel-file-format-vox.txt and its extension, in the
ephtracy/voxel-model repository. Versions 150 and 200 are read; 150 is
written. Only the models and the palette are read; every other chunk, the
scene graph and materials among them, is skipped.

**Both ways.** `Parse` and `File.Encode` are the file as it is, z up, every
byte of the palette kept. `Read` and `Write` are a model as a
`voxel.Grid` and back: the palette's srgb bytes as linear light, alpha left
out, and the file's axes turned to slayer's in one place, `axes.go`. A file's
x is east and the grid's x; its z is up and the grid's y; its y is north,
and north is the grid's minus z.

**Refusals.** Another beginning or version, a chunk that runs past the end,
bytes after the main chunk, a side of none or past 256 (a place is a byte),
two sizes before a model's voxels, voxels with no size before them, a voxel
outside its model or of no paint, more voxels than cubes, a second palette,
and a file of no models. `Read` also refuses a file with no palette:
MagicaVoxel's default palette is not carried here.

**Where it sits.** Leans on `scene/voxel` and libtheme-css's srgb curve.
Read by `set` for `world.voxels`, and written by `scene/voxel/carve`.
