# ninjafilm/span

rg search terms: wavelength interval, nanometre span, inclusive range,
Span, New, rgb channel wavelengths, channel membership, band edges

**What it is.** An inclusive wavelength interval in whole nanometres, and
which of the approximated red, green and blue channel wavelengths fall
inside it. `New(from, to)` validates the interval.

**Where it sits.** Used by `ninjafilm/shelf` only (measured). It leans on
`maths`. Not to be confused with `ninjafilm/film.Gauge`.

**Start reading at.** `span.go`, the only source file; `each_test.go`.
