# azazel/internal/publication

rg search terms: atomic replace, publish a file, immutable result, exclusive create, prepared publication, cleanup temporary file, rename into place, Filesystem boundary

**What it is.** Local file publication primitives: replace a whole file through a temporary file and rename in the same directory; publish an immutable result; create exclusively; prepare then publish; clean up temporary files. Each has a design note beside it. Visibility is within the running system; it does not flush or claim to survive a crash.

**Where it sits.** Nothing outside the package imports it (rg for the import path found none; the only hits are its own mock tests). It owns no policy on what may be published: that is left to its callers. Not to be confused with `azazel/pages`, which publishes the operator's pages.

**Start reading at.** `README.md` and `DESIGN.md` for the contract; `replace.go` for the atomic replace; `immutable.go` for results that must not be replaced.

**Notes.** Imported by nothing: possibly dead or not yet wired in. The `*_mock_test.go` files hold mock filesystems. Design notes: `IMMUTABLE-DESIGN.md`, `EXCLUSIVE-DESIGN.md`, `PREPARED-DESIGN.md`.
