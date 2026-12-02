# azazel/internal/footprint

rg search terms: process group footprint, physical footprint, Sample, Observation, Leader, CaptureLeader, BootID, process group members, MaximumMembers, memory of a render

**What it is.** Reads the physical memory footprint of a process group: who is in it, what each member holds, and whether the leader is the process that was recorded (same boot, same identity). It only observes; the package doc says it grants no admission and controls no render.

**Where it sits.** Imported by `azazel/internal/queue` and `azazel/internal/telemetry`. It imports no other slayer package. Not to be confused with `azazel/internal/processinfo`, which reads one process's timestamps and ownership, or `budget`, which decides what fits.

**Start reading at.** `footprint.go` for `Sample` and the types; `leader.go` for `CaptureLeader`; `native_darwin.go` for the real reader (`native_fallback.go` is the other platforms).
