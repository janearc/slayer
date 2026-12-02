# azazel/cmd/azazel

rg search terms: azazel, render queue, submit, status, cancel, pause, resume, work, work-gpu, execute-owned, recover, tune, pages, publish, agent-help, request.schema.json, dry-run

**What it is.** The `azazel` command: a shared queue that agents submit Slayer jobs to and a worker that runs them. Verbs (queue.go): `init`, `submit`, `status`, `cancel`, `pause`, `resume`, `tune`, `work`, `recover`, `schema`, `publish`, `pages`, plus `work-gpu` and `execute`, which refuse, and `execute-owned`, which supervises an attempt. `azazel render FILE [settings]` is the older direct path that skips the queue.

**Where it sits.** A main package; nothing imports it. Built on puzzlemouth (pzm). It leans on `azazel/internal/queue` (the ledger and worker), `azazel/internal/telemetry`, `azazel/pages` (page coordinator), `azazel/engine` (the draw) and `session` (for the build stamp). Not to be confused with `door` and `cmd/slayer`, which draw directly with no queue.

**Start reading at.** `queue.go` for the verb table; `main.go` for routing and the direct render path; `agent-help.txt` for what an agent is told; `request.schema.json` for the job request shape.

**Notes.** `--dry-run` and `--agent-help` are handled in `dry_run.go` and `agent_help.go`. The package doc says the engine is the only importer of `session` in azazel; `main.go` imports `session` as well (measured with go list).
