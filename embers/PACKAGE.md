# embers

rg search terms: firebrand, embers, ember trajectory, cooling, fireworks
shell, Mortar, Shell, DisplayShell, Particle, Spec, prescribed
trajectories, rendering model, splitmix

**What it is.** Describes prescribed firebrand trajectories and their
cooling, including fireworks shells (`DisplayShell`, `Mortar`). It is a
rendering model, not a combustion or secondary-ignition solver: the
paths are given, not predicted. `New(Spec)` returns an emitter of
particles.

**Where it sits.** Used by `set`, `session` and `manufacture`. It leans
on `maths` and `maths/noise`. Not to be confused with `firefront`, which
schedules ignition, `flame`, which models flame light, or `plume`.

**Start reading at.** `embers.go` for `Spec`, `Source` and `New`;
`shell.go` for fireworks shells; `display.go`.

**Notes.** `testdata/` holds a Go file (`sample.go`) that imports this
package, beside C reference code and vectors for the splitmix generator.
