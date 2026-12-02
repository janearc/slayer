# ferruccio/native/internal/appearance

rg search terms: theme, colourway, Chroma themes, GoGPU theme, painters,
SelectTheme, AvailableThemes, ink, textfield painter, instrument, dark
theme, widget colours

**What it is.** Atelier's GoGPU theme and painters, and the checked
Chroma colourways (`themes/`) it loads. `SelectTheme` picks one;
`AvailableThemes` lists them. It holds the colours and widget painters
and decides nothing about a scene.

**Where it sits.** Used by `cmd/ferruccio`, `internal/editor` and
`internal/workspace`. It leans on GoGPU's ui packages only. Not to be
confused with `ferruccio/internal/studio`'s Fyne theme.

**Start reading at.** `theme.go` for the theme; `appearance.go` for the
colourways; `textfield.go`.

**Notes.** The package carries two doc comments, one in each of two
files, which say different things (theme and painters; colourways).
