# ninjafilm/curve

rg search terms: Hurter-Driffield, characteristic curve, density versus
exposure, logistic curve, least density, most density, slope, film response,
projected positive

**What it is.** The response of a projected positive: density as a
function of exposure, taken as a logistic approximation to a
Hurter-Driffield curve. `New(least, most, slope)` validates the three
numbers and makes a `Curve`.

**Where it sits.** Used by `ninjafilm/lay`, `ninjafilm/record`,
`ninjafilm/roll` and `ninjafilm/shelf`. It leans on `ninjafilm/number`
only. Not to be confused with `ninjafilm/colour`'s shoulder, which
compresses display highlights after development.

**Start reading at.** `curve.go`, the only source file.
