# lines

rg search terms: spectral lines, emission colour, element spectrum, NIST
wavelengths, sodium line, neon glow, Of, Element, line strengths, emission
lamp colour

**What it is.** Builds the emission colour of an element from its spectral
lines. `Of(name)` returns an `Element` holding wavelengths (nanometres in air,
from NIST) and relative strengths normalized to the strongest line. The
strengths are approximate: for illustration, not spectroscopy. Colour goes
through `observer` and libtheme's light representation.

**Where it sits.** Imported by `scene/named`. It leans on `maths` and
`observer`. Not to be confused with `observer`, which turns spectra to
colour but knows no element.

**Start reading at.** `lines.go` (one file); `known_test.go` for the elements
covered.

**Notes.** `lines` appears among its own importers only through its tests.
