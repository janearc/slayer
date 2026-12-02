# cuesheet

rg search terms: cue sheet, scene channels from music, Clock, Measured,
Play, bars and beats, tempo steps, follows, zappy, moonlake cues, sheet
format, value of a channel at a moment

**What it is.** Plays a scene's channels from music. A cue sheet, read
against a clock that knows the music's bars and notes, gives the value
of every channel at a moment. A `Clock` says how many beats a bar holds
and how many bars there are; `Measured` makes a clock from a beat grid.
It is the small engine zappy needs, in the vocabulary of moonlake's
cue sheet (`improv/moonlake/cues.yaml`). It imports nothing of moonlake.

**Where it sits.** Used by `session`. It leans on `beats` and
`cheeptune`. Not to be confused with `beats`, which holds the grid, or
`cheeptune`, which makes the sound. `cheeptune` also has its own cuts
sheet.

**Start reading at.** `doc.go` for the sheet's format; `sheet.go`;
`clock.go`; `measured.go`.

**Notes.** `README.md` says every test has an anti-test and none draws.
