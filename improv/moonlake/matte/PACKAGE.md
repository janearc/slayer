# improv/moonlake/matte

rg search terms: sea matte, blend sea into raw, shore row, water mask,
moon radius, Apply, Config, Image, Read, Write, pfm, raw image

**What it is.** `Apply` blends a sea image into a raw from the shore row
down, easing over a few rows either side, or by a water mask when there is
one. The sea is scaled by the moon's mean luminance times its disc area, so
it lands in the raw's units. `Read` and `Write` handle the PFM file.

**Where it sits.** Imported by `improv/moonlake/omnipositor`, `seamatte`
(the command) and `omnipositor/gpumatte`, which aliases its `Config` and
`Image` and redoes `Apply` on Metal. It imports no slayer package. Not to
be confused with `mist`, which lays mist rather than water.

**Start reading at.** `matte.go`, the whole package.

**Notes.** Its `Image` and `Read`/`Write` are the same shape as `mist`'s;
the two define their own PFM reader and writer (both have `Read`, `Write`,
`Image`, measured with `go doc`).
