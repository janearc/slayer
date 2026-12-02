# ferruccio/native/cmd/ferruccio

rg search terms: ferruccio, GoGPU authoring workspace, open scene,
check, look, regress, proof, portable queue, azazel queue install,
native app, main

**What it is.** A `main` package: the ferruccio command, the GoGPU
authoring workspace. Verbs `open` (a window on a scene yaml), `proof`,
`look` (write what the display shows as text), `check` and `regress`
(a regression film). `portable_queue.go` and `queue_install_*.go` set
up the Azazel queue the app sends renders to. Each verb is in the file
of its name.

**Where it sits.** Run as a command; nothing imports it. It leans on
`native/internal/workspace`, `appearance`, `look`, `settings`,
`processmetrics`, the parent module's `internal/preview` and
`internal/capture`, and slayer's `session/placement`. Not to be
confused with `cmd/atelier` (the older Fyne prototype) or
`ferruccio-stage` (the helper that stages a snapshot).

**Start reading at.** `main.go` for the verbs; `PORTABLE-QUEUE.md` for
the queue; `native/README.md` for the commands.

**Notes.** Needs the patched GoGPU in `third_party` (applied by
`ferruccio/scripts/patch-gogpu.sh`); without it `go doc` fails here.
