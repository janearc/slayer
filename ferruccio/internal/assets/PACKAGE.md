# ferruccio/internal/assets

rg search terms: embedded schema, job.schema.json, ecosystem-v2.schema,
catalogue schema, job presets, native-larson, titan image, Cormorant
font, Guidance, Read, SHA256SUMS, credits

**What it is.** Embeds the data Ferruccio carries: the pinned job,
ecosystem, ecosystem-v2 and catalogue schemas, catalogue menu, job
presets, three sample scenes (`native-*.yaml`), credited imagery and a
font. `Read(name)` returns an embedded file; `Guidance(path...)` returns
schema guidance for a key path. It imports no other package.

**Where it sits.** Used by `internal/draft`, `internal/preview`,
`internal/studio` and `native/internal/workspace`. Not to be confused
with `ferruccio/assets` (a folder holding `icon.png`, not a package).

**Start reading at.** `assets.go` for `Read`; `guidance.go` for
`Guidance`; `SHA256SUMS` and `CREDITS.md` for what is pinned.

**Notes.** The schemas here are copies of slayer's. The ecosystem-v2
copy has drifted from the one `set` owns (about 100 lines, per the set
worked example; I did not re-measure it).
