# azazel/internal/budget

rg search terms: admission, host capacity, memory pressure, reservations, owned reservations, queue disk floor, work limits, StopCause, HostObservation, ObserveHost, transaction commit, stop design

**What it is.** The rule for whether declared work fits the host: admission records, memory and disk reservations, work limits and stop causes (memory pressure and the like). The package doc says it does no I/O and grants no authority to start a process; `ObserveHost` and the transaction files on darwin do touch the host, so the doc is looser than the code.

**Where it sits.** Imported by `azazel/internal/queue` only. It imports no other slayer package. Not to be confused with `azazel/internal/footprint`, which measures a process group, or `queue`, which acts on the answer.

**Start reading at.** `admission.go` for the decision; `reservations.go` and `owned_reservations.go` for what is held; `host.go` for `ObserveHost`. The design notes are in `azazel/ADMISSION-DESIGN.md`, `RESERVATION-DESIGN.md` and `STOP-DESIGN.md`.

**Notes.** The no-I/O claim in the doc comment does not match `host.go`, `sample_darwin.go` and `transaction_darwin.go`, which read the host and write files. Several files are darwin-only.
