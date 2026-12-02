# ferruccio/native/internal/stagewire

rg search terms: staged snapshot, wire format, Snapshot, Write, MeshPlace,
FilmFrame, FilmPreset, ReadFilmPresets, binary batches, MaxSource,
detached display snapshot

**What it is.** Carries a detached staged display snapshot from the
staging helper to the app: the camera, mesh placements, batches (also
in binary form), film frames and presets. `Write` puts a `Snapshot` on a
stream; `ReadFilmPresets` asks the helper for the presets. A source is
limited to `MaxSource` (8 MiB).

**Where it sits.** Used by `cmd/ferruccio-stage`,
`internal/workingview` and `internal/workspace`. It leans on `maths`,
`scene/shape`, `scene/thing` and `session/placement`. Not to be confused
with slayer's `stage` package.

**Start reading at.** `snapshot.go`; `process.go` for running the
helper; `binary_batches.go`.

**Notes.** None.
