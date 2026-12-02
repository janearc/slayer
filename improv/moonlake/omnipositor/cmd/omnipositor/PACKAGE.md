# improv/moonlake/omnipositor/cmd/omnipositor

rg search terms: omnipositor command, compare verb, stretch verb, scene
verb, composite stretches, compare rendered images, resume, safety, trace,
pzm tool, GPU options

**What it is.** A command, built on puzzlemouth (pzm). Its verbs are
`compare` (two rendered images), `stretch` (composite a stretch of the
film, and the default verb when none is named) and `scene` (composite a
Slayer set from a plan). The version fields are set at link time.

**Where it sits.** Imports `improv/moonlake/omnipositor` and its
subpackages `compare`, `encoder`, `identity` and `settings`, plus
`cues`, `develop`, `lights`, `ocean`, `session`, `raw`, `interfaces/file`
and `interfaces/movie`. Nothing imports it. Not to be confused with the
library one directory up, which holds the compositing itself.

**Start reading at.** `main.go` for the verbs; `stretch.go` and
`scene.go` for the two compositing verbs; `resume.go`, `safety.go` and
`trace.go` for resume, output safety and the trace.

**Notes.** None found.
