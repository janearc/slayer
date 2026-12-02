# improv/moonlake/omnipositor/identity

rg search terms: frame identity, resume from png, Build, BuildPrehashed,
Spec, Key, Store, Open, HashFile, publication primitive, ErrConflict,
ErrCorrupt, ErrMissing, render settings hash

**What it is.** Names a rendered frame by what made it. `Build` takes the
executable path, the render settings as bytes, named input paths, the
choices, the fps and the frame, and returns a `Key`. A `Store` publishes
frames under their keys and, on resume, tells whether a frame on disk is
the one the key names: it refuses a conflicting, corrupt or missing frame.

**Where it sits.** Imported by `azazel/engine`, `improv/moonlake/omnipositor`
and its command. It imports no slayer package. The CPU command's PNG resume
uses it; the experimental GPU command does not, and refuses PNG resume.

**Start reading at.** `README.md` for the protocol; `identity.go` for
`Build`; `store.go` for the store.

**Notes.** None found.
