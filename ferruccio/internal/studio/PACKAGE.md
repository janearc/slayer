# ferruccio/internal/studio

rg search terms: fyne workspace, studio, document workspace, Fyne theme,
Theme, ThemeWithSize, Workspace, Options, layout, render panel, atelier
interface

**What it is.** The Fyne interface for one document workspace: window
layout, files, theme and the render panel (`workspace.go`, `layout.go`,
`files.go`, `render.go`, `theme.go`, `appearance.go`). `New(Options)`
makes a `Workspace` over a draft and a reference study.

**Where it sits.** Used only by `cmd/atelier` and `cmd/atelier-capture`.
It leans on `internal/draft`, `internal/preview`, `internal/assets` and
Fyne. Not to be confused with `native/internal/workspace`, the GoGPU
counterpart.

**Start reading at.** `workspace.go`, then `layout.go`.

**Notes.** Part of the Fyne prototype. The native app imports none of it
(measured with `rg`), and keeps its own `workspace`, `appearance` and
`editor`.
