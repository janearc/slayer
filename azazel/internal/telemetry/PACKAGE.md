# azazel/internal/telemetry

rg search terms: queue telemetry, Collector, StartReporter, host sample, cpu sample, vm stats, sinks, reporter, ledger observations

**What it is.** Read-only observations of an azazel queue: a `Collector` reads the ledger and the host (CPU, VM, memory of render groups) and a reporter writes them to a log at an interval. It changes no job.

**Where it sits.** Imported by `azazel/cmd/azazel`. It leans on `azazel/internal/queue`, `azazel/internal/footprint` and `internal/observability`. Not to be confused with `internal/observability`, which is slayer's own stage and memory reporting.

**Start reading at.** `collector.go` for `Collector` and `Ledger`; `sinks.go` for where it writes; `host_darwin.go` for host readings.

**Notes.** Host readings are darwin files (`cpu_darwin.go`, `host_darwin.go`, `vm_darwin.go`).
