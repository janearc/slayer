# diskcache

rg search terms: disk cache, SLAYER_CACHE, MustKind, kind folder, Store,
Key, cache cap, slayer cache, content key, hit is byte for byte, .part
files, survey

**What it is.** The one place slayer keeps what it worked out before:
one folder per kind under one home, one file per entry, keyed by the
content of what it was made from and the build. A hit is byte for byte a
fresh computation. The home is `SLAYER_CACHE`, an absolute folder; where
it is not set the asker is refused by name. A store lists, counts and
removes only what it wrote.

**Where it sits.** Used by `airlight`, `gpu`, `door` (the `cache` verb),
`cmd/slayer`, `render/smokecache`, `session` and `weather`. It imports
no other slayer package. Not to be confused with `treebolt`, which is
the GPU's separate tree file.

**Start reading at.** `README.md` for the design; `kind.go` for kinds
and caps; `store.go` for reads and writes; `home.go` for the home.

**Notes.** None.
