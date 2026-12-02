# ninjafilm/number

rg search terms: finite check, positive check, Finite, Positive, Sum,
rgb sum, channel sum, number helpers, nan guard

**What it is.** Three small helpers used to validate film numbers:
`Finite` (a light has no NaN or infinity), `Positive` (an amount is above
zero) and `Sum` (the total of a light's channels).

**Where it sits.** Used by `ninjafilm/crystal`, `curve`, `film`, `lay`,
`lens`, `record`, `roll` and `take`. It leans on `maths`. Not to be
confused with `ninjafilm/maths`, which holds typed units.

**Start reading at.** `number.go`, the only source file.
