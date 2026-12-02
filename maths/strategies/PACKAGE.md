# maths/strategies

rg search terms: box tree, BuildBoxTree, light tree, BuildLightTree, Walk, WalkByPower, Cut, Eye, Seen, camera sees a box, lamp selection, many lights, importance by power

**What it is.** The maths that rendering strategies share: what a camera sees of a box (`Eye`, `Seen`), a tree of boxes (`BoxTree`) and a tree of lights (`LightTree`) with walks that pick one lamp by its power and nearness, and `Cut`, which picks a set of lamps for a point. It is pure maths over boxes, rays and numbers and imports no scene, set, session, tracer or gpu.

**Where it sits.** Imported by 35 files (measured with rg), among them `gpu`, `trace`, `session`, `manufacture` and `manufacture/cities`. It leans on `maths`. `maths/strategies/scrooge` sits below it and is a separate package. Not to be confused with `scrooge`, which decides how much detail to make, where this one sorts boxes and lights.

**Start reading at.** `lighttree.go` for the light tree and its walks; `boxtree.go` for boxes; `eye.go` for what a camera sees.
