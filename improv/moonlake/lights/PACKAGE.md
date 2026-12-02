# improv/moonlake/lights

rg search terms: lasers, strobes, searchlights, ufo beam, fire, back haze,
sky glow, fixtures, moon disc, splat, AddStrobes, AddFixtures, AddSkyGlow,
AddUFOBeam, FireByteBudget, Image, FBM

**What it is.** The CPU lighting of moonlake's night. It adds to a sky and
a foreground image the things the show lights: strobes and the haze they
light, club lasers, searchlights, the ship's beam, fixtures, the moon disc,
sky glow and the fire with its byte budget. It also holds the small noise
helpers (`Noise`, `FBM`, `Lattice`, `Curled`) these use.

**Where it sits.** Imported by `azazel/engine`, `improv/moonlake/omnipositor`
and its command, and `omnipositor/gpulights`, which redoes the arithmetic
on Metal over these types. It imports `improv/moonlake/cues`. Not to be
confused with `lightshow`, the command, or `rig`, the geometry.

**Start reading at.** `renderer.go` for the pass order; `laser_plan.go`
and `search_plan.go` for what is planned before drawing; `fire.go`.

**Notes.** `Lattice` is defined here (`atmosphere.go`) and in `rig`
(`rig.go`): a duplicate name, measured with `rg`. About 6,400 lines.
