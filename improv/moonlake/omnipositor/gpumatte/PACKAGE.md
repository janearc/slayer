# improv/moonlake/omnipositor/gpumatte

rg search terms: gpu matte, metal matte, sea blend, moon reference mean,
water mask maximum, foreground, Apply, Config, Image, experimental

**What it is.** The Metal version of `matte`: it computes the moon
reference's maximum and thresholded channel means, the optional water-mask
maximum and the per-pixel sea blend. `Config` and `Image` are aliases of
`matte`'s.

**Where it sits.** Imported by `improv/moonlake/omnipositor`. It imports
`improv/moonlake/matte` and `metal`. Not to be confused with `matte`, the
CPU version.

**Start reading at.** `README.md`; `matte.go`.

**Notes.** Experimental, per its README. It makes a Metal session and
buffers on every call, and uses float32 where the CPU uses float64.
