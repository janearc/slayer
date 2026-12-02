# ninjafilm/crystal

rg search terms: film grain, crystal size, crystal density, Nutting's law,
expected count, Counted, Chance, count fluctuation, grain noise, seeded
variation

**What it is.** Photographic grain from crystal size and density.
Nutting's law gives the expected count of crystals struck; seeded
variation approximates the fluctuation in that count that makes a
developed frame grainy. `New(across)` makes a `Crystal`; `Counted` and
`Chance` turn an expectation and a seeded draw into a count.

**Where it sits.** Used by `ninjafilm/lay`, `ninjafilm/record`,
`ninjafilm/roll` and `ninjafilm/shelf`. It leans on `ninjafilm/hash` for
the seeded draw and `ninjafilm/number` for checks. Not to be confused
with `ninjafilm/grain`, which is gradient noise for the print.

**Start reading at.** `crystal.go`, the only source file.
