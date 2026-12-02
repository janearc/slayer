# improv/moonlake/mist

rg search terms: moonlit mist, mist over lake, Apply, Config, Image,
MaxPixels, tree mask, water mask, moon column, forward scatter, pfm read
write, veil

**What it is.** `Apply` lays mist over an image: thinning upward from the
shore, densest far across the lake, stronger near the moon's column, moving
with its seconds and seed, and kept off a tree mask. `Read` and `Write`
handle PFM files, and `MaxPixels` bounds the image size.

**Where it sits.** Imported by `improv/moonlake/mistlake` (the command),
`improv/moonlake/omnipositor` and `omnipositor/gpumist`, which aliases its
`Config` and `Image` and redoes `Apply` on Metal. It imports no slayer
package. Not to be confused with `matte`, which blends water in.

**Start reading at.** `mist.go` for `Apply`; `pfm.go` for the file format.

**Notes.** Defines its own PFM `Image`, `Read` and `Write`, as `matte`
does (both seen with `go doc`).
