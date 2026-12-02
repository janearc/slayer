# azazel/pages

rg search terms: render folder page, latest.html, gallery pages, film so far, barkeep progress line, page coordinator, Publish, Serve, ffmpeg, Folder, ParseFolder, renders root, TickEvery

**What it is.** What the operator sees of a render while it runs and after: the render folder's own page, the film so far (encoded with ffmpeg), the gallery pages under the renders root, and barkeep's progress line. One `Coordinator` does all of it for every job the worker runs; `Publish` does one folder once, and `Serve` runs the coordinator until stopped.

**Where it sits.** Imported by `azazel/cmd/azazel` (the `pages` and `publish` verbs). It leans on `azazel/internal/queue` for the ledger. Not to be confused with `azazel/internal/publication`, which replaces files atomically and has no pages in it.

**Start reading at.** `README.md`; `coordinator.go` for the loop; `folder.go` for a render folder; `latest.go` for the gallery; `film.go` and `ffmpeg.go` for the film.

**Notes.** It shells out to ffmpeg (`FoundFfmpeg`); `Encoder` is an interface so tests use a mock. The html pieces (`folder-style.html`, `latest-head.html`, `latest-filter.html`) sit beside the code.
