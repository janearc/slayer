# improv/moonlake/omnipositor/oraclebench

rg search terms: benchmark report, ParseBSDTime, time -l output, resident
set size, EnvironmentSnapshot, AssessComparability, AggregateRuns,
RunSample, StageSample, load power memory pressure, Command, Duration json

**What it is.** The shapes and rules for timing reports of renders. It
parses BSD `time` output (`ParseBSDTime`), describes the machine's state
when a run was timed (load, power, memory pressure, render activity),
says whether runs may be compared (`AssessComparability`) and summarizes
repeated runs per stage (`AggregateRuns`). A `Command` (binary, args, dir,
env) has `Validate`. It runs nothing itself.

**Where it sits.** Imported by nothing: `rg` finds its path nowhere
outside its own directory. It imports no slayer package. The subpackage
`oraclebench/instrument` makes the plan for one timed run.

**Start reading at.** `oraclebench.go`, the whole package.

**Notes.** Unreferenced by any Go file (measured with `rg`). The word
"oracle" appears in the package name and in error prefixes only; the code
does not compare against an oracle. Not the same as `compare`, which
compares pictures.
