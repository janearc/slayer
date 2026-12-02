# simulation/internal/metalwave

rg search terms: metal wave plan, cauchy spectra, wave.metal, Fields, Mode, Plan, Open, wave evolution on gpu, two retained spectra

**What it is.** Holds two retained Cauchy spectra (`Fields` has `Value` and `Rate`) and their inverses on the Metal side, and evaluates `Mode`s against them with `wave.metal`. `Open` takes a `metalfft.Shape` and the initial `Fields` and returns a `Plan`; `validation.go` checks the inputs.

**Where it sits.** Imported by `simulation/waves` only. It leans on `metal` and `simulation/internal/metalfft`. Not to be confused with `simulation/internal/metalfield`, the same idea for an optical field.

**Start reading at.** `plan_darwin.go` for the plan; `wave.metal` for the kernel; `validation.go` for the input checks.

**Notes.** The plan is darwin only (`plan_other.go` for the rest); `validation.go` has no tag.
