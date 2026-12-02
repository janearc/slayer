# ninjafilm/hash

rg search terms: deterministic random, seeded draw, site and frame, Bits,
Three, reproducible grain, film random, hash of three indices

**What it is.** Deterministic randomness for film sites and frames. The
same seed, site and frame give the same draw, so a development can be
reproduced exactly. `Bits` returns 64 bits and `Three` a float. The hash
itself is slayer's one hash in `maths/noise`; this package says it in
the film's words and its tests hold it to the film's recorded numbers.

**Where it sits.** Used by `ninjafilm/crystal` and `ninjafilm/lay`. It
leans on `maths/noise`. Not to be confused with the
standard library's `hash`.

**Start reading at.** `hash.go`, the only source file.
