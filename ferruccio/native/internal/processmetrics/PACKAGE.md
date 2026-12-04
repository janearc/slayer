# ferruccio/native/internal/processmetrics

rg search terms: process memory, resident, footprint, peak, rusage,
proc_pid_rusage, memory sampler, no-cgo, Register, darwin metrics

**What it is.** Ferruccio's optional memory sampler. On macOS without
cgo it calls `proc_pid_rusage` through a foreign-function library and
reports resident, footprint and peak memory to `internal/observability`.
`Register()` starts it and returns a function that stops it. On other
builds `process_fallback.go` does nothing.

**Where it sits.** Used by `native/cmd/ferruccio`. It leans on slayer's
`internal/observability` and the outside `goffi` library.

**Start reading at.** `process_darwin.go`; `process_fallback.go`.

**Notes.** `go doc` shows only `Register` because the darwin file is
built on Darwin when cgo is disabled.
