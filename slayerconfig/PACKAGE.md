# slayerconfig

rg search terms: slayerconfig, slayer settings file, ~/.config/slayer/config, SLAYER_CONFIG, incoming-days, rash-crush-config, rash-checkpoint, RashCheckpoints, CheckpointPath, dispatch-tier, dispatch-log, puzzlemouth config, Settings

**What it is.** The reader of slayer's settings file, shared by `cmd/slayer` and `cmd/slash`. The file is read by puzzlemouth's `config` package: a key it does not know, or a value of the wrong shape, refuses the whole file with the file, line and key. `Settings` declares the keys: shelf, cache, renders, team, data, sets, `incoming-days` (an int, default 7, refused below one), which slash's `incoming` reads, `rash-crush-config` (the crush file slash's `rash` reads its local model from), `rash-checkpoint PATH` (repeatable, one line a checkpoint: the absolute path of a checkpoint manifest that slash's `rash --scene` may be answered by; a relative path refuses the file with its line; read into `RashCheckpoints`, a slice of `CheckpointPath`, a struct holding the path, because the reader takes a slice of strings as the words of one line), `dispatch-log` (the dispatcher's log file) and `dispatch-tier` (a block per model tier: `model PROVIDER ID`, `from SCORE`, `kinds ...`; read by `dispatch`).

**Where it sits.** Imported by `cmd/slayer` (which turns the path keys into SLAYER_* variables unless the environment already has them) and `cmd/slash`. It reads the environment only for `SLAYER_CONFIG`, the file's own path.

**Start reading at.** `slayerconfig.go`.
