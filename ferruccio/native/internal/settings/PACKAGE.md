# ferruccio/native/internal/settings

rg search terms: settings, ferruccio config, ~/.config/ferruccio/config,
flag then environment then file, Keys, Resolve, Path, renderer cpu,
setting value, game config format

**What it is.** Where Ferruccio's values that a person sets live, and
the one place that says what each is. A value comes from a flag, then
the environment, then the settings file, then it is unset. The file is
`~/.config/ferruccio/config`, in game's format, read by puzzlemouth's
config package. `Keys` lists the settings. The launch path and the
render path both go through `Resolve`.

**Where it sits.** Used by `cmd/ferruccio` and `internal/workspace`. It
imports no slayer package.

**Start reading at.** `settings.go` for `Keys` and `Resolve`;
`lines.go`.

**Notes.** None.
