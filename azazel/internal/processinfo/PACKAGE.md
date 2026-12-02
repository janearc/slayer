# azazel/internal/processinfo

rg search terms: process start time, owner identity, CaptureOwner, ObserveOwner, ObserveQuiescence, incarnation token, libproc, mach ticks, zombie, descendants, boot uuid

**What it is.** Native observation of a process on macOS: its start and exit stamps (from libproc), an owner identity that binds a pid to its start time and the boot, and a check on whether the process's children and group have gone quiet. It reports what the call saw; it does not promise the process is still there when you act.

**Where it sits.** Nothing imports it (rg for the import path found none). Not to be confused with `azazel/internal/footprint`, which measures memory of a group.

**Start reading at.** `README.md` and `DESIGN.md` for the contract; `owner.go` for `CaptureOwner` and `ObserveOwner`; `usage.go` for the timestamps.

**Notes.** Imported by nothing, so possibly dead or not yet wired in. Its only real implementation is `usage_darwin.go`. Fixtures are in `testdata/usage.yaml`.
