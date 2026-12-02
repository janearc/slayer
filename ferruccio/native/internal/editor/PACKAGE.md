# ferruccio/native/internal/editor

rg search terms: text editor widget, multiline editor, YAML draft
editor, Widget, NewReadOnly, onChange, GoGPU widget

**What it is.** A small multiline text editor widget for YAML drafts.
`New(text, onChange)` makes an editable one; `NewReadOnly(text)` makes a
read-only view.

**Where it sits.** Used by `native/internal/workspace`. It leans on
GoGPU's ui packages and `native/internal/appearance`. Not to be confused
with `contrib/nvim`, the nvim setup for `slayer edit`.

**Start reading at.** `editor.go`; `newreadonly.go`.

**Notes.** None.
