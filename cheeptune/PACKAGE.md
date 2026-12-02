# cheeptune

rg search terms: chiptune, score, voicing, tune, Open, WriteWAV, playhead,
At beat bar, Game Boy channels, studio machine, FM, analogue, reverb,
cuts sheet, wav, built-in tunes

**What it is.** Renders a score through a voicing to sound, ahead of
time, and says where in that sound a moment falls. A score holds roles
and never names a sound; a voicing binds each role to a channel on one
machine. The same score through two voicings is the same tune on two
machines: a Game Boy (four channels) and a studio (FM, analogue,
plucked, struck, drum, reverb, delay). `DESIGN.md` is the contract.

**Where it sits.** Used by `cheeptune/audition`, `cuesheet`, `door`
(the `tunes` verb and `list`), `cmd/searching`, `improv/host` and
`improv/cloudsea/shorts`. It imports no other slayer package. Not to be
confused with `cuesheet`, which plays scene channels from a tune, or
`beats`, which holds a beat grid.

**Start reading at.** `doc.go` for the working summary; `open.go` for
`Open`; `engine.go` and `machine.go` for the machines.

**Notes.** Subfolders `builtin`, `library`, `candidates` and `examples`
hold tunes and voicings as data; `audition` is its own Go package.
