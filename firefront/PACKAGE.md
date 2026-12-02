# firefront

rg search terms: ignition schedule, fire front, prescribed ignition,
fuel locations, Schedule, Event, Target, Spec, New, burn order,
wildfire spread not predicted

**What it is.** Schedules prescribed ignition over fuel locations: given
a `Spec` and a list of `Target`s, `New` returns a `Schedule` that says
what ignites when. It does not predict wildfire spread or solve coupled
atmosphere and fuel.

**Where it sits.** Used by `session` and `set`. It leans only on
`maths`. Not to be confused with `fuelbed`, which evolves heat and fuel,
`embers`, which moves firebrands, or `plume`, which rises from a fire.

**Start reading at.** `front.go`, the one source file.

**Notes.** None.
