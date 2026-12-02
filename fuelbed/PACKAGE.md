# fuelbed

rg search terms: surface fuel, heat and remaining fuel, Bed, Cell,
Reaction, advection, Metal stencil, NewMetal, grass proxy, Mandel,
Evolution, burning grass

**What it is.** Evolves a surface layer's heat and remaining fuel. `New`
makes a CPU reference `Bed`; `NewMetal` makes the same on the GPU as a
retained Metal stencil (`bed.metal`, `advection.metal`). `NewAdvected`
and `NewMetalAdvected` add a `Transport` (advection). The grass proxy cites
Mandel et al.

**Where it sits.** Used by `session`. It leans on `metal` and
`research`. Not to be confused with `firefront` (when ignition happens),
`flame` (the light) or `embers`.

**Start reading at.** `bed.go` for the CPU reference; `metal.go` for the
device version; `proxy.go`.

**Notes.** PACKAGES.md calls it experimental.
