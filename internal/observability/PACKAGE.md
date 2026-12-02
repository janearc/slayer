# internal/observability

rg search terms: metrics, profiling endpoint, frame events, memory stages,
SLAYER_MEMORY_STAGES, Start, StartSummary, EmitFrame, Observe,
RegisterCollector, vendetta summary, process memory

**What it is.** Opt-in metrics and profiling for slayer programs. A tool calls
`Start(app)` to serve counters, gauges and observations (`Add`, `Set`,
`Observe`, collectors) over HTTP. It also sends per-frame events over a socket
(`frame_events*.go`), writes memory-stage lines when `SLAYER_MEMORY_STAGES` is
set, and runs a periodic summary that can message a room
(`RunVendettaSummary`). Process memory has a darwin reader and a fallback.

**Where it sits.** Imported by `door`, `cmd/slayer`, `cmd/grissom`, `metal`,
`azazel/cmd/azazel`, `azazel/internal/queue`, `azazel/internal/telemetry` and
the Ferruccio native module. It imports no slayer package.

**Start reading at.** `metrics.go` for the registry; `summary.go` for the
periodic report; `frame_events.go` for the frame event packet.

**Notes.** `door` and `metal` both reach it, so `metal` depends on a
reporting package for its device-memory stage lines.
