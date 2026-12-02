# azazel/internal/queue

rg search terms: render queue, ledger, Store, Request, Job, State queued, worker, dispatch, RenderExecutor, GameExecutor, capacity probe, abandoned job, supervision, cancellation, Tuning, lane, gpu batch

**What it is.** The queue behind azazel. It keeps a durable ledger of jobs that agents submit, orders them, admits them against host capacity, runs them through an executor (`RenderExecutor`, `GameExecutor`), supervises the attempt, and records the result. It handles cancellation, abandoned and interrupted attempts, pause and live tuning.

**Where it sits.** Imported by `azazel/cmd/azazel`, `azazel/internal/telemetry` and `azazel/pages`. It leans on `azazel/internal/budget`, `azazel/internal/footprint` and `internal/observability`. Not to be confused with `azazel/engine`, which draws.

**Start reading at.** `README.md` for the contract; `types.go` for the states and records; `store.go` for the ledger; `worker.go` and `dispatch.go` for what runs.

**Notes.** The largest azazel package (about 20 source files). Darwin files handle capacity, the monitor and resident memory; `frame_receipt_other.go` and `frame_receipt_unix.go` split by platform.
