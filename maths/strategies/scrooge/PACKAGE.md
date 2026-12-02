# maths/strategies/scrooge

rg search terms: scrooge, SLAYER_SCROOGE, frugal, Node, Footprint, Pixel, Cut, NewCut, Asker, Resolve, Verdict, level of detail, nothing made until asked, node a promise

**What it is.** The frugal level-of-detail strategy: nothing is made until a picture asks for it and nothing finer than the picture can show. Every object of a set is a `Node`, a promise that answers from its own numbers how big it is, how much it blocks and how much light it gives, and, given a `Footprint` (`Pixel`), its next finer layer and no finer. `Cut` refines a set of top nodes for an `Asker` inside a `Budget`; `Resolve` returns a `Verdict` for a node at a footprint (one value is `Average`); `Asked` says whether `SLAYER_SCROOGE` is set.

**Where it sits.** Imported by `door`, `gpu`, `manufacture`, `render/beamstep`, `render/regioncompare`, `scene/world`, `session` and `trace` (measured with rg). It leans on `maths` only. They implement its `Node` and call it. Not to be confused with `maths/strategies`, its parent, which sorts boxes and lights.

**Start reading at.** `node.go` for `Node`; `cut.go` for `Cut`; `resolver.go` for `Resolve`; `frugal.go` for `Frugal`. `doc/scrooge.md` in the repository is the design.
