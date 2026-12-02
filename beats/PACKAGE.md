# beats

rg search terms: beat grid, onset detection, Detect, Grid, Pulse,
Settings, tempo, downbeat, meter, score yaml, estimated, audio track,
analyse song

**What it is.** An audio track's editable beat grid, in seconds from the
original audio. `Detect` finds onsets in samples and suggests a pulse;
it does not establish the song's metre or downbeat. `Read` loads a grid
from a file. A detected grid stays `status: estimated` until a person
corrects it.

**Where it sits.** Used by `beatsanalysis` (which makes the candidate),
`cmd/searching`, `improv/searching`, `session` and `cuesheet`, whose
`Measured` turns a grid into a clock. It imports no other slayer
package. Not to be confused with `cuesheet`, which plays channels from
music, or `cheeptune`, which makes sound.

**Start reading at.** `grid.go` for the grid; `detect.go` for onset
detection; `README.md` for the analyse command.

**Notes.** None.
