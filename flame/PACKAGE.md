# flame

rg search terms: firelight, soot emission, flame, black body, Kirchhoff,
optical depth, flame puffing, flame palette, composition, convection,
flame body, colours, radiative fraction

**What it is.** Models firelight from hot soot, and flame puffing as a
function of size. Emission is absorptivity times black-body radiance;
soot absorptivity is one minus the exponential of negative optical
depth, which favours blue absorption, so a flame is bluer than a grey
body at the same temperature. Comments beside parameters say whether
each is measured, a modelling choice or visual tuning.

**Where it sits.** Used by `gpu`, `manufacture`, `plume` and `session`.
It leans on `maths`, `maths/noise`, `observer`, `radiance`, `research`,
`scene/medium` and `scene/texture`. Not to be confused with `fuelbed`
(heat and fuel), `plume` (smoke column) or `firefront` (ignition order).

**Start reading at.** `flame.go`; `body.go` for the flame shape;
`colours.go` for the palette.

**Notes.** None.
