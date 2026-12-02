# internal/appicon

rg search terms: application icon, app icon, Miami icon, PNG dark light,
appicon.PNG, favicon, viewer icon, 1024 icon

**What it is.** Holds Slayer's application icon as two embedded 1024 by 1024
PNG files, one for dark and one for light appearance. `PNG(dark)` returns the
bytes of the one asked for. It draws and decides nothing else.

**Where it sits.** Imported by `cmd/grissom` and `catalogue`. It imports
no slayer package.

**Start reading at.** `icon.go` (short) and the `README.md` beside it.

**Notes.** The README says the images are copied unchanged from Miami's
`dist/`; the code does not check this.
