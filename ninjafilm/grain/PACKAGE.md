# ninjafilm/grain

rg search terms: print grain, perlin noise, gradient noise, Gradient,
seeded noise, lattice, grain size, noise field

**What it is.** Seeded Perlin gradient noise for the grain of a print.
`Gradient(seed, x, y, z)` is zero at integer lattice points and varies
smoothly between them, usually within about minus one to one. It is a
thin restatement of `maths/noise`, which holds the noise itself; the
tests here hold it to the print's recorded numbers.

**Where it sits.** Used by `ninjafilm/colour` (`Grained`). It leans on
`maths/noise`. Not to be confused with `ninjafilm/crystal`, which counts
film crystals, or `ninjafilm/hash`, the film's seeded randomness.

**Start reading at.** `gradient.go`, the only source file.
