# ninjafilm/maths

rg search terms: typed units, Power, Temperature, Area, Watts, Kelvin,
SquareMetres, SolarLuminosities, Planck's law, unit types

**What it is.** Typed power (watts), temperature (kelvin) and area (square
metres), with Planck's law (`planck.go`, `area.go`, `maths.go`).
Constructors validate each quantity; distinct types stop a temperature
being passed where a power is wanted.

**Where it sits.** Imported by `ninjafilm/lights` and `ninjafilm/sensor`
only (measured), and neither of those is imported by non-test code. It
leans on `ninjafilm/data`. Not to be confused with the root `maths`,
slayer's vectors, lights and rays, which most of ninjafilm imports.

**Start reading at.** `maths.go` for the unit types; `planck.go` for the
law.

**Notes.** Named like the root `maths` but unrelated to it. Reached by
no command, only through two packages that are themselves reached by
tests alone.
