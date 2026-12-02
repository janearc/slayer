# azazel/engine

rg search terms: azazel engine, direct render, Render, Composite, CompositeRequest, CompositeFrame, composite admission, ErrCompositeIdentityMismatch, omnipositor frames, session.Run

**What it is.** Azazel's adapter to the renderer. `Render` draws one set file through `session` and returns an exit code; `Composite` draws a composite request, frames made by the omnipositor, after checking that the dependency identity matches what runs and that shared admission is available.

**Where it sits.** Called by `azazel/cmd/azazel` (the direct `render` verb and the queue's executor). It leans on `session` and on `improv/moonlake/omnipositor` (with its `identity` and `settings` packages) and `improv/moonlake/lights`. Not to be confused with `azazel/internal/queue`, which schedules and does not draw.

**Start reading at.** `engine.go` for `Render`; `composite.go` for `Composite` and its refusals; `README.md` beside it.

**Notes.** `README.md` describes only the direct `azazel render` entry and says it bypasses queue admission; the package also holds `Composite`, which the README does not mention. The doc comment calls it the queue's adapter, while the README calls it the legacy direct path: both are in the code.
